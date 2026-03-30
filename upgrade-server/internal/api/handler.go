package api

import (
	"fmt"
	"path/filepath"
	"sort"
	"time"
	"upgrade-server/internal/command"
	"upgrade-server/internal/config"
	"upgrade-server/internal/device"
	"upgrade-server/internal/storage"

	"github.com/gin-gonic/gin"
)

// Handler API 处理器
type Handler struct {
	config         *config.Config
	deviceManager  *device.Manager
	commandQueue   *command.Queue
	storageManager *storage.Manager
}

// NewHandler 创建 API 处理器
func NewHandler(
	cfg *config.Config,
	deviceMgr *device.Manager,
	cmdQueue *command.Queue,
	storageMgr *storage.Manager,
) *Handler {
	return &Handler{
		config:         cfg,
		deviceManager:  deviceMgr,
		commandQueue:   cmdQueue,
		storageManager: storageMgr,
	}
}

// 版本管理 API

// GetVersion 获取版本信息
func (h *Handler) GetVersion(c *gin.Context) {
	productID := c.Query("product_id")
	version := c.Query("version")

	if productID == "" {
		c.JSON(400, gin.H{"error": "product_id is required"})
		return
	}

	// 检查产品是否存在
	product := h.config.GetProductByID(productID)
	if product == nil || !product.Enabled {
		c.JSON(404, gin.H{"error": "product not found"})
		return
	}

	// 如果未指定版本，使用产品的当前版本
	if version == "" {
		version = product.Version
	}

	// 检查文件是否存在
	binPath := h.storageManager.GetProductFilePath(productID, version, "app.bin")
	dbPath := h.storageManager.GetProductFilePath(productID, version, "app.db")

	if !h.storageManager.FileExists(binPath) {
		c.JSON(404, gin.H{"error": "version not found"})
		return
	}

	// 获取文件信息
	binInfo, _ := h.storageManager.GetFileInfo(binPath)
	dbInfo, _ := h.storageManager.GetFileInfo(dbPath)

	files := gin.H{}
	if binInfo != nil {
		files["app.bin"] = gin.H{
			"size": binInfo.Size,
		}
	}
	if dbInfo != nil {
		files["app.db"] = gin.H{
			"size": dbInfo.Size,
		}
	}

	c.JSON(200, gin.H{
		"product_id": productID,
		"name":       product.Name,
		"version":    version,
		"files":      files,
	})
}

// GetProducts 获取产品列表
func (h *Handler) GetProducts(c *gin.Context) {
	var products []gin.H

	for _, product := range h.config.Products {
		if !product.Enabled {
			continue
		}

		products = append(products, gin.H{
			"id":             product.ID,
			"name":           product.Name,
			"description":    product.Description,
			"latest_version": product.Version,
			"enabled":        product.Enabled,
		})
	}

	c.JSON(200, gin.H{
		"products": products,
	})
}

// DownloadBin 下载应用程序二进制
func (h *Handler) DownloadBin(c *gin.Context) {
	productID := c.Query("product_id")
	version := c.Query("version")

	if productID == "" || version == "" {
		c.JSON(400, gin.H{"error": "product_id and version are required"})
		return
	}

	filePath := h.storageManager.GetProductFilePath(productID, version, "app.bin")
	if !h.storageManager.FileExists(filePath) {
		c.JSON(404, gin.H{"error": "file not found"})
		return
	}

	c.File(filePath)
}

// DownloadDb 下载应用程序数据库
func (h *Handler) DownloadDb(c *gin.Context) {
	productID := c.Query("product_id")
	version := c.Query("version")

	if productID == "" || version == "" {
		c.JSON(400, gin.H{"error": "product_id and version are required"})
		return
	}

	filePath := h.storageManager.GetProductFilePath(productID, version, "app.db")
	if !h.storageManager.FileExists(filePath) {
		c.JSON(404, gin.H{"error": "file not found"})
		return
	}

	c.File(filePath)
}

