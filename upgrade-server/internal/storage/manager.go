package storage

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"upgrade-server/internal/config"
)

// Manager 存储管理器
type Manager struct {
	config *config.Config
}

// NewManager 创建存储管理器
func NewManager(cfg *config.Config) *Manager {
	return &Manager{
		config: cfg,
	}
}

// GetProductFilePath 获取产品文件路径
func (m *Manager) GetProductFilePath(productID, version, filename string) string {
	return filepath.Join(
		m.config.Storage.DataDir,
		m.config.Storage.ProductsDir,
		productID,
		version,
		filename,
	)
}

// GetDeviceDir 获取设备目录
func (m *Manager) GetDeviceDir(deviceID string) string {
	return filepath.Join(
		m.config.Storage.DataDir,
		m.config.Storage.DevicesDir,
		deviceID,
	)
}

// GetDeviceFilePath 获取设备文件路径
func (m *Manager) GetDeviceFilePath(deviceID, filename string) string {
	return filepath.Join(m.GetDeviceDir(deviceID), filename)
}

// GetDeviceConfigPath 获取设备配置文件路径
func (m *Manager) GetDeviceConfigPath(deviceID, configType string) string {
	return filepath.Join(m.GetDeviceDir(deviceID), configType+".toml")
}

// GetDeviceHistoryDir 获取设备历史目录
func (m *Manager) GetDeviceHistoryDir(deviceID string) string {
	return filepath.Join(m.GetDeviceDir(deviceID), "history")
}

// GetDeviceUploadsDir 获取设备上传目录
func (m *Manager) GetDeviceUploadsDir(deviceID, uploadType string) string {
	return filepath.Join(m.GetDeviceDir(deviceID), "uploads", uploadType)
}

// SaveFile 保存文件
func (m *Manager) SaveFile(path string, data io.Reader) error {
	// 确保目录存在
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// 创建文件
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// 写入数据
	_, err = io.Copy(file, data)
	return err
}

// BackupConfig 备份配置文件
func (m *Manager) BackupConfig(deviceID, configType string) error {
	configPath := m.GetDeviceConfigPath(deviceID, configType)

	// 检查配置文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil // 文件不存在，无需备份
	}

	// 创建历史目录
	historyDir := m.GetDeviceHistoryDir(deviceID)
	if err := os.MkdirAll(historyDir, 0755); err != nil {
		return err
	}

	// 生成备份文件名
	timestamp := time.Now().Format("2006-01-02-150405")
	backupPath := filepath.Join(historyDir, fmt.Sprintf("%s.toml.%s", configType, timestamp))

	// 复制文件
	return m.copyFile(configPath, backupPath)
}

// copyFile 复制文件
func (m *Manager) copyFile(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	destination, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destination.Close()

	_, err = io.Copy(destination, source)
	return err
}

// ListFiles 列出目录中的文件
func (m *Manager) ListFiles(dir string) ([]FileInfo, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []FileInfo{}, nil
		}
		return nil, err
	}

	var files []FileInfo
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		files = append(files, FileInfo{
			Name:       entry.Name(),
			Size:       info.Size(),
			ModifiedAt: info.ModTime(),
		})
	}

	return files, nil
}

// DeleteFile 删除文件
func (m *Manager) DeleteFile(path string) error {
	return os.Remove(path)
}

// FileExists 检查文件是否存在
func (m *Manager) FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// GetFileInfo 获取文件信息
func (m *Manager) GetFileInfo(path string) (*FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	return &FileInfo{
		Name:       filepath.Base(path),
		Size:       info.Size(),
		ModifiedAt: info.ModTime(),
	}, nil
}

// DeleteProductDir 删除产品目录
func (m *Manager) DeleteProductDir(productID string) error {
	productDir := filepath.Join(
		m.config.Storage.DataDir,
		m.config.Storage.ProductsDir,
		productID,
	)

	// 检查目录是否存在
	if _, err := os.Stat(productDir); os.IsNotExist(err) {
		return nil // 目录不存在，无需删除
	}

	// 删除整个产品目录
	return os.RemoveAll(productDir)
}

