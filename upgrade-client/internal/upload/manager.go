package upload

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"upgrade-client/internal/config"
)

// FileUploadManager manages file uploads for database and configuration files
type FileUploadManager struct {
	config     *config.ClientConfig
	httpClient *http.Client
}

// NewFileUploadManager creates a new FileUploadManager instance
func NewFileUploadManager(cfg *config.ClientConfig, httpClient *http.Client) *FileUploadManager {
	return &FileUploadManager{
		config:     cfg,
		httpClient: httpClient,
	}
}

// shouldUseFolderBased determines if folder-based upload should be used
// Returns true if the path-based configuration is not specified or empty
func (m *FileUploadManager) shouldUseFolderBased(fileType string) bool {
	switch fileType {
	case "database":
		// Use folder-based if database_files is not specified or empty
		return len(m.config.Upload.DatabaseFiles) == 0
	case "config":
		// Use folder-based if config_files is not specified or empty
		return len(m.config.Upload.ConfigFiles) == 0
	default:
		return false
	}
}

// validateFilePath checks if file exists and has correct extension
func (m *FileUploadManager) validateFilePath(path string, expectedExt string) error {
	// Check for non-empty string
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("file path must be a non-empty string")
	}

	// Check file extension
	if !strings.HasSuffix(path, expectedExt) {
		return fmt.Errorf("file must have %s extension, got: %s", expectedExt, path)
	}

	// Check if file exists
	absPath := path
	if !filepath.IsAbs(path) {
		// Convert relative path to absolute
		var err error
		absPath, err = filepath.Abs(path)
		if err != nil {
			return fmt.Errorf("failed to resolve absolute path: %w", err)
		}
	}

	info, err := os.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file does not exist: %s", path)
		}
		return fmt.Errorf("failed to access file: %w", err)
	}

	// Check if it's a regular file (not a directory)
	if info.IsDir() {
		return fmt.Errorf("path is a directory, not a file: %s", path)
	}

	return nil
}

// UploadDatabases uploads database files based on configuration
// Uses path-based approach if database_files is specified, otherwise falls back to folder-based
func (m *FileUploadManager) UploadDatabases() error {
	// Determine upload method
	useFolderBased := m.shouldUseFolderBased("database")

	if useFolderBased {
		// Log method selection
		fmt.Printf("Using folder-based database upload from db_dir: %s\n", m.config.Storage.DbDir)
		return m.uploadDatabasesFromFolder()
	}

	// Log method selection
	fmt.Printf("Using path-based database upload with %d specified files\n", len(m.config.Upload.DatabaseFiles))
	return m.uploadDatabasesFromPaths()
}

// uploadDatabasesFromPaths uploads database files specified in configuration
func (m *FileUploadManager) uploadDatabasesFromPaths() error {
	filePaths := m.config.Upload.DatabaseFiles

	// Validate and collect valid file paths
	var validPaths []string
	for _, path := range filePaths {
		err := m.validateFilePath(path, ".db")
		if err != nil {
			// Log warning and continue with remaining files
			fmt.Printf("Warning: Skipping database file %s: %v\n", path, err)
			continue
		}
		validPaths = append(validPaths, path)
	}

	if len(validPaths) == 0 {
		return fmt.Errorf("no valid database files to upload")
	}

	fmt.Printf("Found %d valid database files to upload\n", len(validPaths))

	// Upload the valid files
	return m.uploadFiles("database", validPaths)
}

// uploadDatabasesFromFolder uploads all .db files from the configured db_dir (backward compatibility)
func (m *FileUploadManager) uploadDatabasesFromFolder() error {
	dbDir := m.config.Storage.DbDir
	if dbDir == "" {
		return fmt.Errorf("db_dir not specified in configuration")
	}

	// Check if directory exists
	if _, err := os.Stat(dbDir); os.IsNotExist(err) {
		return fmt.Errorf("database directory does not exist: %s", dbDir)
	}

	// Find all .db files in directory
	dbFiles, err := filepath.Glob(filepath.Join(dbDir, "*.db"))
	if err != nil {
		return fmt.Errorf("failed to find database files: %w", err)
	}

	if len(dbFiles) == 0 {
		return fmt.Errorf("no .db files found in directory: %s", dbDir)
	}

	fmt.Printf("Found %d database files in directory: %s\n", len(dbFiles), dbDir)

	// Upload the files
	return m.uploadFiles("database", dbFiles)
}

