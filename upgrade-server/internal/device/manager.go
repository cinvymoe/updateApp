package device

import (
	"sync"
	"time"
	"upgrade-server/internal/config"
)

// Manager 设备管理器
type Manager struct {
	devices map[string]*DeviceInfo
	mu      sync.RWMutex
	config  *config.Config
}

// NewManager 创建设备管理器
func NewManager(cfg *config.Config) *Manager {
	return &Manager{
		devices: make(map[string]*DeviceInfo),
		config:  cfg,
	}
}

// getIPAddress 安全地从 NetworkInfo 中提取 IP 地址
func getIPAddress(networkInfo map[string]interface{}) string {
	if networkInfo == nil {
		return ""
	}
	ip, ok := networkInfo["ip_address"]
	if !ok {
		return ""
	}
	ipStr, ok := ip.(string)
	if !ok {
		return ""
	}
	return ipStr
}

// Register 注册设备
func (m *Manager) Register(req *RegisterRequest) (*RegisterResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()

	// 查找设备所属分组
	group := m.config.GetDeviceGroup(req.DeviceID)
	groupID := ""
	targetVersion := req.CurrentVersion

	if group != nil {
		groupID = group.GroupID
		targetVersion = group.TargetVersion
	}

	// 创建或更新设备信息
	device := &DeviceInfo{
		DeviceID:         req.DeviceID,
		ProductID:        req.ProductID,
		GroupID:          groupID,
		DeviceName:       req.DeviceName,
		CurrentVersion:   req.CurrentVersion,
		CurrentPartition: req.CurrentPartition,
		Status:           "online",
		IPAddress:        getIPAddress(req.NetworkInfo),
		LastHeartbeat:    now,
		BootTime:         req.BootTime,
		Uptime:           0,
		RegisteredAt:     now,
		HardwareInfo:     req.HardwareInfo,
		OSInfo:           req.OSInfo,
		NetworkInfo:      req.NetworkInfo,
		UpgradeHistory:   req.UpgradeHistory,
	}

	m.devices[req.DeviceID] = device

	return &RegisterResponse{
		Success:           true,
		DeviceID:          req.DeviceID,
		GroupID:           groupID,
		TargetVersion:     targetVersion,
		RegisteredAt:      now,
		HeartbeatInterval: m.config.DeviceManagement.DefaultHeartbeatInterval,
	}, nil
}

// UpdateHeartbeat 更新心跳
func (m *Manager) UpdateHeartbeat(req *HeartbeatRequest) (*HeartbeatResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()

	device, exists := m.devices[req.DeviceID]
	if !exists {
		// 设备不存在，创建新设备
		group := m.config.GetDeviceGroup(req.DeviceID)
		groupID := ""

		if group != nil {
			groupID = group.GroupID
		}

		device = &DeviceInfo{
			DeviceID:         req.DeviceID,
			ProductID:        req.ProductID,
			GroupID:          groupID,
			CurrentVersion:   req.CurrentVersion,
			CurrentPartition: req.CurrentPartition,
			Status:           req.Status,
			IPAddress:        req.IPAddress,
			LastHeartbeat:    now,
			RegisteredAt:     now,
		}
		m.devices[req.DeviceID] = device
	} else {
		// 更新设备信息
		device.CurrentVersion = req.CurrentVersion
		device.CurrentPartition = req.CurrentPartition
		device.Status = req.Status
		device.IPAddress = req.IPAddress
		device.LastHeartbeat = now
		device.Uptime = req.Uptime
	}

	// 检查是否需要升级
	group := m.config.GetDeviceGroup(req.DeviceID)
	upgradeRequired := false
	groupID := ""
	targetVersion := req.CurrentVersion

	if group != nil {
		groupID = group.GroupID
		targetVersion = group.TargetVersion
		upgradeRequired = group.AutoUpgrade && req.CurrentVersion != targetVersion
	}

	return &HeartbeatResponse{
		Success:           true,
		ServerTime:        now,
		GroupID:           groupID,
		TargetVersion:     targetVersion,
		UpgradeRequired:   upgradeRequired,
		NextCheckInterval: m.config.DeviceManagement.DefaultHeartbeatInterval,
		Commands:          []map[string]interface{}{},
	}, nil
}

// GetDevice 获取设备信息
func (m *Manager) GetDevice(deviceID string) (*DeviceInfo, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	device, exists := m.devices[deviceID]
	return device, exists
}

// ListDevices 列出所有设备
func (m *Manager) ListDevices() []*DeviceInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	devices := make([]*DeviceInfo, 0, len(m.devices))
	for _, device := range m.devices {
		devices = append(devices, device)
	}
	return devices
}

// CheckHeartbeatTimeout 检查心跳超时
func (m *Manager) CheckHeartbeatTimeout() {
	ticker := time.NewTicker(m.config.GetHeartbeatCheckInterval())
	defer ticker.Stop()

	for range ticker.C {
		m.mu.Lock()
		now := time.Now()
		timeout := m.config.GetHeartbeatTimeout()

		for _, device := range m.devices {
			if now.Sub(device.LastHeartbeat) > timeout {
				device.Status = "offline"
			}
		}
		m.mu.Unlock()
	}
}
