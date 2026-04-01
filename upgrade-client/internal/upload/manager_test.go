package upload

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"upgrade-client/internal/config"
)

// TestNewFileUploadManager tests the constructor
func TestNewFileUploadManager(t *testing.T) {
	cfg := &config.ClientConfig{}
	httpClient := &http.Client{Timeout: 10 * time.Second}

	manager := NewFileUploadManager(cfg, httpClient)

	if manager == nil {
		t.Fatal("NewFileUploadManager returned nil")
	}

	if manager.config != cfg {
		t.Error("config not set correctly")
	}

	if manager.httpClient != httpClient {
		t.Error("httpClient not set correctly")
	}
}

// TestShouldUseFolderBased tests the shouldUseFolderBased method
func TestShouldUseFolderBased(t *testing.T) {
	tests := []struct {
		name         string
		config       *config.ClientConfig
		fileType     string
		expected     bool
		description  string
	}{
		{
			name: "database with empty array",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					DatabaseFiles: []string{},
				},
			},
			fileType:    "database",
			expected:    true,
			description: "should use folder-based when database_files is empty",
		},
		{
			name: "database with specified files",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					DatabaseFiles: []string{"./db/example.db"},
				},
			},
			fileType:    "database",
			expected:    false,
			description: "should use path-based when database_files is specified",
		},
		{
			name: "config with empty array",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					ConfigFiles: []string{},
				},
			},
			fileType:    "config",
			expected:    true,
			description: "should use folder-based when config_files is empty",
		},
		{
			name: "config with specified files",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					ConfigFiles: []string{"./config/app.toml"},
				},
			},
			fileType:    "config",
			expected:    false,
			description: "should use path-based when config_files is specified",
		},
		{
			name:        "unknown file type",
			config:      &config.ClientConfig{},
			fileType:    "unknown",
			expected:    false,
			description: "should return false for unknown file types",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewFileUploadManager(tt.config, &http.Client{})
			result := manager.shouldUseFolderBased(tt.fileType)

			if result != tt.expected {
				t.Errorf("%s: expected %v, got %v", tt.description, tt.expected, result)
			}
		})
	}
}

// TestValidateFilePath tests the validateFilePath method
func TestValidateFilePath(t *testing.T) {
	// Create a temporary directory for test files
	tempDir := t.TempDir()

	// Create test files
	validDbFile := filepath.Join(tempDir, "test.db")
	if err := os.WriteFile(validDbFile, []byte("test"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	validTomlFile := filepath.Join(tempDir, "test.toml")
	if err := os.WriteFile(validTomlFile, []byte("test"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create a directory to test directory rejection
	testDir := filepath.Join(tempDir, "testdir.db")
	if err := os.Mkdir(testDir, 0755); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	tests := []struct {
		name        string
		path        string
		expectedExt string
		shouldError bool
		description string
	}{
		{
			name:        "valid db file",
			path:        validDbFile,
			expectedExt: ".db",
			shouldError: false,
			description: "should accept valid .db file",
		},
		{
			name:        "valid toml file",
			path:        validTomlFile,
			expectedExt: ".toml",
			shouldError: false,
			description: "should accept valid .toml file",
		},
		{
			name:        "empty path",
			path:        "",
			expectedExt: ".db",
			shouldError: true,
			description: "should reject empty path",
		},
		{
			name:        "whitespace only path",
			path:        "   ",
			expectedExt: ".db",
			shouldError: true,
			description: "should reject whitespace-only path",
		},
		{
			name:        "wrong extension",
			path:        validDbFile,
			expectedExt: ".toml",
			shouldError: true,
			description: "should reject file with wrong extension",
		},
		{
			name:        "non-existent file",
			path:        filepath.Join(tempDir, "nonexistent.db"),
			expectedExt: ".db",
			shouldError: true,
			description: "should reject non-existent file",
		},
		{
			name:        "directory instead of file",
			path:        testDir,
			expectedExt: ".db",
			shouldError: true,
			description: "should reject directory",
		},
	}

	manager := NewFileUploadManager(&config.ClientConfig{}, &http.Client{})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := manager.validateFilePath(tt.path, tt.expectedExt)

			if tt.shouldError && err == nil {
				t.Errorf("%s: expected error but got none", tt.description)
			}

			if !tt.shouldError && err != nil {
				t.Errorf("%s: expected no error but got: %v", tt.description, err)
			}
		})
	}
}

// TestUploadDatabases_PathBased tests path-based database upload
func TestUploadDatabases_PathBased(t *testing.T) {
	// Create a temporary directory for test files
	tempDir := t.TempDir()

	// Create test database files
	db1 := filepath.Join(tempDir, "test1.db")
	if err := os.WriteFile(db1, []byte("test1"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	db2 := filepath.Join(tempDir, "test2.db")
	if err := os.WriteFile(db2, []byte("test2"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	tests := []struct {
		name          string
		config        *config.ClientConfig
		shouldError   bool
		description   string
		expectedFiles int
	}{
		{
			name: "upload multiple valid files",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					DatabaseFiles: []string{db1, db2},
				},
			},
			shouldError:   false,
			description:   "should upload multiple valid database files",
			expectedFiles: 2,
		},
		{
			name: "upload single file",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					DatabaseFiles: []string{db1},
				},
			},
			shouldError:   false,
			description:   "should upload single database file",
			expectedFiles: 1,
		},
		{
			name: "skip missing file and continue",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					DatabaseFiles: []string{
						db1,
						filepath.Join(tempDir, "missing.db"),
						db2,
					},
				},
			},
			shouldError:   false,
			description:   "should skip missing file and continue with valid files",
			expectedFiles: 2,
		},
		{
			name: "all files missing",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					DatabaseFiles: []string{
						filepath.Join(tempDir, "missing1.db"),
						filepath.Join(tempDir, "missing2.db"),
					},
				},
			},
			shouldError:   true,
			description:   "should error when all files are missing",
			expectedFiles: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewFileUploadManager(tt.config, &http.Client{})
			err := manager.UploadDatabases()

			if tt.shouldError && err == nil {
				t.Errorf("%s: expected error but got none", tt.description)
			}

			if !tt.shouldError && err != nil {
				t.Errorf("%s: expected no error but got: %v", tt.description, err)
			}
		})
	}
}