// UploadLogs uploads log files from the configured log directory
func (m *FileUploadManager) UploadLogs() error {
	logDir := m.config.Logging.LogDir
	if logDir == "" {
		return fmt.Errorf("log_dir not specified in configuration")
	}

	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		return fmt.Errorf("log directory does not exist: %s", logDir)
	}

	// Find all .log files in directory
	logFiles, err := filepath.Glob(filepath.Join(logDir, "*.log"))
	if err != nil {
		return fmt.Errorf("failed to find log files: %w", err)
	}

	if len(logFiles) == 0 {
		return fmt.Errorf("no .log files found in directory: %s", logDir)
	}

	fmt.Printf("Found %d log files in directory: %s\n", len(logFiles), logDir)
	return m.uploadFiles("logs", logFiles)
}

// UploadConfigs uploads configuration files based on configuration
// Uses path-based approach if config_files is specified, otherwise skips (opt-in behavior)
func (m *FileUploadManager) UploadConfigs() error {
	// Determine upload method
	useFolderBased := m.shouldUseFolderBased("config")

	if useFolderBased {
		// Log method selection - config upload is opt-in, skip if not specified
		fmt.Println("Configuration file upload not specified, skipping (opt-in behavior)")
		return nil
	}

	// Log method selection
	fmt.Printf("Using path-based configuration upload with %d specified files\n", len(m.config.Upload.ConfigFiles))
	return m.uploadConfigsFromPaths()
}

// uploadConfigsFromPaths uploads configuration files specified in configuration
func (m *FileUploadManager) uploadConfigsFromPaths() error {
	filePaths := m.config.Upload.ConfigFiles

	// Validate and collect valid file paths
	var validPaths []string
	for _, path := range filePaths {
		err := m.validateFilePath(path, ".toml")
		if err != nil {
			// Log warning and continue with remaining files
			fmt.Printf("Warning: Skipping configuration file %s: %v\n", path, err)
			continue
		}
		validPaths = append(validPaths, path)
	}

	if len(validPaths) == 0 {
		return fmt.Errorf("no valid configuration files to upload")
	}

	fmt.Printf("Found %d valid configuration files to upload\n", len(validPaths))

	// Upload the valid files
	return m.uploadFiles("config", validPaths)
}

// FileUploadResult represents the result of uploading a single file
type FileUploadResult struct {
	FilePath string
	FileName string
	Success  bool
	Error    error
	Size     int64
}

// uploadFiles sends multiple files to server in a single multipart request
// Implements retry logic for network failures and tracks individual file status
func (m *FileUploadManager) uploadFiles(fileType string, filePaths []string) error {
	if len(filePaths) == 0 {
		return fmt.Errorf("no files to upload")
	}

	// Track individual file results
	results := make([]FileUploadResult, 0, len(filePaths))

	// Prepare files for upload - skip unreadable files
	var readableFiles []string
	for _, path := range filePaths {
		// Try to open and read file
		file, err := os.Open(path)
		if err != nil {
			// Log error and skip this file
			fmt.Printf("Warning: Cannot read file %s: %v, skipping\n", path, err)
			results = append(results, FileUploadResult{
				FilePath: path,
				FileName: filepath.Base(path),
				Success:  false,
				Error:    fmt.Errorf("cannot read file: %w", err),
				Size:     0,
			})
			continue
		}

		// Get file size
		_, err = file.Stat()
		file.Close()
		if err != nil {
			fmt.Printf("Warning: Cannot stat file %s: %v, skipping\n", path, err)
			results = append(results, FileUploadResult{
				FilePath: path,
				FileName: filepath.Base(path),
				Success:  false,
				Error:    fmt.Errorf("cannot stat file: %w", err),
				Size:     0,
			})
			continue
		}

		readableFiles = append(readableFiles, path)
	}

	// If no files are readable, return error
	if len(readableFiles) == 0 {
		return fmt.Errorf("no readable files to upload")
	}

	fmt.Printf("Uploading %d readable %s files (skipped %d unreadable)\n",
		len(readableFiles), fileType, len(filePaths)-len(readableFiles))

	// Perform upload with retry logic
	var uploadErr error
	maxRetries := 3
	retryDelay := 1 * time.Second

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			fmt.Printf("Retry attempt %d/%d for %s upload after %v\n",
				attempt, maxRetries, fileType, retryDelay)
			time.Sleep(retryDelay)
			retryDelay *= 2 // Exponential backoff
		}

		uploadErr = m.performMultipartUpload(fileType, readableFiles, &results)

		// If upload succeeded, break retry loop
		if uploadErr == nil {
			break
		}

		// Check if error is retryable (network error)
		if !isNetworkError(uploadErr) {
			// Non-network error, don't retry
			fmt.Printf("Non-retryable error during upload: %v\n", uploadErr)
			break
		}

		fmt.Printf("Network error during upload (attempt %d/%d): %v\n",
			attempt+1, maxRetries+1, uploadErr)
	}

	// Report results
	successCount := 0
	failureCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
			fmt.Printf("✓ Uploaded: %s (%d bytes)\n", result.FileName, result.Size)
		} else {
			failureCount++
			fmt.Printf("✗ Failed: %s - %v\n", result.FileName, result.Error)
		}
	}

	fmt.Printf("Upload summary: %d succeeded, %d failed out of %d total files\n",
		successCount, failureCount, len(filePaths))

	// Return error if upload failed after all retries
	if uploadErr != nil {
		return fmt.Errorf("upload failed after %d retries: %w", maxRetries, uploadErr)
	}

	// Return success even if some files were skipped (partial success)
	return nil
}