// DownloadConfig 下载配置文件
func (h *Handler) DownloadConfig(c *gin.Context) {
	deviceID := c.Query("device_id")
	productID := c.Query("product_id")
	version := c.Query("version")
	configType := c.DefaultQuery("type", "app_config")

	var filePath string

	// 优先级：设备配置 > 产品版本配置
	if deviceID != "" {
		// 下载设备专属配置
		filePath = h.storageManager.GetDeviceConfigPath(deviceID, configType)
		if h.storageManager.FileExists(filePath) {
			c.File(filePath)
			return
		}
		// 如果设备配置不存在，尝试回退到产品版本配置
		if productID == "" {
			// 从设备信息获取 product_id
			device, exists := h.deviceManager.GetDevice(deviceID)
			if exists {
				productID = device.ProductID
			}
		}
	}

	// 下载产品版本配置
	if productID != "" && version != "" {
		filePath = h.storageManager.GetProductFilePath(productID, version, "app_config.toml")
		if h.storageManager.FileExists(filePath) {
			c.File(filePath)
			return
		}
	}

	c.JSON(404, gin.H{"error": "config not found"})
}

// 设备管理 API

// RegisterDevice 设备注册
func (h *Handler) RegisterDevice(c *gin.Context) {
	var req device.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.deviceManager.Register(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, resp)
}

// Heartbeat 心跳处理
func (h *Handler) Heartbeat(c *gin.Context) {
	var req device.HeartbeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.deviceManager.UpdateHeartbeat(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	// 获取待发送的命令
	commands := h.commandQueue.GetPendingCommands(req.DeviceID)
	if len(commands) > 0 {
		var commandIDs []string
		var cmdList []map[string]interface{}

		for _, cmd := range commands {
			commandIDs = append(commandIDs, cmd.ID)
			cmdList = append(cmdList, map[string]interface{}{
				"id":         cmd.ID,
				"type":       cmd.Type,
				"params":     cmd.Params,
				"priority":   cmd.Priority,
				"created_at": cmd.CreatedAt,
				"expires_at": cmd.ExpiresAt,
			})
		}

		// 标记为已发送
		h.commandQueue.MarkAsSent(commandIDs)
		resp.Commands = cmdList
	}

	c.JSON(200, resp)
}

// GetDevice 获取设备信息
func (h *Handler) GetDevice(c *gin.Context) {
	deviceID := c.Param("device_id")

	device, exists := h.deviceManager.GetDevice(deviceID)
	if !exists {
		c.JSON(404, gin.H{"error": "device not found"})
		return
	}

	c.JSON(200, device)
}

// ListDevices 列出设备
func (h *Handler) ListDevices(c *gin.Context) {
	devices := h.deviceManager.ListDevices()
	c.JSON(200, gin.H{
		"total":   len(devices),
		"devices": devices,
	})
}

// 命令管理 API

// AckCommand 命令确认
func (h *Handler) AckCommand(c *gin.Context) {
	var req command.AckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := h.commandQueue.UpdateStatus(req.CommandID, req.Status, req.Message); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"success": true})
}

// ListCommands 列出设备命令
func (h *Handler) ListCommands(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	commands := h.commandQueue.ListCommands(deviceID)
	c.JSON(200, gin.H{
		"device_id": deviceID,
		"commands":  commands,
	})
}

// CancelCommand 取消命令
func (h *Handler) CancelCommand(c *gin.Context) {
	commandID := c.Param("command_id")

	if err := h.commandQueue.CancelCommand(commandID); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"success": true})
}

// 配置管理 API

// UpdateDeviceConfig 更新设备配置
func (h *Handler) UpdateDeviceConfig(c *gin.Context) {
	deviceID := c.Query("device_id")
	configType := c.DefaultQuery("type", "app_config")

	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	// 备份旧配置
	h.storageManager.BackupConfig(deviceID, configType)

	// 保存新配置
	configPath := h.storageManager.GetDeviceConfigPath(deviceID, configType)
	if err := h.storageManager.SaveFile(configPath, c.Request.Body); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	// 创建配置下发命令
	cmdType := command.TypeAppConfigDownload
	priority := command.PriorityAppConfigDownload
	if configType == "client_config" {
		cmdType = command.TypeClientConfigDownload
		priority = command.PriorityClientConfigDownload
	}

	params := map[string]interface{}{
		"download_url": "/api/download/config?device_id=" + deviceID + "&type=" + configType,
	}

	h.commandQueue.AddCommand(deviceID, cmdType, params, priority)

	c.JSON(200, gin.H{"success": true})
}

