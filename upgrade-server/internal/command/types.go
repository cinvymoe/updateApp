package command

import "time"

// 命令状态常量
const (
	StatusPending   = "pending"
	StatusSent      = "sent"
	StatusSuccess   = "success"
	StatusFailed    = "failed"
	StatusExpired   = "expired"
	StatusCancelled = "cancelled"
)

// 命令类型常量
const (
	TypeUpgrade         = "upgrade"
	TypeRestart         = "restart"
	TypeAppConfigDownload    = "app_config_download"
	TypeUploadDatabases = "upload_databases"
	TypeUploadConfigs   = "upload_configs"
	TypeUploadLogs      = "upload_logs"
)

// 命令优先级
const (
	PriorityUpgrade         = 10
	PriorityRestart         = 8
	PriorityAppConfigDownload    = 5
	PriorityUploadDatabases = 4
	PriorityUploadConfigs   = 4
	PriorityUploadLogs      = 3
)

// Command 命令
type Command struct {
	ID         string                 `json:"id"`
	DeviceID   string                 `json:"device_id"`
	Type       string                 `json:"type"`
	Params     map[string]interface{} `json:"params,omitempty"`
	Priority   int                    `json:"priority"`
	Status     string                 `json:"status"`
	CreatedAt  time.Time              `json:"created_at"`
	SentAt     *time.Time             `json:"sent_at,omitempty"`
	ExecutedAt *time.Time             `json:"executed_at,omitempty"`
	ExpiresAt  time.Time              `json:"expires_at"`
	Result     string                 `json:"result,omitempty"`
}

// AckRequest 命令确认请求
type AckRequest struct {
	DeviceID   string                 `json:"device_id" binding:"required"`
	CommandID  string                 `json:"command_id" binding:"required"`
	Status     string                 `json:"status" binding:"required"`
	Message    string                 `json:"message"`
	ExecutedAt time.Time              `json:"executed_at"`
	Details    map[string]interface{} `json:"details,omitempty"`
}