// performMultipartUpload packs files into tar.gz and uploads as a single request body
func (m *FileUploadManager) performMultipartUpload(fileType string, filePaths []string, results *[]FileUploadResult) error {
	// Pack all files into tar.gz
	body := &bytes.Buffer{}
	gzWriter := gzip.NewWriter(body)
	tarWriter := tar.NewWriter(gzWriter)

	for _, path := range filePaths {
		file, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("failed to open file %s: %w", path, err)
		}

		stat, err := file.Stat()
		if err != nil {
			file.Close()
			return fmt.Errorf("failed to stat file %s: %w", path, err)
		}

		header := &tar.Header{
			Name:    filepath.Base(path),
			Size:    stat.Size(),
			Mode:    int64(stat.Mode()),
			ModTime: stat.ModTime(),
		}
		if err := tarWriter.WriteHeader(header); err != nil {
			file.Close()
			return fmt.Errorf("failed to write tar header for %s: %w", path, err)
		}

		written, err := io.Copy(tarWriter, file)
		file.Close()
		if err != nil {
			return fmt.Errorf("failed to write file %s to tar: %w", path, err)
		}

		*results = append(*results, FileUploadResult{
			FilePath: path,
			FileName: filepath.Base(path),
			Success:  false,
			Error:    nil,
			Size:     written,
		})
	}

	if err := tarWriter.Close(); err != nil {
		return fmt.Errorf("failed to close tar writer: %w", err)
	}
	if err := gzWriter.Close(); err != nil {
		return fmt.Errorf("failed to close gzip writer: %w", err)
	}

	compressedSize := body.Len()
	fmt.Printf("Packed %d files into tar.gz: %d bytes\n", len(filePaths), compressedSize)

	// Construct upload URL
	uploadURL := fmt.Sprintf("%s/api/device/uploads/%s?device_id=%s",
		m.config.Client.ServerURL,
		fileType,
		m.config.Client.DeviceID)

	req, err := http.NewRequest("POST", uploadURL, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-tar")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var uploadResp struct {
		Success       bool `json:"success"`
		UploadedFiles []struct {
			Filename string `json:"filename"`
			Size     int64  `json:"size"`
			Path     string `json:"path"`
		} `json:"uploaded_files"`
		TotalSize int64  `json:"total_size"`
		Timestamp string `json:"timestamp"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&uploadResp); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	for i := range *results {
		(*results)[i].Success = true
	}

	fmt.Printf("Upload successful: %d files, %d bytes total, timestamp: %s\n",
		len(uploadResp.UploadedFiles), uploadResp.TotalSize, uploadResp.Timestamp)

	return nil
}

// isNetworkError checks if an error is a network-related error that should be retried
func isNetworkError(err error) bool {
	if err == nil {
		return false
	}

	// Check for common network error patterns
	errStr := err.Error()
	networkErrors := []string{
		"network error",
		"connection refused",
		"connection reset",
		"timeout",
		"temporary failure",
		"no such host",
		"network is unreachable",
		"temporarily unavailable",
		"service unavailable",
		"status 503",
		"status 502",
		"status 504",
	}

	for _, pattern := range networkErrors {
		if strings.Contains(strings.ToLower(errStr), pattern) {
			return true
		}
	}

	return false
}

// PackageCurrentPartition packages all files from the current partition into a tar.gz file
// Returns the package path, checksum, and error
func (m *FileUploadManager) PackageCurrentPartition(partitionPath string) (string, string, error) {
	timestamp := time.Now().Format("20060102-150405")
	tempDir := os.TempDir()
	packagePath := filepath.Join(tempDir, fmt.Sprintf("upload-%s.tar.gz", timestamp))

	if _, err := os.Stat(partitionPath); os.IsNotExist(err) {
		return "", "", fmt.Errorf("partition directory does not exist: %s", partitionPath)
	}

	outFile, err := os.Create(packagePath)
	if err != nil {
		return "", "", fmt.Errorf("failed to create package file: %w", err)
	}
	defer outFile.Close()

	hash := sha256.New()
	multiWriter := io.MultiWriter(outFile, hash)

	gzWriter := gzip.NewWriter(multiWriter)
	defer gzWriter.Close()

	tarWriter := tar.NewWriter(gzWriter)
	defer tarWriter.Close()

	var totalSize int64
	var fileCount int

	err = filepath.Walk(partitionPath, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(partitionPath, filePath)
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
			return fmt.Errorf("failed to open file %s: %w", filePath, err)
		}
		defer file.Close()

		written, err := io.Copy(tarWriter, file)
		if err != nil {
			return fmt.Errorf("failed to write file to tar: %w", err)
		}

		totalSize += written
		fileCount++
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

	checksum := hex.EncodeToString(hash.Sum(nil))

	fmt.Printf("Packaged %d files from %s, total size: %d bytes\n", fileCount, partitionPath, totalSize)
	fmt.Printf("Package created: %s, checksum: %s\n", packagePath, checksum)

	return packagePath, checksum, nil
}

// UploadPackage uploads a package to the server
func (m *FileUploadManager) UploadPackage(packagePath string) error {
	file, err := os.Open(packagePath)
	if err != nil {
		return fmt.Errorf("failed to open package file: %w", err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	uploadURL := fmt.Sprintf("%s/api/device/uploads/package?device_id=%s",
		m.config.Client.ServerURL,
		m.config.Client.DeviceID)

	var lastErr error
	maxRetries := 3
	retryDelay := 1 * time.Second

	for attempt := 1; attempt <= maxRetries; attempt++ {
		if attempt > 1 {
			fmt.Printf("Retry attempt %d/%d after %v\n", attempt, maxRetries, retryDelay)
			time.Sleep(retryDelay)
			retryDelay *= 2
		}

		if _, err := file.Seek(0, 0); err != nil {
			lastErr = fmt.Errorf("failed to seek file: %w", err)
			continue
		}

		req, err := http.NewRequest("POST", uploadURL, file)
		if err != nil {
			lastErr = fmt.Errorf("failed to create request: %w", err)
			continue
		}

		req.Header.Set("Content-Type", "application/gzip")
		req.ContentLength = fileInfo.Size()

		resp, err := m.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("network error: %w", err)
			if isNetworkError(err) {
				continue
			}
			break
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			lastErr = fmt.Errorf("server returned status %d: %s", resp.StatusCode, string(body))
			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				break
			}
			continue
		}

		fmt.Printf("Package uploaded successfully: %s\n", packagePath)

		if err := os.Remove(packagePath); err != nil {
			fmt.Printf("Warning: failed to remove temporary package file: %v\n", err)
		} else {
			fmt.Printf("Removed temporary package file: %s\n", packagePath)
		}

		return nil
	}

	fmt.Printf("Package upload failed after %d retries, keeping file for debugging: %s\n", maxRetries, packagePath)
	return fmt.Errorf("upload failed after %d retries: %w", maxRetries, lastErr)
}

// CleanupTempPackage removes a temporary package file
func (m *FileUploadManager) CleanupTempPackage(packagePath string) error {
	if _, err := os.Stat(packagePath); os.IsNotExist(err) {
		return nil
	}
	return os.Remove(packagePath)
}
