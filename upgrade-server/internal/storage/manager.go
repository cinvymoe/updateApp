package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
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
