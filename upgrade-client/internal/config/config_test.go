package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateUploadConfig_ValidDatabaseFiles(t *testing.T) {
	cfg := &ClientConfig{
		Upload: UploadSection{
			DatabaseFiles: []string{"./db/example.db", "./db/example1.db"},
		},
	}
	
	err := ValidateUploadConfig(cfg)
	if err != nil {
		t.Errorf("Expected no error for valid database files, got: %v", err)
	}
}

func TestValidateUploadConfig_ValidConfigFiles(t *testing.T) {
	cfg := &ClientConfig{
		Upload: UploadSection{
			ConfigFiles: []string{"./config/app.toml", "./config/client.toml"},
		},
	}
	
	err := ValidateUploadConfig(cfg)
	if err != nil {
		t.Errorf("Expected no error for valid config files, got: %v", err)
	}
}

func TestValidateUploadConfig_EmptyArrays(t *testing.T) {
	cfg := &ClientConfig{
		Upload: UploadSection{
			DatabaseFiles: []string{},
			ConfigFiles:   []string{},
		},
	}
	
	err := ValidateUploadConfig(cfg)
	if err != nil {
		t.Errorf("Expected no error for empty arrays, got: %v", err)
	}
}

func TestValidateUploadConfig_InvalidDatabaseExtension(t *testing.T) {
	cfg := &ClientConfig{
		Upload: UploadSection{
			DatabaseFiles: []string{"./db/example.txt"},
		},
	}
	
	err := ValidateUploadConfig(cfg)
	if err == nil {
		t.Error("Expected error for invalid database file extension, got nil")
	}
	
	expectedMsg := "upload.database_files[0] must have .db extension"
	if err != nil && !contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error message to contain '%s', got: %v", expectedMsg, err)
	}
}

func TestValidateUploadConfig_InvalidConfigExtension(t *testing.T) {
	cfg := &ClientConfig{
		Upload: UploadSection{
			ConfigFiles: []string{"./config/app.txt"},
		},
	}
	
	err := ValidateUploadConfig(cfg)
	if err == nil {
		t.Error("Expected error for invalid config file extension, got nil")
	}
	
	expectedMsg := "upload.config_files[0] must have .toml extension"
	if err != nil && !contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error message to contain '%s', got: %v", expectedMsg, err)
	}
}

func TestValidateUploadConfig_EmptyString(t *testing.T) {
	cfg := &ClientConfig{
		Upload: UploadSection{
			DatabaseFiles: []string{""},
		},
	}
	
	err := ValidateUploadConfig(cfg)
	if err == nil {
		t.Error("Expected error for empty string, got nil")
	}
	
	expectedMsg := "upload.database_files[0] must be a non-empty string"
	if err != nil && !contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error message to contain '%s', got: %v", expectedMsg, err)
	}
}

func TestValidateUploadConfig_WhitespaceString(t *testing.T) {
	cfg := &ClientConfig{
		Upload: UploadSection{
			ConfigFiles: []string{"   "},
		},
	}
	
	err := ValidateUploadConfig(cfg)
	if err == nil {
		t.Error("Expected error for whitespace-only string, got nil")
	}
	
	expectedMsg := "upload.config_files[0] must be a non-empty string"
	if err != nil && !contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error message to contain '%s', got: %v", expectedMsg, err)
	}
}

func TestLoadClientConfig_WithValidUploadSection(t *testing.T) {
	// Create a temporary config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test_config.toml")
	
	configContent := `[client]
server_url = "http://localhost:8080"
product_id = "test"
device_id = "test-device"

[upload]
database_files = ["./db/example.db"]
config_files = ["./config/app.toml"]
`
	
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}
	
	cfg, err := LoadClientConfig(configPath)
	if err != nil {
		t.Errorf("Expected no error loading valid config, got: %v", err)
	}
	
	if cfg == nil {
		t.Fatal("Expected config to be loaded, got nil")
	}
	
	if len(cfg.Upload.DatabaseFiles) != 1 || cfg.Upload.DatabaseFiles[0] != "./db/example.db" {
		t.Errorf("Expected database_files to be ['./db/example.db'], got: %v", cfg.Upload.DatabaseFiles)
	}
	
	if len(cfg.Upload.ConfigFiles) != 1 || cfg.Upload.ConfigFiles[0] != "./config/app.toml" {
		t.Errorf("Expected config_files to be ['./config/app.toml'], got: %v", cfg.Upload.ConfigFiles)
	}
}

func TestLoadClientConfig_WithInvalidUploadSection(t *testing.T) {
	// Create a temporary config file with invalid upload section
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test_config.toml")
	
	configContent := `[client]
server_url = "http://localhost:8080"
product_id = "test"
device_id = "test-device"

[upload]
database_files = ["./db/example.txt"]
`
	
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}
	
	_, err = LoadClientConfig(configPath)
	if err == nil {
		t.Error("Expected error loading config with invalid database file extension, got nil")
	}
	
	expectedMsg := "upload.database_files[0] must have .db extension"
	if err != nil && !contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error message to contain '%s', got: %v", expectedMsg, err)
	}
}

func TestLoadClientConfig_WithoutUploadSection(t *testing.T) {
	// Create a temporary config file without upload section
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test_config.toml")
	
	configContent := `[client]
server_url = "http://localhost:8080"
product_id = "test"
device_id = "test-device"
`
	
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}
	
	cfg, err := LoadClientConfig(configPath)
	if err != nil {
		t.Errorf("Expected no error loading config without upload section, got: %v", err)
	}
	
	if cfg == nil {
		t.Fatal("Expected config to be loaded, got nil")
	}
	
	// Empty arrays should be valid (backward compatibility)
	if len(cfg.Upload.DatabaseFiles) != 0 {
		t.Errorf("Expected empty database_files array, got: %v", cfg.Upload.DatabaseFiles)
	}
	
	if len(cfg.Upload.ConfigFiles) != 0 {
		t.Errorf("Expected empty config_files array, got: %v", cfg.Upload.ConfigFiles)
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && 
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || 
		len(s) > len(substr) && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