// RequestDeviceConfig 请求获取设备配置
func (h *Handler) RequestDeviceConfig(c *gin.Context) {
	deviceID := c.Query("device_id")
	configType := c.DefaultQuery("type", "app_config")

	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	// 创建配置上传命令
	cmdType := command.TypeAppConfigUpload
	priority := command.PriorityAppConfigUpload
	if configType == "client_config" {
		cmdType = command.TypeClientConfigUpload
		priority = command.PriorityClientConfigUpload
	}

	params := map[string]interface{}{
		"upload_url": "/api/device/config/upload?device_id=" + deviceID + "&type=" + configType,
	}

	h.commandQueue.AddCommand(deviceID, cmdType, params, priority)

	c.JSON(200, gin.H{"success": true})
}

// UploadDeviceConfig 设备上传配置
func (h *Handler) UploadDeviceConfig(c *gin.Context) {
	deviceID := c.Query("device_id")
	configType := c.DefaultQuery("type", "app_config")

	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	// 备份旧配置
	h.storageManager.BackupConfig(deviceID, configType)

	// 保存上传的配置
	configPath := h.storageManager.GetDeviceConfigPath(deviceID, configType)
	if err := h.storageManager.SaveFile(configPath, c.Request.Body); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"success": true})
}

// ListConfigHistory 列出配置历史
func (h *Handler) ListConfigHistory(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	historyDir := h.storageManager.GetDeviceHistoryDir(deviceID)
	files, err := h.storageManager.ListFiles(historyDir)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"device_id": deviceID,
		"history":   files,
	})
}

// 文件上传管理 API

// UploadLogs 设备上传日志
func (h *Handler) UploadLogs(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	// 生成文件名
	timestamp := time.Now().Format("2006-01-02-150405")
	filename := fmt.Sprintf("app.log.%s.gz", timestamp)

	// 保存文件
	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, "logs")
	filePath := filepath.Join(uploadsDir, filename)

	if err := h.storageManager.SaveFile(filePath, c.Request.Body); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	fileInfo, _ := h.storageManager.GetFileInfo(filePath)

	c.JSON(200, gin.H{
		"success":   true,
		"file_path": filepath.Join("uploads", "logs", filename),
		"file_size": fileInfo.Size,
		"saved_at":  time.Now(),
	})
}

// UploadDb 设备上传数据库
func (h *Handler) UploadDb(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	// 生成文件名
	timestamp := time.Now().Format("2006-01-02-150405")
	filename := fmt.Sprintf("app.db.%s", timestamp)

	// 保存文件
	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, "database")
	filePath := filepath.Join(uploadsDir, filename)

	if err := h.storageManager.SaveFile(filePath, c.Request.Body); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	fileInfo, _ := h.storageManager.GetFileInfo(filePath)

	// 检查数据库文件数量，超过限制则删除最旧的
	files, _ := h.storageManager.ListFiles(uploadsDir)
	deletedCount := 0
	if len(files) > h.config.FileManagement.MaxDbFilesPerDevice {
		// 按时间排序
		sort.Slice(files, func(i, j int) bool {
			return files[i].ModifiedAt.Before(files[j].ModifiedAt)
		})

		// 删除最旧的文件
		toDelete := len(files) - h.config.FileManagement.MaxDbFilesPerDevice
		for i := 0; i < toDelete; i++ {
			oldPath := filepath.Join(uploadsDir, files[i].Name)
			h.storageManager.DeleteFile(oldPath)
			deletedCount++
		}
	}

	c.JSON(200, gin.H{
		"success":       true,
		"file_path":     filepath.Join("uploads", "database", filename),
		"file_size":     fileInfo.Size,
		"saved_at":      time.Now(),
		"total_count":   len(files) - deletedCount + 1,
		"deleted_count": deletedCount,
	})
}

