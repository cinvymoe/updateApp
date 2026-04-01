package device

import (
	"database/sql"
	"fmt"
	"sync"
	"time"
	"upgrade-server/internal/config"
)

// DB 数据库接口（简化版）
type DB interface {
	SaveDevice(dev *DeviceInfo) error
	GetDevice(deviceID string) (*DeviceInfo, error)
	ListDevices(productID string, status string) ([]*DeviceInfo, error)
	UpdateDeviceHeartbeat(deviceID string, req *HeartbeatRequest) error
}

// ProductChecker 产品检查接口
type ProductChecker interface {
	GetProductForDevice(id string) (product interface{ GetID() string; IsEnabled() bool }, err error)
}

// Manager 设备管理器
type Manager struct {
	devices        map[string]*DeviceInfo
	mu             sync.RWMutex
	config         *config.Config
	db             DB
	productChecker ProductChecker
}

// NewManager 创建设备管理器
func NewManager(cfg *config.Config, db interface{}) *Manager {
	m := &Manager{
		devices: make(map[string]*DeviceInfo),
		config:  cfg,
	}
	
	// 尝试转换为 DB 接口
	if dbIface, ok := db.(DB); ok {
		m.db = dbIface
		
		// 从数据库加载设备信息到内存
		devices, err := dbIface.ListDevices("", "")
		if err == nil {
			for _, dev := range devices {
				m.devices[dev.DeviceID] = dev
			}
		}
	}
	
	// 尝试转换为 ProductChecker 接口
	if pc, ok := db.(ProductChecker); ok {
		m.productChecker = pc
	}
	
	return m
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

	// 验证 ProductID 是否存在（如果有产品检查器）
	if m.productChecker != nil {
		product, err := m.productChecker.GetProductForDevice(req.ProductID)
		if err != nil {
			if err == sql.ErrNoRows {
				return nil, fmt.Errorf("产品 %s 不存在", req.ProductID)
			}
			return nil, fmt.Errorf("查询产品失败: %w", err)
		}
		if !product.IsEnabled() {
			return nil, fmt.Errorf("产品 %s 已被禁用", req.ProductID)
		}
	}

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

	// 保存到内存
	m.devices[req.DeviceID] = device

	// 保存到数据库
	if m.db != nil {
		if err := m.db.SaveDevice(device); err != nil {
			return nil, fmt.Errorf("保存设备信息失败: %w", err)
		}
	}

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
		// 设备不存在，尝试从数据库加载
		if m.db != nil {
			dbDevice, err := m.db.GetDevice(req.DeviceID)
			if err == nil {
				device = dbDevice
				m.devices[req.DeviceID] = device
				exists = true
			}
		}

		// 如果数据库也没有，创建新设备
		if !exists {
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
		}
	}

	// 更新设备信息
	device.CurrentVersion = req.CurrentVersion
	device.CurrentPartition = req.CurrentPartition
	device.Status = req.Status
	device.IPAddress = req.IPAddress
	device.LastHeartbeat = now
	device.Uptime = req.Uptime

	// 更新数据库
	if m.db != nil {
		if err := m.db.UpdateDeviceHeartbeat(req.DeviceID, req); err != nil {
			// 如果更新失败，尝试保存完整设备信息
			m.db.SaveDevice(device)
		}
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
				// 更新数据库中的状态
				if m.db != nil {
					// 这里可以添加一个 UpdateDeviceStatus 方法
				}
			}
		}
		m.mu.Unlock()
	}
}
