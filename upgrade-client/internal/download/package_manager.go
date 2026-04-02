package download

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"upgrade-client/internal/config"
)

// PackageDownloadManager manages package download and extraction
type PackageDownloadManager struct {
	config     *config.ClientConfig
	httpClient *http.Client
}

// NewPackageDownloadManager creates a new PackageDownloadManager instance
func NewPackageDownloadManager(cfg *config.ClientConfig, httpClient *http.Client) *PackageDownloadManager {
	return &PackageDownloadManager{
		config:     cfg,
		httpClient: httpClient,
	}
}

// DownloadPackage downloads an upgrade package from the server
// Returns the local file path, server checksum, and error
func (m *PackageDownloadManager) DownloadPackage(productID, version, destPath string) (string, string, error) {
	url := fmt.Sprintf("%s/api/download/package?product_id=%s&version=%s",
		m.config.Client.ServerURL, productID, version)

	fmt.Printf("Downloading package from: %s\n", url)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", "", fmt.Errorf("failed to create request: %w", err)
	}

	var lastErr error
	maxRetries := 3
	retryDelay := 1 * time.Second

	for attempt := 1; attempt <= maxRetries; attempt++ {
		if attempt > 1 {
			fmt.Printf("Retry attempt %d/%d after %v\n", attempt, maxRetries, retryDelay)
			time.Sleep(retryDelay)
			retryDelay *= 2
		}

		resp, err := m.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("network error: %w", err)
			continue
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

		checksum := resp.Header.Get("X-Checksum-SHA256")

		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return "", "", fmt.Errorf("failed to create directory: %w", err)
		}

		outFile, err := os.Create(destPath)
		if err != nil {
			return "", "", fmt.Errorf("failed to create file: %w", err)
		}

		hash := sha256.New()
		multiWriter := io.MultiWriter(outFile, hash)

		written, err := io.Copy(multiWriter, resp.Body)
		outFile.Close()

		if err != nil {
			os.Remove(destPath)
			lastErr = fmt.Errorf("failed to write file: %w", err)
			continue
		}

		localChecksum := hex.EncodeToString(hash.Sum(nil))

		fmt.Printf("Downloaded package: %d bytes, checksum: %s\n", written, localChecksum)

		return destPath, checksum, nil
	}

	return "", "", fmt.Errorf("download failed after %d retries: %w", maxRetries, lastErr)
}

// VerifyPackageChecksum verifies the SHA256 checksum of a downloaded package
func (m *PackageDownloadManager) VerifyPackageChecksum(filePath, expectedChecksum string) (bool, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return false, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return false, fmt.Errorf("failed to calculate checksum: %w", err)
	}

	actualChecksum := hex.EncodeToString(hash.Sum(nil))

	if actualChecksum != expectedChecksum {
		fmt.Printf("Checksum mismatch: expected=%s, actual=%s\n", expectedChecksum, actualChecksum)
		return false, nil
	}

	fmt.Printf("Checksum verified: %s\n", actualChecksum)
	return true, nil
}

// CleanDirectory removes all contents from a directory without removing the directory itself
func (m *PackageDownloadManager) CleanDirectory(dirPath string) error {
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		return nil
	}

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return fmt.Errorf("failed to read directory: %w", err)
	}

	for _, entry := range entries {
		fullPath := filepath.Join(dirPath, entry.Name())
		if err := os.RemoveAll(fullPath); err != nil {
			return fmt.Errorf("failed to remove %s: %w", fullPath, err)
		}
	}

	fmt.Printf("Cleaned directory: %s\n", dirPath)
	return nil
}

// ExtractPackage extracts a tar.gz package to the destination directory
// Returns the list of extracted files and directories
func (m *PackageDownloadManager) ExtractPackage(packagePath, destDir string) ([]string, error) {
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

	if err := m.CleanDirectory(destDir); err != nil {
		return nil, fmt.Errorf("failed to clean destination directory: %w", err)
	}

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create destination directory: %w", err)
	}

	var extractedFiles []string
	var totalSize int64

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read tar entry: %w", err)
		}

		targetPath := filepath.Join(destDir, header.Name)

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(targetPath, os.FileMode(header.Mode)); err != nil {
				return nil, fmt.Errorf("failed to create directory %s: %w", targetPath, err)
			}
			extractedFiles = append(extractedFiles, header.Name)

		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return nil, fmt.Errorf("failed to create parent directory: %w", err)
			}

			outFile, err := os.Create(targetPath)
			if err != nil {
				return nil, fmt.Errorf("failed to create file %s: %w", targetPath, err)
			}

			written, err := io.Copy(outFile, tarReader)
			outFile.Close()

			if err != nil {
				os.Remove(targetPath)
				return nil, fmt.Errorf("failed to write file %s: %w", targetPath, err)
			}

			if err := os.Chmod(targetPath, os.FileMode(header.Mode)); err != nil {
				return nil, fmt.Errorf("failed to set file mode: %w", err)
			}

			extractedFiles = append(extractedFiles, header.Name)
			totalSize += written

		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return nil, fmt.Errorf("failed to create parent directory: %w", err)
			}
			if err := os.Symlink(header.Linkname, targetPath); err != nil {
				return nil, fmt.Errorf("failed to create symlink %s: %w", targetPath, err)
			}
			extractedFiles = append(extractedFiles, header.Name)
		}
	}

	fmt.Printf("Extracted %d files, total size: %d bytes\n", len(extractedFiles), totalSize)

	if err := os.Remove(packagePath); err != nil {
		fmt.Printf("Warning: failed to remove temporary package file: %v\n", err)
	} else {
		fmt.Printf("Removed temporary package file: %s\n", packagePath)
	}

	return extractedFiles, nil
}
