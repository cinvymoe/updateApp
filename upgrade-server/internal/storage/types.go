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
