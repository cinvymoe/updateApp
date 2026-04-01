package upload

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"upgrade-client/internal/config"
)

// TestUploadFiles_Success tests successful multi-file upload
func TestUploadFiles_Success(t *testing.T) {
	// Create temporary test files
	tempDir := t.TempDir()
	file1 := filepath.Join(tempDir, "test1.db")
	file2 := filepath.Join(tempDir, "test2.db")
	
	if err := os.WriteFile(file1, []byte("content1"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	if err := os.WriteFile(file2, []byte("content2"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create mock server
	uploadedFiles := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request method and path
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}
		if !strings.Contains(r.URL.Path, "/api/device/uploads/database") {
			t.Errorf("Expected /api/device/uploads/database path, got %s", r.URL.Path)
		}

		// Parse multipart form
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			t.Errorf("Failed to parse multipart form: %v", err)
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		// Check uploaded files
		files := r.MultipartForm.File["files"]
		for _, fileHeader := range files {
			uploadedFiles = append(uploadedFiles, fileHeader.Filename)
		}

		// Return success response
		resp := map[string]interface{}{
			"success": true,
			"uploaded_files": []map[string]interface{}{
				{"filename": "test1.db", "size": 8, "path": "uploads/database/test1.db"},
				{"filename": "test2.db", "size": 8, "path": "uploads/database/test2.db"},
			},
			"total_size": 16,
			"timestamp":  "2026-03-31-154556",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	// Create manager with mock server URL
	cfg := &config.ClientConfig{
		Client: config.ClientSection{
			ServerURL: server.URL,
			DeviceID:  "test-device",
		},
	}
	manager := NewFileUploadManager(cfg, &http.Client{Timeout: 5 * time.Second})

	// Test upload
	err := manager.uploadFiles("database", []string{file1, file2})
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	// Verify files were uploaded
	if len(uploadedFiles) != 2 {
		t.Errorf("Expected 2 files uploaded, got %d", len(uploadedFiles))
	}
	if uploadedFiles[0] != "test1.db" || uploadedFiles[1] != "test2.db" {
		t.Errorf("Unexpected uploaded files: %v", uploadedFiles)
	}
}

// TestUploadFiles_UnreadableFile tests handling of unreadable files
func TestUploadFiles_UnreadableFile(t *testing.T) {
	// Create temporary test files
	tempDir := t.TempDir()
	file1 := filepath.Join(tempDir, "test1.db")
	file2 := filepath.Join(tempDir, "nonexistent.db")
	file3 := filepath.Join(tempDir, "test3.db")
	
	if err := os.WriteFile(file1, []byte("content1"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	if err := os.WriteFile(file3, []byte("content3"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create mock server
	uploadedFiles := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Parse multipart form
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		// Check uploaded files
		files := r.MultipartForm.File["files"]
		for _, fileHeader := range files {
			uploadedFiles = append(uploadedFiles, fileHeader.Filename)
		}

		// Return success response
		resp := map[string]interface{}{
			"success": true,
			"uploaded_files": []map[string]interface{}{
				{"filename": "test1.db", "size": 8, "path": "uploads/database/test1.db"},
				{"filename": "test3.db", "size": 8, "path": "uploads/database/test3.db"},
			},
			"total_size": 16,
			"timestamp":  "2026-03-31-154556",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	// Create manager with mock server URL
	cfg := &config.ClientConfig{
		Client: config.ClientSection{
			ServerURL: server.URL,
			DeviceID:  "test-device",
		},
	}
	manager := NewFileUploadManager(cfg, &http.Client{Timeout: 5 * time.Second})

	// Test upload - should skip nonexistent file and continue
	err := manager.uploadFiles("database", []string{file1, file2, file3})
	if err != nil {
		t.Errorf("Expected no error (partial success), got: %v", err)
	}

	// Verify only readable files were uploaded
	if len(uploadedFiles) != 2 {
		t.Errorf("Expected 2 files uploaded, got %d", len(uploadedFiles))
	}
	if uploadedFiles[0] != "test1.db" || uploadedFiles[1] != "test3.db" {
		t.Errorf("Unexpected uploaded files: %v", uploadedFiles)
	}
}

// TestUploadFiles_NetworkRetry tests retry logic for network failures
func TestUploadFiles_NetworkRetry(t *testing.T) {
	// Create temporary test file
	tempDir := t.TempDir()
	file1 := filepath.Join(tempDir, "test1.db")
	
	if err := os.WriteFile(file1, []byte("content1"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create mock server that fails first 2 times, then succeeds
	attemptCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attemptCount++
		
		// Fail first 2 attempts
		if attemptCount <= 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte("Service temporarily unavailable"))
			return
		}

		// Succeed on 3rd attempt
		resp := map[string]interface{}{
			"success": true,
			"uploaded_files": []map[string]interface{}{
				{"filename": "test1.db", "size": 8, "path": "uploads/database/test1.db"},
			},
			"total_size": 8,
			"timestamp":  "2026-03-31-154556",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	// Create manager with mock server URL
	cfg := &config.ClientConfig{
		Client: config.ClientSection{
			ServerURL: server.URL,
			DeviceID:  "test-device",
		},
	}
	manager := NewFileUploadManager(cfg, &http.Client{Timeout: 5 * time.Second})

	// Test upload - should succeed after retries
	err := manager.uploadFiles("database", []string{file1})
	if err != nil {
		t.Errorf("Expected no error after retries, got: %v", err)
	}

	// Verify retries occurred
	if attemptCount != 3 {
		t.Errorf("Expected 3 attempts (2 failures + 1 success), got %d", attemptCount)
	}
}

// TestUploadFiles_AllFilesUnreadable tests error when all files are unreadable
func TestUploadFiles_AllFilesUnreadable(t *testing.T) {
	// Create temporary directory
	tempDir := t.TempDir()
	file1 := filepath.Join(tempDir, "nonexistent1.db")
	file2 := filepath.Join(tempDir, "nonexistent2.db")

	// Create mock server (should not be called)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Server should not be called when all files are unreadable")
	}))
	defer server.Close()

	// Create manager with mock server URL
	cfg := &config.ClientConfig{
		Client: config.ClientSection{
			ServerURL: server.URL,
			DeviceID:  "test-device",
		},
	}
	manager := NewFileUploadManager(cfg, &http.Client{Timeout: 5 * time.Second})

	// Test upload - should fail with no readable files
	err := manager.uploadFiles("database", []string{file1, file2})
	if err == nil {
		t.Error("Expected error when all files are unreadable, got nil")
	}
	if !strings.Contains(err.Error(), "no readable files") {
		t.Errorf("Expected 'no readable files' error, got: %v", err)
	}
}

// TestUploadFiles_ServerError tests handling of server errors
func TestUploadFiles_ServerError(t *testing.T) {
	// Create temporary test file
	tempDir := t.TempDir()
	file1 := filepath.Join(tempDir, "test1.db")
	
	if err := os.WriteFile(file1, []byte("content1"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create mock server that always returns error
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
	manager := NewFileUploadManager(cfg, &http.Client{Timeout: 5 * time.Second})

	// Test upload - should fail after retries
	err := manager.uploadFiles("database", []string{file1})
	if err == nil {
		t.Error("Expected error after server errors, got nil")
	}
	if !strings.Contains(err.Error(), "upload failed after") {
		t.Errorf("Expected 'upload failed after' error, got: %v", err)
	}
}

// TestPerformMultipartUpload_MultipleFiles tests multipart request creation
func TestPerformMultipartUpload_MultipleFiles(t *testing.T) {
	// Create temporary test files
	tempDir := t.TempDir()
	file1 := filepath.Join(tempDir, "test1.db")
	file2 := filepath.Join(tempDir, "test2.db")
	
	if err := os.WriteFile(file1, []byte("content1"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	if err := os.WriteFile(file2, []byte("content2"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create mock server to verify multipart structure
	var receivedContentType string
	var receivedFiles []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedContentType = r.Header.Get("Content-Type")
		
		// Parse multipart form
		reader, err := r.MultipartReader()
		if err != nil {
			t.Errorf("Failed to create multipart reader: %v", err)
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		// Read all parts
		for {
			part, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Errorf("Failed to read part: %v", err)
				break
			}
			
			if part.FormName() == "files" {
				receivedFiles = append(receivedFiles, part.FileName())
			}
			part.Close()
		}

		// Return success response
		resp := map[string]interface{}{
			"success": true,
			"uploaded_files": []map[string]interface{}{
				{"filename": "test1.db", "size": 8, "path": "uploads/database/test1.db"},
				{"filename": "test2.db", "size": 8, "path": "uploads/database/test2.db"},
			},
			"total_size": 16,
			"timestamp":  "2026-03-31-154556",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	// Create manager with mock server URL
	cfg := &config.ClientConfig{
		Client: config.ClientSection{
			ServerURL: server.URL,
			DeviceID:  "test-device",
		},
	}
	manager := NewFileUploadManager(cfg, &http.Client{Timeout: 5 * time.Second})

	// Test multipart upload
	results := []FileUploadResult{}
	err := manager.performMultipartUpload("database", []string{file1, file2}, &results)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	// Verify Content-Type header
	if !strings.HasPrefix(receivedContentType, "multipart/form-data") {
		t.Errorf("Expected multipart/form-data Content-Type, got: %s", receivedContentType)
	}

	// Verify files were received
	if len(receivedFiles) != 2 {
		t.Errorf("Expected 2 files, got %d", len(receivedFiles))
	}
	if receivedFiles[0] != "test1.db" || receivedFiles[1] != "test2.db" {
		t.Errorf("Unexpected files: %v", receivedFiles)
	}

	// Verify results were updated
	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}
	for _, result := range results {
		if !result.Success {
			t.Errorf("Expected result to be marked as success")
		}
	}
}

// TestIsNetworkError tests network error detection
func TestIsNetworkError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "network error",
			err:      &testError{msg: "network error: connection failed"},
			expected: true,
		},
		{
			name:     "connection refused",
			err:      &testError{msg: "connection refused"},
			expected: true,
		},
		{
			name:     "timeout",
			err:      &testError{msg: "request timeout"},
			expected: true,
		},
		{
			name:     "non-network error",
			err:      &testError{msg: "invalid input"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isNetworkError(tt.err)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v for error: %v", tt.expected, result, tt.err)
			}
		})
	}
}

// testError is a simple error type for testing
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