// DeleteProductVersionDir 删除产品版本目录
func (m *Manager) DeleteProductVersionDir(productID, version string) error {
	versionDir := filepath.Join(
		m.config.Storage.DataDir,
		m.config.Storage.ProductsDir,
		productID,
		version,
	)

	// 检查目录是否存在
	if _, err := os.Stat(versionDir); os.IsNotExist(err) {
		return nil // 目录不存在，无需删除
	}

	// 删除版本目录
	return os.RemoveAll(versionDir)
}

// SaveUploadedFiles saves multiple uploaded files to a timestamped directory.
// Creates the directory structure: {uploads_dir}/{device_id}/{upload_type}/{timestamp}/
// Preserves original filenames and returns FileInfo for each saved file.
func (m *Manager) SaveUploadedFiles(deviceID, uploadType string, files []FileData) ([]FileInfo, error) {
	// Generate timestamp for this upload batch
	timestamp := time.Now().Format("2006-01-02-150405")

	// Create upload directory
	uploadDir := m.GetDeviceUploadsDir(deviceID, uploadType)
	timestampDir := filepath.Join(uploadDir, timestamp)

	if err := os.MkdirAll(timestampDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	var savedFiles []FileInfo
	for _, file := range files {
		// Preserve original filename (use filepath.Base to prevent path traversal)
		filename := filepath.Base(file.Name)
		filePath := filepath.Join(timestampDir, filename)

		// Create the file
		outFile, err := os.Create(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to create file %s: %w", filename, err)
		}

		// Write content
		written, err := io.Copy(outFile, file.Reader)
		outFile.Close()

		if err != nil {
			return nil, fmt.Errorf("failed to write file %s: %w", filename, err)
		}

		savedFiles = append(savedFiles, FileInfo{
			Name:       filename,
			Size:       written,
			ModifiedAt: time.Now(),
		})
	}

	return savedFiles, nil
}

// GetConfigFile retrieves the latest config file for a device.
// Looks for config files in order: app_config.toml, client_config.toml
// Returns the config content and filename, or error if not found.
func (m *Manager) GetConfigFile(deviceID, filename string) ([]byte, *FileInfo, error) {
	// Look in device config directory
	configPath := m.GetDeviceConfigPath(deviceID, strings.TrimSuffix(filename, ".toml"))

	// Check if file exists
	if !m.FileExists(configPath) {
		return nil, nil, fmt.Errorf("config file not found: %s", configPath)
	}

	// Read the file
	content, err := os.ReadFile(configPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Get file info
	info, err := m.GetFileInfo(configPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get file info: %w", err)
	}

	return content, info, nil
}

// GetLatestConfigFile retrieves the most recently modified config file for a device.
// Useful when specific filename is not known.
func (m *Manager) GetLatestConfigFile(deviceID string) ([]byte, *FileInfo, error) {
	deviceDir := m.GetDeviceDir(deviceID)

	// Find all .toml config files
	entries, err := os.ReadDir(deviceDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, fmt.Errorf("device directory not found")
		}
		return nil, nil, fmt.Errorf("failed to read device directory: %w", err)
	}

	var latestFile string
	var latestModTime time.Time

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".toml") {
			info, err := entry.Info()
			if err != nil {
				continue
			}
			if latestFile == "" || info.ModTime().After(latestModTime) {
				latestFile = name
				latestModTime = info.ModTime()
			}
		}
	}

	if latestFile == "" {
		return nil, nil, fmt.Errorf("no config file found for device %s", deviceID)
	}

	// Get config type from filename (e.g., "app_config.toml" -> "app_config")
	configType := strings.TrimSuffix(latestFile, ".toml")

	return m.GetConfigFile(deviceID, configType)
}

// GetPackagePath returns the path to the upgrade package for a given product and version
func (m *Manager) GetPackagePath(productID, version string) string {
	return filepath.Join(
		m.config.Storage.DataDir,
		m.config.Storage.ProductsDir,
		productID,
		version,
		"upgrade.tar.gz",
	)
}

