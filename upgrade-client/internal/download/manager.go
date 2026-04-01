package download

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"upgrade-client/internal/config"
)

// ConfigDownloadManager manages configuration file downloads and replacements
type ConfigDownloadManager struct {
	config     *config.ClientConfig
	httpClient *http.Client
}

// NewConfigDownloadManager creates a new ConfigDownloadManager instance
func NewConfigDownloadManager(cfg *config.ClientConfig, httpClient *http.Client) *ConfigDownloadManager {
	return &ConfigDownloadManager{
		config:     cfg,
		httpClient: httpClient,
	}
}

// downloadConfigFile downloads a configuration file from the server
func (m *ConfigDownloadManager) downloadConfigFile(filename string) ([]byte, error) {
	// Build download URL
	baseURL := m.config.Client.ServerURL
	downloadURL := fmt.Sprintf("%s/api/download/config", baseURL)

	// Add query parameters
	params := url.Values{}
	params.Add("device_id", m.config.Client.DeviceID)
	params.Add("filename", filename)

	fullURL := fmt.Sprintf("%s?%s", downloadURL, params.Encode())

	fmt.Printf("Downloading config file: %s from %s\n", filename, fullURL)

	// Create HTTP request
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create download request: %w", err)
	}

	// Send request
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download config file: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("server returned status %d: %s", resp.StatusCode, string(body))
	}

	// Read response body
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	fmt.Printf("Successfully downloaded config file: %s (%d bytes)\n", filename, len(content))

	return content, nil
}

// createBackup creates a timestamped backup of the existing config file.
// The backup is placed in the configured backup directory with the format:
// {backup_dir}/{original_filename}.{timestamp}
// Returns an error if the source file cannot be read or the backup cannot be written.
func (m *ConfigDownloadManager) createBackup(filePath string) error {
	// Ensure the source file exists
	srcInfo, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			// Nothing to back up
			return nil
		}
		return fmt.Errorf("failed to stat source file %s: %w", filePath, err)
	}
	if srcInfo.IsDir() {
		return fmt.Errorf("source path is a directory, not a file: %s", filePath)
	}

	// Determine backup directory
	backupDir := m.config.Backup.BackupDir
	if backupDir == "" {
		backupDir = "./backups"
	}

	// Create backup directory if it doesn't exist
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return fmt.Errorf("failed to create backup directory %s: %w", backupDir, err)
	}

	// Build backup file path: {backup_dir}/{original_filename}.{timestamp}
	timestamp := time.Now().Format("2006-01-02-150405")
	originalName := filepath.Base(filePath)
	backupName := fmt.Sprintf("%s.%s", originalName, timestamp)
	backupPath := filepath.Join(backupDir, backupName)

	// Read source file
	srcData, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read source file %s: %w", filePath, err)
	}

	// Write backup file
	if err := os.WriteFile(backupPath, srcData, 0644); err != nil {
		return fmt.Errorf("failed to write backup file %s: %w", backupPath, err)
	}

	fmt.Printf("Created backup: %s\n", backupPath)
	return nil
}

// listBackups returns all backup files for the given config file, sorted oldest first.
// Backup files are identified by the pattern: {backup_dir}/{original_filename}.*
func (m *ConfigDownloadManager) listBackups(filePath string) ([]string, error) {
	backupDir := m.config.Backup.BackupDir
	if backupDir == "" {
		backupDir = "./backups"
	}

	originalName := filepath.Base(filePath)
	prefix := originalName + "."

	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read backup directory %s: %w", backupDir, err)
	}

	var backups []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), prefix) {
			backups = append(backups, filepath.Join(backupDir, entry.Name()))
		}
	}

	// Sort by filename (which encodes the timestamp) so oldest comes first
	sort.Strings(backups)
	return backups, nil
}

// cleanupOldBackups removes the oldest backups when the number of backups exceeds
// the configured max_config_backups limit.
func (m *ConfigDownloadManager) cleanupOldBackups(filePath string) error {
	maxBackups := m.config.Backup.MaxConfigBackups
	if maxBackups <= 0 {
		maxBackups = 5
	}

	backups, err := m.listBackups(filePath)
	if err != nil {
		return fmt.Errorf("failed to list backups: %w", err)
	}

	// Delete oldest backups until we are within the limit
	for len(backups) > maxBackups {
		oldest := backups[0]
		if err := os.Remove(oldest); err != nil {
			return fmt.Errorf("failed to remove old backup %s: %w", oldest, err)
		}
		fmt.Printf("Removed old backup: %s\n", oldest)
		backups = backups[1:]
	}

	return nil
}

// replaceConfigFile atomically replaces a configuration file with new content.
// The atomic write ensures that download failures leave the original file unchanged.
// filename-based replacement preserves the original path and only replaces content.
func (m *ConfigDownloadManager) replaceConfigFile(filePath string, content []byte) error {
	// Create parent directory if it doesn't exist
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Generate atomic write path: write to temp file first
	tempPath := filePath + ".tmp." + time.Now().Format("20060102150405")

	// Write to temp file
	if err := os.WriteFile(tempPath, content, 0644); err != nil {
		return fmt.Errorf("failed to write temp file %s: %w", tempPath, err)
	}

	// Atomic rename (on Unix systems, rename is atomic)
	if err := os.Rename(tempPath, filePath); err != nil {
		// Clean up temp file on failure
		os.Remove(tempPath)
		return fmt.Errorf("failed to replace file %s: %w", filePath, err)
	}

	fmt.Printf("Successfully replaced config file: %s\n", filePath)
	return nil
}

// DownloadAndReplaceConfig orchestrates the full workflow:
// 1. Create backup of existing config
// 2. Download new config from server
// 3. Cleanup old backups
// 4. Atomically replace config file
// On any failure, the original file remains unchanged.
func (m *ConfigDownloadManager) DownloadAndReplaceConfig(filename string) error {
	// Determine the target file path based on filename
	var targetPath string

	// Check if filename is an absolute path or just a filename
	if filepath.IsAbs(filename) {
		targetPath = filename
	} else {
		// Use filename-based replacement - preserve the original path
		// For config files, default to current directory
		targetPath = filename
	}

	fmt.Printf("Starting config download and replace for: %s\n", targetPath)

	// Step 1: Create backup if file exists
	if err := m.createBackup(targetPath); err != nil {
		return fmt.Errorf("backup creation failed: %w", err)
	}

	// Step 2: Download new config from server
	content, err := m.downloadConfigFile(filepath.Base(filename))
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}

	// Step 3: Cleanup old backups (after successful download)
	if err := m.cleanupOldBackups(targetPath); err != nil {
		// Log warning but don't fail - backup cleanup is not critical
		fmt.Printf("Warning: failed to cleanup old backups: %v\n", err)
	}

	// Step 4: Atomically replace config file
	if err := m.replaceConfigFile(targetPath, content); err != nil {
		return fmt.Errorf("replace failed: %w", err)
	}

	fmt.Printf("Config file successfully replaced: %s\n", targetPath)
	return nil
}
