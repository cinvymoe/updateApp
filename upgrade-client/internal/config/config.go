package config

import (
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// ClientConfig 升级客户端配置
type ClientConfig struct {
	Client    ClientSection    `toml:"client"`
	Heartbeat HeartbeatSection `toml:"heartbeat"`
	Metrics   MetricsSection   `toml:"metrics"`
	Storage   StorageSection   `toml:"storage"`
	Logging   LoggingSection   `toml:"logging"`
}

type ClientSection struct {
	ServerURL     string `toml:"server_url"`
	ProductID     string `toml:"product_id"`
	DeviceID      string `toml:"device_id"`
	DeviceName    string `toml:"device_name"`
	CheckInterval int    `toml:"check_interval"` // 秒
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
	MaxRollback         int    `toml:"max_rollback"`
	UpgradeHistoryLimit int    `toml:"upgrade_history_limit"`
}

type LoggingSection struct {
	Level   string `toml:"level"`
	Output  string `toml:"output"`
	LogFile string `toml:"log_file"`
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
	if cfg.Client.CheckInterval == 0 {
		cfg.Client.CheckInterval = 300
	}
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

	return &cfg, nil
}
