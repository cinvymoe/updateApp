package storage

import (
	"io"
	"time"
)

// FileInfo 文件信息
type FileInfo struct {
	Name       string    `json:"name"`
	Size       int64     `json:"size"`
	ModifiedAt time.Time `json:"modified_at"`
}

// FileData represents a file to be uploaded with its content
type FileData struct {
	Name   string
	Reader io.Reader
}

// PackageMetadata 压缩包元数据
type PackageMetadata struct {
	ProductID   string    `json:"product_id"`
	Version     string    `json:"version"`
	PackagePath string    `json:"package_path"`
	Checksum    string    `json:"checksum"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"created_at"`
	Files       []string  `json:"files"`
}