// GetChecksumPath returns the path to the checksum file for a package
func (m *Manager) GetChecksumPath(productID, version string) string {
	return filepath.Join(
		m.config.Storage.DataDir,
		m.config.Storage.ProductsDir,
		productID,
		version,
		"upgrade.tar.gz.sha256",
	)
}

// PackageExists checks if an upgrade package exists for the given product and version
func (m *Manager) PackageExists(productID, version string) bool {
	packagePath := m.GetPackagePath(productID, version)
	return m.FileExists(packagePath)
}

// CalculateChecksum calculates the SHA256 checksum of a file
func (m *Manager) CalculateChecksum(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("failed to calculate checksum: %w", err)
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

// ValidatePackage validates that a file is a valid tar.gz package
func (m *Manager) ValidatePackage(packagePath string) (bool, error) {
	file, err := os.Open(packagePath)
	if err != nil {
		return false, fmt.Errorf("failed to open package: %w", err)
	}
	defer file.Close()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return false, fmt.Errorf("invalid gzip format: %w", err)
	}
	defer gzReader.Close()

	tarReader := tar.NewReader(gzReader)

	_, err = tarReader.Next()
	if err == io.EOF {
		return false, fmt.Errorf("empty tar archive")
	}
	if err != nil {
		return false, fmt.Errorf("invalid tar format: %w", err)
	}

	return true, nil
}

// ExtractPackage extracts a tar.gz package to the destination directory
func (m *Manager) ExtractPackage(packagePath, destDir string) ([]string, error) {
	file, err := os.Open(packagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open package: %w", err)
	}
	defer file.Close()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return nil, fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzReader.Close()

	tarReader := tar.NewReader(gzReader)

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create destination directory: %w", err)
	}

	var extractedFiles []string

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read tar entry: %w", err)
		}

		if header.Typeflag != tar.TypeReg && header.Typeflag != tar.TypeDir {
			continue
		}

		targetPath := filepath.Join(destDir, header.Name)

		if header.Typeflag == tar.TypeDir {
			if err := os.MkdirAll(targetPath, os.FileMode(header.Mode)); err != nil {
				return nil, fmt.Errorf("failed to create directory %s: %w", targetPath, err)
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return nil, fmt.Errorf("failed to create parent directory: %w", err)
		}

		outFile, err := os.Create(targetPath)
		if err != nil {
			return nil, fmt.Errorf("failed to create file %s: %w", targetPath, err)
		}

		if _, err := io.Copy(outFile, tarReader); err != nil {
			outFile.Close()
			return nil, fmt.Errorf("failed to write file %s: %w", targetPath, err)
		}
		outFile.Close()

		if err := os.Chmod(targetPath, os.FileMode(header.Mode)); err != nil {
			return nil, fmt.Errorf("failed to set file mode: %w", err)
		}

		extractedFiles = append(extractedFiles, header.Name)
	}

	return extractedFiles, nil
}

