package partition

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Manager 分区管理器
type Manager struct {
	dataDir     string
	maxRollback int
	metadata    *Metadata
	mu          sync.RWMutex
}

// NewManager 创建分区管理器
func NewManager(dataDir string, maxRollback int) (*Manager, error) {
	m := &Manager{
		dataDir:     dataDir,
		maxRollback: maxRollback,
	}

	// 加载或初始化元数据
	if err := m.loadMetadata(); err != nil {
		return nil, fmt.Errorf("加载元数据失败: %w", err)
	}

	return m, nil
}

// GetMetadata 获取元数据
func (m *Manager) GetMetadata() *Metadata {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.metadata
}

// GetCurrentPartition 获取当前活动分区
func (m *Manager) GetCurrentPartition() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.metadata.CurrentPartition
}

// GetInactivePartition 获取非活动分区
func (m *Manager) GetInactivePartition() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.metadata.CurrentPartition == PartitionA {
		return PartitionB
	}
	return PartitionA
}

// GetPartitionPath 获取分区路径
func (m *Manager) GetPartitionPath(partition string) string {
	// 使用小写的分区名称
	partitionLower := partition
	if partition == PartitionA {
		partitionLower = "a"
	} else if partition == PartitionB {
		partitionLower = "b"
	}
	return filepath.Join(m.dataDir, fmt.Sprintf("partition_%s", partitionLower))
}

// SwitchPartition 切换分区
func (m *Manager) SwitchPartition(partition string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if partition != PartitionA && partition != PartitionB {
		return fmt.Errorf("无效的分区: %s", partition)
	}

	// 检查回滚次数
	if m.metadata.RollbackCount >= m.metadata.MaxRollback {
		return fmt.Errorf("已达到最大回滚次数: %d", m.metadata.MaxRollback)
	}

	// 更新元数据
	m.metadata.TargetPartition = partition
	m.metadata.CurrentPartition = partition

	// 更新分区状态
	if partition == PartitionA {
		m.metadata.PartitionA.Status = StatusActive
		m.metadata.PartitionB.Status = StatusInactive
	} else {
		m.metadata.PartitionB.Status = StatusActive
		m.metadata.PartitionA.Status = StatusInactive
	}

	// 保存元数据
	return m.saveMetadata()
}

// ConfirmBoot 确认启动成功
func (m *Manager) ConfirmBoot(partition string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 重置回滚计数
	m.metadata.RollbackCount = 0

	return m.saveMetadata()
}

// UpdatePartitionInfo 更新分区信息
func (m *Manager) UpdatePartitionInfo(partition, version string, checksums map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var info *PartitionInfo
	if partition == PartitionA {
		info = m.metadata.PartitionA
	} else {
		info = m.metadata.PartitionB
	}

	info.Version = version
	info.Status = StatusReady
	info.LastUpdate = time.Now()
	info.Checksum = checksums

	return m.saveMetadata()
}

// CalculateChecksum 计算文件校验和
func (m *Manager) CalculateChecksum(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

// loadMetadata 加载元数据
func (m *Manager) loadMetadata() error {
	metadataPath := filepath.Join(m.dataDir, "partition.json")

	// 如果文件不存在，创建默认元数据
	if _, err := os.Stat(metadataPath); os.IsNotExist(err) {
		m.metadata = &Metadata{
			CurrentPartition: PartitionA,
			TargetPartition:  PartitionA,
			PartitionA: &PartitionInfo{
				Version:    "0.0.0",
				Status:     StatusActive,
				LastUpdate: time.Now(),
				Checksum:   make(map[string]string),
			},
			PartitionB: &PartitionInfo{
				Version:    "0.0.0",
				Status:     StatusInactive,
				LastUpdate: time.Now(),
				Checksum:   make(map[string]string),
			},
			RollbackCount: 0,
			MaxRollback:   m.maxRollback,
		}
		return m.saveMetadata()
	}

	// 读取元数据文件
	data, err := os.ReadFile(metadataPath)
	if err != nil {
		return err
	}

	var metadata Metadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return err
	}

	m.metadata = &metadata
	return nil
}

// saveMetadata 保存元数据
func (m *Manager) saveMetadata() error {
	metadataPath := filepath.Join(m.dataDir, "partition.json")

	// 序列化元数据
	data, err := json.MarshalIndent(m.metadata, "", "  ")
	if err != nil {
		return err
	}

	// 写入临时文件
	tmpPath := metadataPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}

	// 原子重命名
	return os.Rename(tmpPath, metadataPath)
}
