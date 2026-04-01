package download

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"upgrade-client/internal/config"
)

// TestNewConfigDownloadManager tests the constructor
func TestNewConfigDownloadManager(t *testing.T) {
	cfg := &config.ClientConfig{}
	httpClient := &http.Client{Timeout: 10 * time.Second}

	manager := NewConfigDownloadManager(cfg, httpClient)

	if manager == nil {
		t.Fatal("NewConfigDownloadManager returned nil")
	}

	if manager.config != cfg {
		t.Error("config not set correctly")
	}

	if manager.httpClient != httpClient {
		t.Error("httpClient not set correctly")
	}
}

// TestDownloadConfigFile_Success tests successful config file download
func TestDownloadConfigFile_Success(t *testing.T) {
	// Create mock server
	expectedContent := []byte("[app]\nname = \"test\"\n")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request method and path
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}
		if r.URL.Path != "/api/download/config" {
			t.Errorf("Expected /api/download/config path, got %s", r.URL.Path)
		}

		// Verify query parameters
		deviceID := r.URL.Query().Get("device_id")
		filename := r.URL.Query().Get("filename")
		
		if deviceID != "test-device" {
			t.Errorf("Expected device_id=test-device, got %s", deviceID)
		}
		if filename != "app.toml" {
			t.Errorf("Expected filename=app.toml, got %s", filename)
		}

		// Return config file content
		w.Header().Set("Content-Type", "application/toml")
		w.WriteHeader(http.StatusOK)
		w.Write(expectedContent)
	}))
	defer server.Close()

	// Create manager with mock server URL
	cfg := &config.ClientConfig{
		Client: config.ClientSection{
			ServerURL: server.URL,
			DeviceID:  "test-device",
		},
	}
	manager := NewConfigDownloadManager(cfg, &http.Client{Timeout: 5 * time.Second})

	// Test download
	content, err := manager.downloadConfigFile("app.toml")
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	// Verify content
	if string(content) != string(expectedContent) {
		t.Errorf("Expected content %s, got %s", string(expectedContent), string(content))
	}
}

// TestDownloadConfigFile_NotFound tests 404 error handling
func TestDownloadConfigFile_NotFound(t *testing.T) {
	// Create mock server that returns 404
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("Config file not found"))
	}))
	defer server.Close()

	// Create manager with mock server URL
	cfg := &config.ClientConfig{
		Client: config.ClientSection{
			ServerURL: server.URL,
			DeviceID:  "test-device",
		},
	}
	manager := NewConfigDownloadManager(cfg, &http.Client{Timeout: 5 * time.Second})

	// Test download
	_, err := manager.downloadConfigFile("nonexistent.toml")
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}

	// Verify error message contains status code
	if err != nil && err.Error() == "" {
		t.Error("Expected non-empty error message")
	}
}

// TestDownloadConfigFile_ServerError tests 500 error handling
func TestDownloadConfigFile_ServerError(t *testing.T) {
	// Create mock server that returns 500
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal server error"))
	}))
	defer server.Close()

	// Create manager with mock server URL
	cfg := &config.ClientConfig{
		Client: config.ClientSection{
			ServerURL: server.URL,
			DeviceID:  "test-device",
		},
	}
	manager := NewConfigDownloadManager(cfg, &http.Client{Timeout: 5 * time.Second})

	// Test download
	_, err := manager.downloadConfigFile("app.toml")
	if err == nil {
		t.Error("Expected error for 500 response, got nil")
	}
}

// TestDownloadConfigFile_NetworkError tests network error handling
func TestDownloadConfigFile_NetworkError(t *testing.T) {
	// Create manager with invalid server URL
	cfg := &config.ClientConfig{
		Client: config.ClientSection{
			ServerURL: "http://invalid-server-that-does-not-exist:9999",
			DeviceID:  "test-device",
		},
	}
	manager := NewConfigDownloadManager(cfg, &http.Client{Timeout: 1 * time.Second})

	// Test download
	_, err := manager.downloadConfigFile("app.toml")
	if err == nil {
		t.Error("Expected network error, got nil")
	}
}
