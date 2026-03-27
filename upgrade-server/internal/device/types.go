package device

import "time"

// DeviceInfo 设备信息
type DeviceInfo struct {
	DeviceID         string                 `json:"device_id"`
	ProductID        string                 `json:"product_id"`
	GroupID          string                 `json:"group_id"`
	DeviceName       string                 `json:"device_name"`
	CurrentVersion   string                 `json:"current_version"`
	CurrentPartition string                 `json:"current_partition"`
	Status           string                 `json:"status"`
	IPAddress        string                 `json:"ip_address"`
	LastHeartbeat    time.Time              `json:"last_heartbeat"`
	BootTime         time.Time              `json:"boot_time"`
	Uptime           int64                  `json:"uptime"`
	RegisteredAt     time.Time              `json:"registered_at"`
	HardwareInfo     map[string]interface{} `json:"hardware_info,omitempty"`
	OSInfo           map[string]interface{} `json:"os_info,omitempty"`
	NetworkInfo      map[string]interface{} `json:"network_info,omitempty"`
	UpgradeHistory   []UpgradeRecord        `json:"upgrade_history,omitempty"`
}

// UpgradeRecord 升级记录
type UpgradeRecord struct {
	FromVersion string    `json:"from_version"`
	ToVersion   string    `json:"to_version"`
	UpgradedAt  time.Time `json:"upgraded_at"`
	Status      string    `json:"status"`
	Partition   string    `json:"partition"`
}

// HeartbeatRequest 心跳请求
type HeartbeatRequest struct {
	DeviceID         string    `json:"device_id" binding:"required"`
	ProductID        string    `json:"product_id" binding:"required"`
	CurrentVersion   string    `json:"current_version" binding:"required"`
	CurrentPartition string    `json:"current_partition" binding:"required"`
	Status           string    `json:"status" binding:"required"`
	Uptime           int64     `json:"uptime"`
	IPAddress        string    `json:"ip_address"`
	Timestamp        time.Time `json:"timestamp"`
}

// HeartbeatResponse 心跳响应
type HeartbeatResponse struct {
	Success           bool                     `json:"success"`
	ServerTime        time.Time                `json:"server_time"`
	GroupID           string                   `json:"group_id,omitempty"`
	TargetVersion     string                   `json:"target_version,omitempty"`
	UpgradeRequired   bool                     `json:"upgrade_required"`
	NextCheckInterval int                      `json:"next_check_interval"`
	Commands          []map[string]interface{} `json:"commands,omitempty"`
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	DeviceID         string                 `json:"device_id" binding:"required"`
	ProductID        string                 `json:"product_id" binding:"required"`
	DeviceName       string                 `json:"device_name"`
	CurrentVersion   string                 `json:"current_version" binding:"required"`
	CurrentPartition string                 `json:"current_partition" binding:"required"`
	HardwareInfo     map[string]interface{} `json:"hardware_info"`
	OSInfo           map[string]interface{} `json:"os_info"`
	NetworkInfo      map[string]interface{} `json:"network_info"`
	UpgradeHistory   []UpgradeRecord        `json:"upgrade_history"`
	BootTime         time.Time              `json:"boot_time"`
	Timestamp        time.Time              `json:"timestamp"`
}

// RegisterResponse 注册响应
type RegisterResponse struct {
	Success           bool                   `json:"success"`
	DeviceID          string                 `json:"device_id"`
	GroupID           string                 `json:"group_id"`
	TargetVersion     string                 `json:"target_version"`
	RegisteredAt      time.Time              `json:"registered_at"`
	HeartbeatInterval int                    `json:"heartbeat_interval"`
	Config            map[string]interface{} `json:"config,omitempty"`
}