// ListUploads 列出上传文件
func (h *Handler) ListUploads(c *gin.Context) {
	deviceID := c.Query("device_id")
	uploadType := c.Query("type")

	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	if uploadType == "" {
		uploadType = "logs"
	}

	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, uploadType)
	files, err := h.storageManager.ListFiles(uploadsDir)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	// 按时间倒序排序
	sort.Slice(files, func(i, j int) bool {
		return files[i].ModifiedAt.After(files[j].ModifiedAt)
	})

	c.JSON(200, gin.H{
		"device_id": deviceID,
		"type":      uploadType,
		"total":     len(files),
		"files":     files,
	})
}

// DownloadUploadedFile 下载上传的文件
func (h *Handler) DownloadUploadedFile(c *gin.Context) {
	deviceID := c.Query("device_id")
	uploadType := c.Query("type")
	filename := c.Param("filename")

	if deviceID == "" || uploadType == "" || filename == "" {
		c.JSON(400, gin.H{"error": "device_id, type and filename are required"})
		return
	}

	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, uploadType)
	filePath := filepath.Join(uploadsDir, filename)

	if !h.storageManager.FileExists(filePath) {
		c.JSON(404, gin.H{"error": "file not found"})
		return
	}

	c.File(filePath)
}

// DeleteUploadedFile 删除上传的文件
func (h *Handler) DeleteUploadedFile(c *gin.Context) {
	deviceID := c.Query("device_id")
	uploadType := c.Query("type")
	filename := c.Param("filename")

	if deviceID == "" || uploadType == "" || filename == "" {
		c.JSON(400, gin.H{"error": "device_id, type and filename are required"})
		return
	}

	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, uploadType)
	filePath := filepath.Join(uploadsDir, filename)

	if err := h.storageManager.DeleteFile(filePath); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"success": true})
}

// RequestLogs 请求设备上传日志
func (h *Handler) RequestLogs(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	params := map[string]interface{}{
		"upload_url": "/api/device/uploads/logs?device_id=" + deviceID,
	}

	h.commandQueue.AddCommand(deviceID, command.TypeCollectLogs, params, command.PriorityCollectLogs)

	c.JSON(200, gin.H{"success": true})
}

// RequestDb 请求设备上传数据库
func (h *Handler) RequestDb(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	params := map[string]interface{}{
		"upload_url": "/api/device/uploads/db?device_id=" + deviceID,
	}

	h.commandQueue.AddCommand(deviceID, command.TypeDbUpload, params, command.PriorityDbUpload)

	c.JSON(200, gin.H{"success": true})
}

// TriggerUpgrade 触发设备升级
func (h *Handler) TriggerUpgrade(c *gin.Context) {
	var req struct {
		DeviceID      string `json:"device_id" binding:"required"`
		TargetVersion string `json:"target_version" binding:"required"`
		ProductID     string `json:"product_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// 检查设备是否存在
	device, exists := h.deviceManager.GetDevice(req.DeviceID)
	if !exists {
		c.JSON(404, gin.H{"error": "device not found"})
		return
	}

	// 如果未指定产品 ID，使用设备的产品 ID
	productID := req.ProductID
	if productID == "" {
		productID = device.ProductID
	}

	// 检查产品和版本是否存在
	product := h.config.GetProductByID(productID)
	if product == nil || !product.Enabled {
		c.JSON(404, gin.H{"error": "product not found"})
		return
	}

	// 检查版本文件是否存在
	binPath := h.storageManager.GetProductFilePath(productID, req.TargetVersion, "app.bin")
	if !h.storageManager.FileExists(binPath) {
		c.JSON(404, gin.H{"error": "target version not found"})
		return
	}

	// 创建升级命令
	params := map[string]interface{}{
		"target_version": req.TargetVersion,
		"product_id":     productID,
	}

	cmd, err := h.commandQueue.AddCommand(req.DeviceID, command.TypeUpgrade, params, command.PriorityUpgrade)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"success":    true,
		"command_id": cmd.ID,
		"message":    fmt.Sprintf("升级命令已创建，将在下次心跳时下发到设备 %s", req.DeviceID),
	})
}