// TestUploadDatabases_FolderBased tests folder-based database upload (backward compatibility)
func TestUploadDatabases_FolderBased(t *testing.T) {
	// Create a temporary directory for test files
	tempDir := t.TempDir()
	dbDir := filepath.Join(tempDir, "db")
	if err := os.Mkdir(dbDir, 0755); err != nil {
		t.Fatalf("failed to create db directory: %v", err)
	}

	// Create test database files in the directory
	db1 := filepath.Join(dbDir, "test1.db")
	if err := os.WriteFile(db1, []byte("test1"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	db2 := filepath.Join(dbDir, "test2.db")
	if err := os.WriteFile(db2, []byte("test2"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	tests := []struct {
		name        string
		config      *config.ClientConfig
		shouldError bool
		description string
	}{
		{
			name: "folder-based upload with empty database_files",
			config: &config.ClientConfig{
				Storage: config.StorageSection{
					DbDir: dbDir,
				},
				Upload: config.UploadSection{
					DatabaseFiles: []string{},
				},
			},
			shouldError: false,
			description: "should use folder-based upload when database_files is empty",
		},
		{
			name: "folder-based upload with nil database_files",
			config: &config.ClientConfig{
				Storage: config.StorageSection{
					DbDir: dbDir,
				},
				Upload: config.UploadSection{
					DatabaseFiles: nil,
				},
			},
			shouldError: false,
			description: "should use folder-based upload when database_files is nil",
		},
		{
			name: "folder-based upload with missing db_dir",
			config: &config.ClientConfig{
				Storage: config.StorageSection{
					DbDir: "",
				},
				Upload: config.UploadSection{
					DatabaseFiles: []string{},
				},
			},
			shouldError: true,
			description: "should error when db_dir is not specified",
		},
		{
			name: "folder-based upload with non-existent directory",
			config: &config.ClientConfig{
				Storage: config.StorageSection{
					DbDir: filepath.Join(tempDir, "nonexistent"),
				},
				Upload: config.UploadSection{
					DatabaseFiles: []string{},
				},
			},
			shouldError: true,
			description: "should error when db_dir does not exist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewFileUploadManager(tt.config, &http.Client{})
			err := manager.UploadDatabases()

			if tt.shouldError && err == nil {
				t.Errorf("%s: expected error but got none", tt.description)
			}

			if !tt.shouldError && err != nil {
				t.Errorf("%s: expected no error but got: %v", tt.description, err)
			}
		})
	}
}

// TestUploadDatabases_MethodSelection tests that the correct upload method is selected
func TestUploadDatabases_MethodSelection(t *testing.T) {
	// Create a temporary directory for test files
	tempDir := t.TempDir()
	dbDir := filepath.Join(tempDir, "db")
	if err := os.Mkdir(dbDir, 0755); err != nil {
		t.Fatalf("failed to create db directory: %v", err)
	}

	// Create test database files
	db1 := filepath.Join(tempDir, "test1.db")
	if err := os.WriteFile(db1, []byte("test1"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create a file in the db directory
	dbDirFile := filepath.Join(dbDir, "folder.db")
	if err := os.WriteFile(dbDirFile, []byte("folder"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Test that path-based takes precedence over folder-based
	cfg := &config.ClientConfig{
		Storage: config.StorageSection{
			DbDir: dbDir,
		},
		Upload: config.UploadSection{
			DatabaseFiles: []string{db1},
		},
	}

	manager := NewFileUploadManager(cfg, &http.Client{})
	
	// Verify that path-based is used (not folder-based)
	useFolderBased := manager.shouldUseFolderBased("database")
	if useFolderBased {
		t.Error("Expected path-based upload to be used when database_files is specified, but folder-based was selected")
	}

	// Execute upload - should use path-based
	err := manager.UploadDatabases()
	if err != nil {
		t.Errorf("Expected no error but got: %v", err)
	}
}

// TestUploadConfigs_PathBased tests path-based configuration file upload
func TestUploadConfigs_PathBased(t *testing.T) {
	// Create a temporary directory for test files
	tempDir := t.TempDir()

	// Create test configuration files
	config1 := filepath.Join(tempDir, "app.toml")
	if err := os.WriteFile(config1, []byte("test1"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	config2 := filepath.Join(tempDir, "client.toml")
	if err := os.WriteFile(config2, []byte("test2"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	tests := []struct {
		name          string
		config        *config.ClientConfig
		shouldError   bool
		description   string
		expectedFiles int
	}{
		{
			name: "upload multiple valid config files",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					ConfigFiles: []string{config1, config2},
				},
			},
			shouldError:   false,
			description:   "should upload multiple valid configuration files",
			expectedFiles: 2,
		},
		{
			name: "upload single config file",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					ConfigFiles: []string{config1},
				},
			},
			shouldError:   false,
			description:   "should upload single configuration file",
			expectedFiles: 1,
		},
		{
			name: "skip missing config file and continue",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					ConfigFiles: []string{
						config1,
						filepath.Join(tempDir, "missing.toml"),
						config2,
					},
				},
			},
			shouldError:   false,
			description:   "should skip missing file and continue with valid files",
			expectedFiles: 2,
		},
		{
			name: "all config files missing",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					ConfigFiles: []string{
						filepath.Join(tempDir, "missing1.toml"),
						filepath.Join(tempDir, "missing2.toml"),
					},
				},
			},
			shouldError:   true,
			description:   "should error when all files are missing",
			expectedFiles: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewFileUploadManager(tt.config, &http.Client{})
			err := manager.UploadConfigs()

			if tt.shouldError && err == nil {
				t.Errorf("%s: expected error but got none", tt.description)
			}

			if !tt.shouldError && err != nil {
				t.Errorf("%s: expected no error but got: %v", tt.description, err)
			}
		})
	}
}

// TestUploadConfigs_OptInBehavior tests that config upload is opt-in
func TestUploadConfigs_OptInBehavior(t *testing.T) {
	tests := []struct {
		name        string
		config      *config.ClientConfig
		shouldError bool
		description string
	}{
		{
			name: "skip upload when config_files is empty",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					ConfigFiles: []string{},
				},
			},
			shouldError: false,
			description: "should skip upload when config_files is empty (opt-in behavior)",
		},
		{
			name: "skip upload when config_files is nil",
			config: &config.ClientConfig{
				Upload: config.UploadSection{
					ConfigFiles: nil,
				},
			},
			shouldError: false,
			description: "should skip upload when config_files is nil (opt-in behavior)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewFileUploadManager(tt.config, &http.Client{})
			err := manager.UploadConfigs()

			if tt.shouldError && err == nil {
				t.Errorf("%s: expected error but got none", tt.description)
			}

			if !tt.shouldError && err != nil {
				t.Errorf("%s: expected no error but got: %v", tt.description, err)
			}
		})
	}
}

// TestUploadConfigs_MethodSelection tests that config upload uses path-based method
func TestUploadConfigs_MethodSelection(t *testing.T) {
	// Create a temporary directory for test files
	tempDir := t.TempDir()

	// Create test configuration file
	config1 := filepath.Join(tempDir, "app.toml")
	if err := os.WriteFile(config1, []byte("test1"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Test that path-based is used when config_files is specified
	cfg := &config.ClientConfig{
		Upload: config.UploadSection{
			ConfigFiles: []string{config1},
		},
	}

	manager := NewFileUploadManager(cfg, &http.Client{})
	
	// Verify that path-based is used
	useFolderBased := manager.shouldUseFolderBased("config")
	if useFolderBased {
		t.Error("Expected path-based upload to be used when config_files is specified, but folder-based was selected")
	}

	// Execute upload - should use path-based
	err := manager.UploadConfigs()
	if err != nil {
		t.Errorf("Expected no error but got: %v", err)
	}
}
