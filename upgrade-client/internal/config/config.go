package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// ClientConfig 升级客户端配置
type ClientConfig struct {
	Client    ClientSection    `toml:"client"`
	Heartbeat HeartbeatSection `toml:"heartbeat"`
	Metrics   MetricsSection   `toml:"metrics"`
	Storage   StorageSection   `toml:"storage"`
	Upload    UploadSection    `toml:"upload"`
	Backup    BackupSection    `toml:"backup"`
	Logging   LoggingSection   `toml:"logging"`
}

type ClientSection struct {
	ServerURL  string `toml:"server_url"`
	ProductID  string `toml:"product_id"`
	DeviceID   string `toml:"device_id"`
	DeviceName string `toml:"device_name"`
	// CheckInterval 已废弃，升级现在通过心跳命令触发
	CheckInterval int `toml:"check_interval,omitempty"` // 秒（已废弃）
}

type HeartbeatSection struct {
	Enabled       bool `toml:"enabled"`
	Interval      int  `toml:"interval"`       // 秒
	Timeout       int  `toml:"timeout"`        // 秒
	RetryCount    int  `toml:"retry_count"`    // 重试次数
	RetryInterval int  `toml:"retry_interval"` // 重试间隔（秒）
}

type MetricsSection struct {
	CollectCPU    bool `toml:"collect_cpu"`
	CollectMemory bool `toml:"collect_memory"`
	CollectDisk   bool `toml:"collect_disk"`
}

type StorageSection struct {
	DataDir             string `toml:"data_dir"`
	DbDir               string `toml:"db_dir"`
	MaxRollback         int    `toml:"max_rollback"`
	UpgradeHistoryLimit int    `toml:"upgrade_history_limit"`
}

type UploadSection struct {
	DatabaseFiles []string `toml:"database_files"`
	ConfigFiles   []string `toml:"config_files"`
}

type BackupSection struct {
	MaxConfigBackups int    `toml:"max_config_backups"`
	BackupDir        string `toml:"backup_dir"`
}

type LoggingSection struct {
	Level   string `toml:"level"`
	Output  string `toml:"output"`
	LogFile string `toml:"log_file"`
	LogDir  string `toml:"log_dir"`
}

// ValidateUploadConfig validates the upload configuration
func ValidateUploadConfig(cfg *ClientConfig) error {
	// Validate database files
	for i, path := range cfg.Upload.DatabaseFiles {
		if err := validateFilePath(path, ".db", fmt.Sprintf("upload.database_files[%d]", i)); err != nil {
			return err
		}
	}
	
	// Validate config files
	for i, path := range cfg.Upload.ConfigFiles {
		if err := validateFilePath(path, ".toml", fmt.Sprintf("upload.config_files[%d]", i)); err != nil {
			return err
		}
	}
	
	return nil
}

// validateFilePath validates a single file path
func validateFilePath(path, expectedExt, fieldName string) error {
	// Check for non-empty string
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("invalid configuration: %s must be a non-empty string", fieldName)
	}
	
	// Check file extension
	if !strings.HasSuffix(path, expectedExt) {
		return fmt.Errorf("invalid configuration: %s must have %s extension, got: %s", fieldName, expectedExt, path)
	}
	
	return nil
}

// LoadClientConfig 加载客户端配置
func LoadClientConfig(path string) (*ClientConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg ClientConfig
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// validate required fields
	if cfg.Client.ServerURL == "" {
		return nil, fmt.Errorf("missing required field: server_url")
	}
	if cfg.Client.ProductID == "" {
		return nil, fmt.Errorf("missing required field: product_id")
	}
	if cfg.Client.DeviceID == "" {
		return nil, fmt.Errorf("missing required field: device_id")
	}

	// set defaults
	if cfg.Heartbeat.Interval == 0 {
		cfg.Heartbeat.Interval = 60
	}
	if cfg.Heartbeat.Timeout == 0 {
		cfg.Heartbeat.Timeout = 10
	}
	if cfg.Heartbeat.RetryCount == 0 {
		cfg.Heartbeat.RetryCount = 3
	}
	if cfg.Heartbeat.RetryInterval == 0 {
		cfg.Heartbeat.RetryInterval = 5
	}
	if cfg.Storage.MaxRollback == 0 {
		cfg.Storage.MaxRollback = 3
	}
	if cfg.Storage.UpgradeHistoryLimit == 0 {
		cfg.Storage.UpgradeHistoryLimit = 10
	}
	
	// set backup defaults
	if cfg.Backup.MaxConfigBackups == 0 {
		cfg.Backup.MaxConfigBackups = 5
	}
	if cfg.Backup.BackupDir == "" {
		cfg.Backup.BackupDir = "./backups"
	}
	
	// 设置日志和数据库目录默认值
	if cfg.Logging.LogDir == "" && cfg.Logging.LogFile != "" {
		// 如果未指定 log_dir，从 log_file 推断
		cfg.Logging.LogDir = filepath.Dir(cfg.Logging.LogFile)
	}
	if cfg.Storage.DbDir == "" && cfg.Storage.DataDir != "" {
		// 如果未指定 db_dir，使用 data_dir
		cfg.Storage.DbDir = cfg.Storage.DataDir
	}

	// Validate upload configuration
	if err := ValidateUploadConfig(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
