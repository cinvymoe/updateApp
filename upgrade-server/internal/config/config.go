package config

import (
	"os"
	"time"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	Server           ServerConfig           `toml:"server"`
	Storage          StorageConfig          `toml:"storage"`
	Security         SecurityConfig         `toml:"security"`
	DeviceManagement DeviceManagementConfig `toml:"device_management"`
	CommandQueue     CommandQueueConfig     `toml:"command_queue"`
	FileManagement   FileManagementConfig   `toml:"file_management"`
	Logging          LoggingConfig          `toml:"logging"`
	Products         []ProductConfig        `toml:"products"`
	DeviceGroups     []DeviceGroupConfig    `toml:"device_groups"`
}

type ServerConfig struct {
	Port           int `toml:"port"`
	Host           string `toml:"host"`
	ReadTimeout    int `toml:"read_timeout"`
	WriteTimeout   int `toml:"write_timeout"`
}

type StorageConfig struct {
	DataDir      string `toml:"data_dir"`
	ProductsDir  string `toml:"products_dir"`
	DevicesDir   string `toml:"devices_dir"`
	MaxRollback  int    `toml:"max_rollback"`
}

type SecurityConfig struct {
	UploadToken string `toml:"upload_token"`
}

type DeviceManagementConfig struct {
	HeartbeatTimeout         int `toml:"heartbeat_timeout"`
	HeartbeatCheckInterval   int `toml:"heartbeat_check_interval"`
	DefaultHeartbeatInterval int `toml:"default_heartbeat_interval"`
	MaxDevices               int `toml:"max_devices"`
}

type CommandQueueConfig struct {
	DefaultCommandTimeout  int `toml:"default_command_timeout"`
	MaxPendingCommands     int `toml:"max_pending_commands"`
	CommandCleanupInterval int `toml:"command_cleanup_interval"`
}

type FileManagementConfig struct {
	ConfigHistoryRetention int   `toml:"config_history_retention"`
	MaxConfigHistory       int   `toml:"max_config_history"`
	LogFileMaxSize         int64 `toml:"log_file_max_size"`
	LogRetentionDays       int   `toml:"log_retention_days"`
	DbRetentionDays        int   `toml:"db_retention_days"`
	MaxDbFilesPerDevice    int   `toml:"max_db_files_per_device"`
}

type LoggingConfig struct {
	Level  string `toml:"level"`
	Format string `toml:"format"`
	Output string `toml:"output"`
}

type ProductConfig struct {
	ID          string `toml:"id"`
	Name        string `toml:"name"`
	Description string `toml:"description"`
	Version     string `toml:"version"`
	Enabled     bool   `toml:"enabled"`
	AutoUpgrade bool   `toml:"auto_upgrade"`
}

type DeviceGroupConfig struct {
	GroupID       string   `toml:"group_id"`
	Name          string   `toml:"name"`
	Description   string   `toml:"description"`
	ProductID     string   `toml:"product_id"`
	TargetVersion string   `toml:"target_version"`
	AutoUpgrade   bool     `toml:"auto_upgrade"`
	Devices       []string `toml:"devices"`
}

// LoadConfig 从文件加载配置
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// 设置默认值
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.Server.Host == "" {
		cfg.Server.Host = "0.0.0.0"
	}
	if cfg.DeviceManagement.HeartbeatTimeout == 0 {
		cfg.DeviceManagement.HeartbeatTimeout = 180
	}
	if cfg.DeviceManagement.DefaultHeartbeatInterval == 0 {
		cfg.DeviceManagement.DefaultHeartbeatInterval = 60
	}

	return &cfg, nil
}

// GetHeartbeatTimeout 获取心跳超时时间
func (c *Config) GetHeartbeatTimeout() time.Duration {
	return time.Duration(c.DeviceManagement.HeartbeatTimeout) * time.Second
}

// GetHeartbeatCheckInterval 获取心跳检查间隔
func (c *Config) GetHeartbeatCheckInterval() time.Duration {
	return time.Duration(c.DeviceManagement.HeartbeatCheckInterval) * time.Second
}

// GetProductByID 根据 ID 获取产品配置
func (c *Config) GetProductByID(productID string) *ProductConfig {
	for i := range c.Products {
		if c.Products[i].ID == productID {
			return &c.Products[i]
		}
	}
	return nil
}

// GetDeviceGroup 根据设备 ID 获取分组
func (c *Config) GetDeviceGroup(deviceID string) *DeviceGroupConfig {
	for i := range c.DeviceGroups {
		for _, id := range c.DeviceGroups[i].Devices {
			if id == deviceID {
				return &c.DeviceGroups[i]
			}
		}
	}
	return nil
}
