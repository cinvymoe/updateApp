package partition

import "time"

// Metadata 分区元数据
type Metadata struct {
	CurrentPartition string            `json:"current_partition"`
	TargetPartition  string            `json:"target_partition"`
	PartitionA       *PartitionInfo    `json:"partition_a"`
	PartitionB       *PartitionInfo    `json:"partition_b"`
	RollbackCount    int               `json:"rollback_count"`
	MaxRollback      int               `json:"max_rollback"`
}

// PartitionInfo 分区信息
type PartitionInfo struct {
	Version    string            `json:"version"`
	Status     string            `json:"status"`
	LastUpdate time.Time         `json:"last_update"`
	Checksum   map[string]string `json:"checksum"`
}

// 分区状态常量
const (
	StatusInactive = "inactive" // 非活动
	StatusUpdating = "updating" // 更新中
	StatusReady    = "ready"    // 准备就绪
	StatusActive   = "active"   // 活动运行
	StatusInvalid  = "invalid"  // 无效
)

// 分区名称常量
const (
	PartitionA = "A"
	PartitionB = "B"
)