// GeneratePackage generates a tar.gz package from a directory
func (m *Manager) GeneratePackage(sourceDir, productID, version string) (string, string, error) {
	packagePath := m.GetPackagePath(productID, version)
	checksumPath := m.GetChecksumPath(productID, version)

	if err := os.MkdirAll(filepath.Dir(packagePath), 0755); err != nil {
		return "", "", fmt.Errorf("failed to create package directory: %w", err)
	}

	outFile, err := os.Create(packagePath)
	if err != nil {
		return "", "", fmt.Errorf("failed to create package file: %w", err)
	}
	defer outFile.Close()

	gzWriter := gzip.NewWriter(outFile)
	defer gzWriter.Close()

	tarWriter := tar.NewWriter(gzWriter)
	defer tarWriter.Close()

	err = filepath.Walk(sourceDir, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(sourceDir, filePath)
		if err != nil {
			return fmt.Errorf("failed to get relative path: %w", err)
		}

		header := &tar.Header{
			Name:    relPath,
			Size:    info.Size(),
			Mode:    int64(info.Mode()),
			ModTime: info.ModTime(),
		}

		if err := tarWriter.WriteHeader(header); err != nil {
			return fmt.Errorf("failed to write tar header: %w", err)
		}

		file, err := os.Open(filePath)
		if err != nil {
			return fmt.Errorf("failed to open source file: %w", err)
		}
		defer file.Close()

		if _, err := io.Copy(tarWriter, file); err != nil {
			return fmt.Errorf("failed to write file to tar: %w", err)
		}

		return nil
	})

	if err != nil {
		os.Remove(packagePath)
		return "", "", fmt.Errorf("failed to create tar archive: %w", err)
	}

	if err := tarWriter.Close(); err != nil {
		os.Remove(packagePath)
		return "", "", fmt.Errorf("failed to close tar writer: %w", err)
	}

	if err := gzWriter.Close(); err != nil {
		os.Remove(packagePath)
		return "", "", fmt.Errorf("failed to close gzip writer: %w", err)
	}

	outFile.Close()

	checksum, err := m.CalculateChecksum(packagePath)
	if err != nil {
		os.Remove(packagePath)
		return "", "", fmt.Errorf("failed to calculate checksum: %w", err)
	}

	checksumContent := fmt.Sprintf("%s  upgrade.tar.gz", checksum)
	if err := os.WriteFile(checksumPath, []byte(checksumContent), 0644); err != nil {
		os.Remove(packagePath)
		return "", "", fmt.Errorf("failed to write checksum file: %w", err)
	}

	return packagePath, checksum, nil
}

// GetPackageMetadata returns metadata about a package
func (m *Manager) GetPackageMetadata(productID, version string) (*PackageMetadata, error) {
	packagePath := m.GetPackagePath(productID, version)

	if !m.FileExists(packagePath) {
		return nil, fmt.Errorf("package not found")
	}

	fileInfo, err := os.Stat(packagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get package info: %w", err)
	}

	checksum, err := m.CalculateChecksum(packagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate checksum: %w", err)
	}

	return &PackageMetadata{
		ProductID:   productID,
		Version:     version,
		PackagePath: packagePath,
		Checksum:    checksum,
		Size:        fileInfo.Size(),
		CreatedAt:   fileInfo.ModTime(),
	}, nil
}

// SavePackage saves an uploaded package and its checksum
func (m *Manager) SavePackage(packageReader io.Reader, productID, version string) (string, string, error) {
	packagePath := m.GetPackagePath(productID, version)
	checksumPath := m.GetChecksumPath(productID, version)

	if err := os.MkdirAll(filepath.Dir(packagePath), 0755); err != nil {
		return "", "", fmt.Errorf("failed to create package directory: %w", err)
	}

	tempPath := packagePath + ".tmp"
	outFile, err := os.Create(tempPath)
	if err != nil {
		return "", "", fmt.Errorf("failed to create temporary file: %w", err)
	}

	hash := sha256.New()
	multiWriter := io.MultiWriter(outFile, hash)

	if _, err := io.Copy(multiWriter, packageReader); err != nil {
		outFile.Close()
		os.Remove(tempPath)
		return "", "", fmt.Errorf("failed to write package: %w", err)
	}
	outFile.Close()

	if isValid, err := m.ValidatePackage(tempPath); !isValid {
		os.Remove(tempPath)
		return "", "", fmt.Errorf("invalid package format: %w", err)
	}

	if err := os.Rename(tempPath, packagePath); err != nil {
		os.Remove(tempPath)
		return "", "", fmt.Errorf("failed to move package: %w", err)
	}

	checksum := hex.EncodeToString(hash.Sum(nil))
	checksumContent := fmt.Sprintf("%s  upgrade.tar.gz", checksum)
	if err := os.WriteFile(checksumPath, []byte(checksumContent), 0644); err != nil {
		os.Remove(packagePath)
		return "", "", fmt.Errorf("failed to write checksum file: %w", err)
	}

	return packagePath, checksum, nil
}
