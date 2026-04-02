package api

import (
	"archive/tar"
	"compress/gzip"
	"database/sql"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"upgrade-server/internal/command"
	"upgrade-server/internal/config"
	"upgrade-server/internal/database"
	"upgrade-server/internal/device"
	"upgrade-server/internal/storage"

	"github.com/gin-gonic/gin"
)

// Handler API 处理器
type Handler struct {
	config         *config.Config
	db             *database.DB
	deviceManager  *device.Manager
	commandQueue   *command.Queue
	storageManager *storage.Manager
}

// NewHandler 创建 API 处理器
func NewHandler(
	cfg *config.Config,
	db *database.DB,
	deviceMgr *device.Manager,
	cmdQueue *command.Queue,
	storageMgr *storage.Manager,
) *Handler {
	return &Handler{
		config:         cfg,
		db:             db,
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

	product := h.config.GetProductByID(productID)
	if product == nil || !product.Enabled {
		c.JSON(404, gin.H{"error": "product not found"})
		return
	}

	if version == "" {
		version = product.Version
	}

	binPath := h.storageManager.GetProductFilePath(productID, version, "app.bin")

	if !h.storageManager.FileExists(binPath) {
		c.JSON(404, gin.H{"error": "version not found"})
		return
	}

	binInfo, _ := h.storageManager.GetFileInfo(binPath)

	files := gin.H{}
	if binInfo != nil {
		files["app.bin"] = gin.H{
			"size": binInfo.Size,
		}
	}

	packagePath := h.storageManager.GetPackagePath(productID, version)
	packageAvailable := h.storageManager.FileExists(packagePath)
	var packageSize int64
	var packageChecksum string
	if packageAvailable {
		if info, err := h.storageManager.GetFileInfo(packagePath); err == nil {
			packageSize = info.Size
		}
		packageChecksum, _ = h.storageManager.CalculateChecksum(packagePath)
	}

	response := gin.H{
		"product_id":        productID,
		"name":              product.Name,
		"version":           version,
		"files":             files,
		"package_available": packageAvailable,
	}

	if packageAvailable {
		response["package_size"] = packageSize
		response["package_checksum"] = packageChecksum
	}

	c.JSON(200, response)
}

// GetProducts 获取产品列表
func (h *Handler) GetProducts(c *gin.Context) {
	// 从数据库获取产品列表
	products, err := h.db.ListProducts(true) // 只获取启用的产品
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to list products: %v", err)})
		return
	}

	var result []gin.H
	for _, product := range products {
		result = append(result, gin.H{
			"id":             product.ID,
			"name":           product.Name,
			"description":    product.Description,
			"latest_version": product.Version,
			"enabled":        product.Enabled,
			"auto_upgrade":   product.AutoUpgrade,
		})
	}

	c.JSON(200, gin.H{
		"products": result,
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

// DownloadDb 下载应用程序数据库（设备相关）
func (h *Handler) DownloadDb(c *gin.Context) {
	deviceID := c.Query("device_id")

	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	// 数据库文件存储在设备目录下
	filePath := h.storageManager.GetDeviceFilePath(deviceID, "app.db")
	if !h.storageManager.FileExists(filePath) {
		c.JSON(404, gin.H{"error": "file not found"})
		return
	}

	c.File(filePath)
}

// DownloadConfig 下载配置文件（设备相关）
func (h *Handler) DownloadConfig(c *gin.Context) {
	deviceID := c.Query("device_id")
	configType := c.DefaultQuery("type", "app_config")

	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	// 配置文件存储在设备目录下
	filePath := h.storageManager.GetDeviceConfigPath(deviceID, configType)
	if !h.storageManager.FileExists(filePath) {
		c.JSON(404, gin.H{"error": "config not found"})
		return
	}

	c.File(filePath)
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

// DeleteDevice 删除设备
func (h *Handler) DeleteDevice(c *gin.Context) {
	deviceID := c.Param("device_id")
	if err := h.db.DeleteDevice(deviceID); err != nil {
		c.JSON(404, gin.H{"error": "device not found"})
		return
	}
	c.JSON(200, gin.H{"success": true})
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
	cmdType := command.TypeUploadConfigs
	priority := command.PriorityUploadConfigs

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

// ListDeviceConfigs 列出设备的所有配置文件
func (h *Handler) ListDeviceConfigs(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	// 查找所有 .toml 配置文件
	var configs []gin.H
	configTypes := []string{"app_config", "client_config"}

	for _, configType := range configTypes {
		configPath := h.storageManager.GetDeviceConfigPath(deviceID, configType)

		if h.storageManager.FileExists(configPath) {
			fileInfo, err := h.storageManager.GetFileInfo(configPath)
			if err == nil {
				configs = append(configs, gin.H{
					"type":        configType,
					"name":        configType + ".toml",
					"size":        fileInfo.Size,
					"modified_at": fileInfo.ModifiedAt,
					"path":        configPath,
				})
			}
		}
	}

	c.JSON(200, gin.H{
		"device_id": deviceID,
		"configs":   configs,
		"total":     len(configs),
	})
}

// GetDeviceConfig 获取设备配置文件内容
func (h *Handler) GetDeviceConfig(c *gin.Context) {
	deviceID := c.Query("device_id")
	configType := c.DefaultQuery("type", "app_config")

	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	configPath := h.storageManager.GetDeviceConfigPath(deviceID, configType)

	if !h.storageManager.FileExists(configPath) {
		c.JSON(404, gin.H{"error": "config file not found"})
		return
	}

	// 读取配置文件内容
	content, err := os.ReadFile(configPath)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to read config: %v", err)})
		return
	}

	fileInfo, _ := h.storageManager.GetFileInfo(configPath)

	c.JSON(200, gin.H{
		"device_id":   deviceID,
		"type":        configType,
		"content":     string(content),
		"size":        fileInfo.Size,
		"modified_at": fileInfo.ModifiedAt,
	})
}

// SaveDeviceConfig 保存设备配置文件（不下发）
func (h *Handler) SaveDeviceConfig(c *gin.Context) {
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
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to save config: %v", err)})
		return
	}

	c.JSON(200, gin.H{
		"success":   true,
		"device_id": deviceID,
		"type":      configType,
		"message":   "配置已保存，使用下发按钮将配置发送到设备",
	})
}

// DownloadDeviceConfigToDevice 下发配置到设备
func (h *Handler) DownloadDeviceConfigToDevice(c *gin.Context) {
	deviceID := c.Query("device_id")
	configType := c.DefaultQuery("type", "app_config")

	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	// 检查配置文件是否存在
	configPath := h.storageManager.GetDeviceConfigPath(deviceID, configType)
	if !h.storageManager.FileExists(configPath) {
		c.JSON(404, gin.H{"error": "config file not found, please save config first"})
		return
	}

	// 创建配置下发命令
	cmdType := command.TypeAppConfigDownload
	priority := command.PriorityAppConfigDownload

	params := map[string]interface{}{
		"download_url": "/api/download/config?device_id=" + deviceID + "&type=" + configType,
	}

	cmd, err := h.commandQueue.AddCommand(deviceID, cmdType, params, priority)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to create command: %v", err)})
		return
	}

	c.JSON(200, gin.H{
		"success":    true,
		"device_id":  deviceID,
		"type":       configType,
		"command_id": cmd.ID,
		"message":    "配置下发命令已创建，将在下次心跳时发送到设备",
	})
}

// RequestDeviceConfigFromDevice 从设备获取配置
func (h *Handler) RequestDeviceConfigFromDevice(c *gin.Context) {
	deviceID := c.Query("device_id")
	configType := c.DefaultQuery("type", "app_config")

	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	// 创建配置上传命令
	cmdType := command.TypeUploadConfigs
	priority := command.PriorityUploadConfigs

	params := map[string]interface{}{
		"upload_url": "/api/device/config/upload?device_id=" + deviceID + "&type=" + configType,
	}

	cmd, err := h.commandQueue.AddCommand(deviceID, cmdType, params, priority)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to create command: %v", err)})
		return
	}

	c.JSON(200, gin.H{
		"success":    true,
		"device_id":  deviceID,
		"type":       configType,
		"command_id": cmd.ID,
		"message":    "配置获取命令已创建，设备将在下次心跳时上传配置",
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

	// 生成时间戳文件夹名
	timestamp := time.Now().Format("2006-01-02-150405")

	// 创建设备日志上传目录
	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, "logs")
	timestampDir := filepath.Join(uploadsDir, timestamp)

	if err := os.MkdirAll(timestampDir, 0755); err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("创建目录失败: %v", err)})
		return
	}

	// 读取上传的 gzip 压缩数据
	gzReader, err := gzip.NewReader(c.Request.Body)
	if err != nil {
		c.JSON(400, gin.H{"error": fmt.Sprintf("解压 gzip 失败: %v", err)})
		return
	}
	defer gzReader.Close()

	// 解压 tar 包
	tarReader := tar.NewReader(gzReader)

	var fileCount int
	var totalSize int64
	savedFiles := []string{}

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			c.JSON(500, gin.H{"error": fmt.Sprintf("读取 tar 失败: %v", err)})
			return
		}

		// 只处理普通文件
		if header.Typeflag != tar.TypeReg {
			continue
		}

		// 保存文件
		filename := filepath.Base(header.Name) // 防止路径遍历攻击
		filePath := filepath.Join(timestampDir, filename)

		outFile, err := os.Create(filePath)
		if err != nil {
			log.Printf("创建文件失败 %s: %v", filePath, err)
			continue
		}

		written, err := io.Copy(outFile, tarReader)
		outFile.Close()

		if err != nil {
			log.Printf("写入文件失败 %s: %v", filePath, err)
			os.Remove(filePath)
			continue
		}

		fileCount++
		totalSize += written
		savedFiles = append(savedFiles, filename)
		log.Printf("已保存日志文件: %s，大小: %d 字节", filename, written)
	}

	if fileCount == 0 {
		c.JSON(400, gin.H{"error": "未找到任何日志文件"})
		return
	}

	c.JSON(200, gin.H{
		"success":     true,
		"device_id":   deviceID,
		"timestamp":   timestamp,
		"file_count":  fileCount,
		"total_size":  totalSize,
		"saved_files": savedFiles,
		"upload_dir":  filepath.Join("uploads", "logs", timestamp),
		"saved_at":    time.Now(),
	})
}

// UploadDb 设备上传数据库
func (h *Handler) UploadDb(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	// 生成时间戳文件夹名
	timestamp := time.Now().Format("2006-01-02-150405")

	// 创建设备数据库上传目录
	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, "database")
	timestampDir := filepath.Join(uploadsDir, timestamp)

	if err := os.MkdirAll(timestampDir, 0755); err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("创建目录失败: %v", err)})
		return
	}

	// 读取上传的 gzip 压缩数据
	gzReader, err := gzip.NewReader(c.Request.Body)
	if err != nil {
		c.JSON(400, gin.H{"error": fmt.Sprintf("解压 gzip 失败: %v", err)})
		return
	}
	defer gzReader.Close()

	// 解压 tar 包
	tarReader := tar.NewReader(gzReader)

	var fileCount int
	var totalSize int64
	savedFiles := []string{}

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			c.JSON(500, gin.H{"error": fmt.Sprintf("读取 tar 失败: %v", err)})
			return
		}

		// 只处理普通文件
		if header.Typeflag != tar.TypeReg {
			continue
		}

		// 保存文件
		filename := filepath.Base(header.Name) // 防止路径遍历攻击
		filePath := filepath.Join(timestampDir, filename)

		outFile, err := os.Create(filePath)
		if err != nil {
			log.Printf("创建文件失败 %s: %v", filePath, err)
			continue
		}

		written, err := io.Copy(outFile, tarReader)
		outFile.Close()

		if err != nil {
			log.Printf("写入文件失败 %s: %v", filePath, err)
			os.Remove(filePath)
			continue
		}

		fileCount++
		totalSize += written
		savedFiles = append(savedFiles, filename)
		log.Printf("已保存数据库文件: %s，大小: %d 字节", filename, written)
	}

	if fileCount == 0 {
		c.JSON(400, gin.H{"error": "未找到任何数据库文件"})
		return
	}

	c.JSON(200, gin.H{
		"success":     true,
		"device_id":   deviceID,
		"timestamp":   timestamp,
		"file_count":  fileCount,
		"total_size":  totalSize,
		"saved_files": savedFiles,
		"upload_dir":  filepath.Join("uploads", "database", timestamp),
		"saved_at":    time.Now(),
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

// DeleteUploadHistory 删除指定时间戳目录下的所有上传文件
func (h *Handler) DeleteUploadHistory(c *gin.Context) {
	deviceID := c.Query("device_id")
	uploadType := c.Query("type")
	timestamp := c.Query("timestamp")

	if deviceID == "" || uploadType == "" || timestamp == "" {
		c.JSON(400, gin.H{"error": "device_id, type and timestamp are required"})
		return
	}

	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, uploadType)
	timestampDir := filepath.Join(uploadsDir, filepath.Base(timestamp))

	if err := os.RemoveAll(timestampDir); err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to delete: %v", err)})
		return
	}

	log.Printf("Deleted upload history: device=%s, type=%s, timestamp=%s", deviceID, uploadType, timestamp)
	c.JSON(200, gin.H{"success": true})
}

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

// ListUploadHistory 列出设备上传历史（按时间戳目录，支持 logs/database）
func (h *Handler) ListUploadHistory(c *gin.Context) {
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

	entries, err := os.ReadDir(uploadsDir)
	if err != nil {
		if os.IsNotExist(err) {
			c.JSON(200, gin.H{"device_id": deviceID, "type": uploadType, "history": []interface{}{}})
			return
		}
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	type HistoryEntry struct {
		Timestamp string             `json:"timestamp"`
		Files     []storage.FileInfo `json:"files"`
	}

	history := []HistoryEntry{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		tsDir := filepath.Join(uploadsDir, entry.Name())
		files, err := h.storageManager.ListFiles(tsDir)
		if err != nil || files == nil {
			files = []storage.FileInfo{}
		}
		history = append(history, HistoryEntry{
			Timestamp: entry.Name(),
			Files:     files,
		})
	}

	sort.Slice(history, func(i, j int) bool {
		return history[i].Timestamp > history[j].Timestamp
	})

	c.JSON(200, gin.H{
		"device_id": deviceID,
		"type":      uploadType,
		"history":   history,
	})
}

// DownloadUploadedFileByTimestamp 下载指定时间戳目录下的上传文件
func (h *Handler) DownloadUploadedFileByTimestamp(c *gin.Context) {
	deviceID := c.Query("device_id")
	uploadType := c.Query("type")
	timestamp := c.Query("timestamp")
	filename := c.Query("filename")

	if deviceID == "" || uploadType == "" || timestamp == "" || filename == "" {
		c.JSON(400, gin.H{"error": "device_id, type, timestamp and filename are required"})
		return
	}

	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, uploadType)
	filePath := filepath.Join(uploadsDir, filepath.Base(timestamp), filepath.Base(filename))

	if !h.storageManager.FileExists(filePath) {
		c.JSON(404, gin.H{"error": "file not found"})
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filepath.Base(filename)))
	c.File(filePath)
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

	h.commandQueue.AddCommand(deviceID, command.TypeUploadLogs, params, command.PriorityUploadLogs)

	c.JSON(200, gin.H{"success": true})
}

// RequestDb 请求设备上传数据库（旧接口，tar.gz 方式）
func (h *Handler) RequestDb(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	params := map[string]interface{}{
		"upload_url": "/api/device/uploads/db?device_id=" + deviceID,
	}

	h.commandQueue.AddCommand(deviceID, command.TypeUploadDatabases, params, command.PriorityUploadDatabases)

	c.JSON(200, gin.H{"success": true})
}

// RequestUploadDatabases 请求设备上传数据库（新接口，multipart 多文件方式，读取 database_files 配置）
func (h *Handler) RequestUploadDatabases(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	params := map[string]interface{}{}
	h.commandQueue.AddCommand(deviceID, command.TypeUploadDatabases, params, command.PriorityUploadDatabases)

	c.JSON(200, gin.H{"success": true})
}

// RequestUploadConfigs 请求设备上传配置文件（读取 config_files 配置）
func (h *Handler) RequestUploadConfigs(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	params := map[string]interface{}{}
	h.commandQueue.AddCommand(deviceID, command.TypeUploadConfigs, params, command.PriorityUploadConfigs)

	c.JSON(200, gin.H{"success": true})
}

// extractTarGz extracts a tar.gz stream into destDir, returning saved filenames and total size.
func extractTarGz(r io.Reader, destDir string) ([]string, int64, error) {
	gzReader, err := gzip.NewReader(r)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzReader.Close()

	tarReader := tar.NewReader(gzReader)
	var savedFiles []string
	var totalSize int64

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, 0, fmt.Errorf("failed to read tar: %w", err)
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}

		filename := filepath.Base(header.Name) // prevent path traversal
		filePath := filepath.Join(destDir, filename)

		outFile, err := os.Create(filePath)
		if err != nil {
			log.Printf("failed to create file %s: %v", filePath, err)
			continue
		}

		written, err := io.Copy(outFile, tarReader)
		outFile.Close()
		if err != nil {
			log.Printf("failed to write file %s: %v", filePath, err)
			os.Remove(filePath)
			continue
		}

		savedFiles = append(savedFiles, filename)
		totalSize += written
		log.Printf("extracted: %s (%d bytes)", filename, written)
	}

	return savedFiles, totalSize, nil
}

// HandleMultiFileUpload handles multi-file uploads for databases and configs.
// Supports multipart/form-data with multiple files in a single request.
// Route: POST /api/device/uploads/:type?device_id={id}
// where type is "database" or "config"
func (h *Handler) HandleMultiFileUpload(c *gin.Context) {
	deviceID := c.Query("device_id")
	uploadType := c.Param("type") // "database" or "config"

	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	if uploadType != "database" && uploadType != "config" && uploadType != "logs" {
		c.JSON(400, gin.H{"error": "invalid upload type, must be 'database', 'config' or 'logs'"})
		return
	}

	// tar.gz 上传路径（Content-Type: application/x-tar 或 application/gzip）
	ct := c.GetHeader("Content-Type")
	if strings.Contains(ct, "application/x-tar") || strings.Contains(ct, "application/gzip") || strings.Contains(ct, "application/octet-stream") {
		timestamp := time.Now().Format("2006-01-02-150405")
		uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, uploadType)
		timestampDir := filepath.Join(uploadsDir, timestamp)

		if err := os.MkdirAll(timestampDir, 0755); err != nil {
			c.JSON(500, gin.H{"error": fmt.Sprintf("failed to create upload directory: %v", err)})
			return
		}

		savedFiles, totalSize, err := extractTarGz(c.Request.Body, timestampDir)
		if err != nil {
			c.JSON(400, gin.H{"error": fmt.Sprintf("failed to extract tar.gz: %v", err)})
			return
		}
		if len(savedFiles) == 0 {
			c.JSON(400, gin.H{"error": "no files found in archive"})
			return
		}

		var uploadedFiles []gin.H
		for _, name := range savedFiles {
			uploadedFiles = append(uploadedFiles, gin.H{"filename": name})
		}

		log.Printf("tar.gz upload: device=%s, type=%s, files=%d, total_bytes=%d", deviceID, uploadType, len(savedFiles), totalSize)
		c.JSON(200, gin.H{
			"success":        true,
			"device_id":      deviceID,
			"upload_type":    uploadType,
			"timestamp":      timestamp,
			"file_count":     len(savedFiles),
			"total_size":     totalSize,
			"uploaded_files": uploadedFiles,
			"upload_dir":     filepath.Join("uploads", uploadType, timestamp),
			"saved_at":       time.Now(),
		})
		return
	}

	// multipart 上传路径（向后兼容）
	maxSize := int64(32 << 20) // 32MB
	if err := c.Request.ParseMultipartForm(maxSize); err != nil {
		c.JSON(400, gin.H{"error": fmt.Sprintf("failed to parse multipart form: %v", err)})
		return
	}

	// Get all files from the "files" field
	form := c.Request.MultipartForm
	files, ok := form.File["files"]
	if !ok || len(files) == 0 {
		c.JSON(400, gin.H{"error": "no files provided"})
		return
	}

	// Validate file types based on upload type
	for _, file := range files {
		filename := file.Filename
		if uploadType == "database" && !strings.HasSuffix(filename, ".db") {
			c.JSON(400, gin.H{"error": fmt.Sprintf("invalid file type for database upload: %s (expected .db)", filename)})
			return
		}
		if uploadType == "config" && !strings.HasSuffix(filename, ".toml") {
			c.JSON(400, gin.H{"error": fmt.Sprintf("invalid file type for config upload: %s (expected .toml)", filename)})
			return
		}
		// logs: accept any file (no extension restriction)
	}

	// Generate timestamped directory
	timestamp := time.Now().Format("2006-01-02-150405")
	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, uploadType)
	timestampDir := filepath.Join(uploadsDir, timestamp)

	if err := os.MkdirAll(timestampDir, 0755); err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to create upload directory: %v", err)})
		return
	}

	// Save each file
	var uploadedFiles []gin.H
	var totalSize int64
	var fileCount int
	var errors []string

	for _, fileHeader := range files {
		// Open the uploaded file
		file, err := fileHeader.Open()
		if err != nil {
			errors = append(errors, fmt.Sprintf("failed to open %s: %v", fileHeader.Filename, err))
			continue
		}

		// Create destination file (preserve original filename)
		destPath := filepath.Join(timestampDir, filepath.Base(fileHeader.Filename))
		destFile, err := os.Create(destPath)
		if err != nil {
			file.Close()
			errors = append(errors, fmt.Sprintf("failed to create %s: %v", fileHeader.Filename, err))
			continue
		}

		// Copy file content
		written, err := io.Copy(destFile, file)
		file.Close()
		destFile.Close()

		if err != nil {
			errors = append(errors, fmt.Sprintf("failed to write %s: %v", fileHeader.Filename, err))
			continue
		}

		uploadedFiles = append(uploadedFiles, gin.H{
			"filename": fileHeader.Filename,
			"size":     written,
			"path":     filepath.Join("uploads", uploadType, timestamp, fileHeader.Filename),
		})
		totalSize += written
		fileCount++
		log.Printf("Uploaded file: %s (%d bytes) for device %s", fileHeader.Filename, written, deviceID)
	}

	// Audit logging
	log.Printf("Multi-file upload: device=%s, type=%s, files=%d, total_bytes=%d", deviceID, uploadType, fileCount, totalSize)

	// Return response
	response := gin.H{
		"success":        len(errors) == 0,
		"device_id":      deviceID,
		"upload_type":    uploadType,
		"timestamp":      timestamp,
		"file_count":     fileCount,
		"total_size":     totalSize,
		"uploaded_files": uploadedFiles,
		"upload_dir":     filepath.Join("uploads", uploadType, timestamp),
		"saved_at":       time.Now(),
	}

	if len(errors) > 0 {
		response["errors"] = errors
		if fileCount == 0 {
			c.JSON(500, gin.H{"error": "all file uploads failed", "details": errors})
			return
		}
	}

	c.JSON(200, response)
}

// HandleConfigDownload handles config file download requests.
// Route: GET /api/download/config?device_id={id}&filename={name}
func (h *Handler) HandleConfigDownload(c *gin.Context) {
	deviceID := c.Query("device_id")
	filename := c.Query("filename")

	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	if filename == "" {
		c.JSON(400, gin.H{"error": "filename is required"})
		return
	}

	// Get config type from filename (strip .toml extension)
	configType := strings.TrimSuffix(filename, ".toml")
	if configType == "" {
		configType = "app_config"
	}

	// Try to get the config file
	content, fileInfo, err := h.storageManager.GetConfigFile(deviceID, configType)
	if err != nil {
		c.JSON(404, gin.H{"error": fmt.Sprintf("config file not found: %v", err)})
		return
	}

	// Set response headers
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileInfo.Name))
	c.Header("Content-Length", fmt.Sprintf("%d", fileInfo.Size))

	// Write file content
	c.Data(200, "application/octet-stream", content)

	// Audit logging
	log.Printf("Config download: device=%s, file=%s, size=%d", deviceID, fileInfo.Name, fileInfo.Size)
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

	// 从数据库检查产品是否存在
	product, err := h.db.GetProduct(productID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(404, gin.H{"error": "product not found"})
		} else {
			c.JSON(500, gin.H{"error": fmt.Sprintf("failed to get product: %v", err)})
		}
		return
	}

	if !product.Enabled {
		c.JSON(400, gin.H{"error": "product is disabled"})
		return
	}

	// 检查版本文件是否存在（优先检查压缩包，其次检查二进制文件）
	packagePath := h.storageManager.GetPackagePath(productID, req.TargetVersion)
	binPath := h.storageManager.GetProductFilePath(productID, req.TargetVersion, "app.bin")
	
	if !h.storageManager.FileExists(packagePath) && !h.storageManager.FileExists(binPath) {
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

// BatchOperation 批量操作
func (h *Handler) BatchOperation(c *gin.Context) {
	var req struct {
		DeviceIDs []string               `json:"device_ids" binding:"required,min=1"`
		Operation string                 `json:"operation" binding:"required"`
		Params    map[string]interface{} `json:"params"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// 验证操作类型
	var cmdType string
	var priority int
	switch req.Operation {
	case "upgrade":
		cmdType = command.TypeUpgrade
		priority = command.PriorityUpgrade
	case "restart":
		cmdType = command.TypeRestart
		priority = command.PriorityRestart
	case "app_config_download":
		cmdType = command.TypeAppConfigDownload
		priority = command.PriorityAppConfigDownload
	case "collect_logs":
		cmdType = command.TypeUploadLogs
		priority = command.PriorityUploadLogs
	case "db_upload":
		cmdType = command.TypeUploadDatabases
		priority = command.PriorityUploadDatabases
	case "upload_databases":
		cmdType = command.TypeUploadDatabases
		priority = command.PriorityUploadDatabases
	case "upload_configs":
		cmdType = command.TypeUploadConfigs
		priority = command.PriorityUploadConfigs
	default:
		c.JSON(400, gin.H{"error": "invalid operation type"})
		return
	}

	// 批量创建命令
	results := make([]map[string]interface{}, 0, len(req.DeviceIDs))
	successCount := 0
	failedCount := 0

	for _, deviceID := range req.DeviceIDs {
		result := map[string]interface{}{
			"device_id": deviceID,
		}

		// 检查设备是否存在
		device, exists := h.deviceManager.GetDevice(deviceID)
		if !exists {
			result["success"] = false
			result["error"] = "device not found"
			failedCount++
			results = append(results, result)
			continue
		}

		// 对于升级操作，需要额外验证
		if req.Operation == "upgrade" {
			targetVersion, ok := req.Params["target_version"].(string)
			if !ok || targetVersion == "" {
				result["success"] = false
				result["error"] = "target_version is required for upgrade"
				failedCount++
				results = append(results, result)
				continue
			}

			// 获取产品 ID
			productID := device.ProductID
			if pid, ok := req.Params["product_id"].(string); ok && pid != "" {
				productID = pid
			}

			// 检查产品和版本是否存在
			product := h.config.GetProductByID(productID)
			if product == nil || !product.Enabled {
				result["success"] = false
				result["error"] = "product not found or disabled"
				failedCount++
				results = append(results, result)
				continue
			}

			// 检查版本文件是否存在
			binPath := h.storageManager.GetProductFilePath(productID, targetVersion, "app.bin")
			if !h.storageManager.FileExists(binPath) {
				result["success"] = false
				result["error"] = "target version not found"
				failedCount++
				results = append(results, result)
				continue
			}

			// 确保 params 中包含 product_id
			if req.Params == nil {
				req.Params = make(map[string]interface{})
			}
			req.Params["product_id"] = productID
		}

		// 创建命令
		cmd, err := h.commandQueue.AddCommand(deviceID, cmdType, req.Params, priority)
		if err != nil {
			result["success"] = false
			result["error"] = err.Error()
			failedCount++
		} else {
			result["success"] = true
			result["command_id"] = cmd.ID
			successCount++
		}

		results = append(results, result)
	}

	c.JSON(200, gin.H{
		"success":       true,
		"total":         len(req.DeviceIDs),
		"success_count": successCount,
		"failed_count":  failedCount,
		"results":       results,
		"message":       fmt.Sprintf("批量操作完成：成功 %d 个，失败 %d 个", successCount, failedCount),
	})
}

// 产品管理 API

// CreateProduct 创建产品
func (h *Handler) CreateProduct(c *gin.Context) {
	var req struct {
		ID          string `json:"id" binding:"required"`
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	product := &database.Product{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		Version:     "",    // 初始版本为空
		Enabled:     true,  // 默认启用
		AutoUpgrade: false, // 默认不自动升级
	}

	if err := h.db.CreateProduct(product); err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to create product: %v", err)})
		return
	}

	c.JSON(201, gin.H{
		"success": true,
		"product": product,
	})
}

// GetProduct 获取产品详情
func (h *Handler) GetProduct(c *gin.Context) {
	productID := c.Param("product_id")

	product, err := h.db.GetProduct(productID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(404, gin.H{"error": "product not found"})
		} else {
			c.JSON(500, gin.H{"error": fmt.Sprintf("failed to get product: %v", err)})
		}
		return
	}

	c.JSON(200, gin.H{
		"product": product,
	})
}

// ListAllProducts 列出所有产品（包括禁用的）
func (h *Handler) ListAllProducts(c *gin.Context) {
	products, err := h.db.ListProductsWithLatestVersion(false)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to list products: %v", err)})
		return
	}

	c.JSON(200, gin.H{
		"products": products,
	})
}

// UpdateProduct 更新产品
func (h *Handler) UpdateProduct(c *gin.Context) {
	productID := c.Param("product_id")

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Version     string `json:"version"`
		Enabled     *bool  `json:"enabled"`
		AutoUpgrade *bool  `json:"auto_upgrade"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// 获取现有产品
	product, err := h.db.GetProduct(productID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(404, gin.H{"error": "product not found"})
		} else {
			c.JSON(500, gin.H{"error": fmt.Sprintf("failed to get product: %v", err)})
		}
		return
	}

	// 更新字段
	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Version != "" {
		product.Version = req.Version
	}
	if req.Enabled != nil {
		product.Enabled = *req.Enabled
	}
	if req.AutoUpgrade != nil {
		product.AutoUpgrade = *req.AutoUpgrade
	}

	if err := h.db.UpdateProduct(product); err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to update product: %v", err)})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"product": product,
	})
}

// DeleteProduct 删除产品
func (h *Handler) DeleteProduct(c *gin.Context) {
	productID := c.Param("product_id")

	// 先删除数据库记录
	if err := h.db.DeleteProduct(productID); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(404, gin.H{"error": "product not found"})
		} else {
			c.JSON(500, gin.H{"error": fmt.Sprintf("failed to delete product: %v", err)})
		}
		return
	}

	// 删除产品文件夹
	if err := h.storageManager.DeleteProductDir(productID); err != nil {
		// 记录错误但不影响响应，因为数据库记录已删除
		fmt.Printf("Warning: failed to delete product directory for %s: %v\n", productID, err)
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "product deleted successfully",
	})
}

// CreateProductVersion 创建产品版本
func (h *Handler) CreateProductVersion(c *gin.Context) {
	productID := c.Param("product_id")

	var req struct {
		Version      string `json:"version" binding:"required"`
		ReleaseNotes string `json:"release_notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// 检查产品是否存在
	if _, err := h.db.GetProduct(productID); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(404, gin.H{"error": "product not found"})
		} else {
			c.JSON(500, gin.H{"error": fmt.Sprintf("failed to get product: %v", err)})
		}
		return
	}

	// 检查文件是否存在
	filePath := h.storageManager.GetProductFilePath(productID, req.Version, "app.bin")
	if !h.storageManager.FileExists(filePath) {
		c.JSON(400, gin.H{"error": "binary file not found, please upload app.bin first"})
		return
	}

	// 获取文件信息
	fileInfo, err := h.storageManager.GetFileInfo(filePath)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to get file info: %v", err)})
		return
	}

	version := &database.ProductVersion{
		ProductID:    productID,
		Version:      req.Version,
		FilePath:     filePath,
		FileSize:     fileInfo.Size,
		ReleaseNotes: req.ReleaseNotes,
	}

	if err := h.db.CreateProductVersion(version); err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to create product version: %v", err)})
		return
	}

	c.JSON(201, gin.H{
		"success": true,
		"version": version,
	})
}

// ListProductVersions 列出产品的所有版本
func (h *Handler) ListProductVersions(c *gin.Context) {
	productID := c.Param("product_id")

	versions, err := h.db.ListProductVersions(productID)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to list versions: %v", err)})
		return
	}

	c.JSON(200, gin.H{
		"versions": versions,
	})
}

// DeleteProductVersion 删除产品版本
func (h *Handler) DeleteProductVersion(c *gin.Context) {
	productID := c.Param("product_id")
	version := c.Param("version")

	// 先删除数据库记录
	if err := h.db.DeleteProductVersion(productID, version); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(404, gin.H{"error": "version not found"})
		} else {
			c.JSON(500, gin.H{"error": fmt.Sprintf("failed to delete version: %v", err)})
		}
		return
	}

	// 删除版本文件夹
	if err := h.storageManager.DeleteProductVersionDir(productID, version); err != nil {
		// 记录错误但不影响响应，因为数据库记录已删除
		fmt.Printf("Warning: failed to delete version directory for %s/%s: %v\n", productID, version, err)
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "version deleted successfully",
	})
}

// UploadProductBinary 上传产品二进制文件
func (h *Handler) UploadProductBinary(c *gin.Context) {
	productID := c.Param("product_id")
	version := c.PostForm("version")

	if version == "" {
		c.JSON(400, gin.H{"error": "version is required"})
		return
	}

	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(400, gin.H{"error": "file is required"})
		return
	}

	// 打开文件
	src, err := file.Open()
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to open file: %v", err)})
		return
	}
	defer src.Close()

	// 保存文件
	filePath := h.storageManager.GetProductFilePath(productID, version, "app.bin")
	if err := h.storageManager.SaveFile(filePath, src); err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to save file: %v", err)})
		return
	}

	c.JSON(200, gin.H{
		"success":   true,
		"message":   "file uploaded successfully",
		"file_path": filePath,
		"file_size": file.Size,
	})
}

// 命令历史管理 API

// ListCommandHistory 列出命令历史
func (h *Handler) ListCommandHistory(c *gin.Context) {
	deviceID := c.Query("device_id")
	status := c.Query("status")
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "20")

	var pageInt, pageSizeInt int
	fmt.Sscanf(page, "%d", &pageInt)
	fmt.Sscanf(pageSize, "%d", &pageSizeInt)

	if pageInt < 1 {
		pageInt = 1
	}
	if pageSizeInt < 1 || pageSizeInt > 100 {
		pageSizeInt = 20
	}

	offset := (pageInt - 1) * pageSizeInt

	commands, total, err := h.db.ListCommandHistory(deviceID, status, pageSizeInt, offset)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to list command history: %v", err)})
		return
	}

	c.JSON(200, gin.H{
		"commands":   commands,
		"total":      total,
		"page":       pageInt,
		"page_size":  pageSizeInt,
		"total_page": (total + pageSizeInt - 1) / pageSizeInt,
	})
}

// GetCommandHistoryDetail 获取命令历史详情
func (h *Handler) GetCommandHistoryDetail(c *gin.Context) {
	commandID := c.Param("command_id")

	cmd, err := h.db.GetCommandHistory(commandID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(404, gin.H{"error": "command not found"})
		} else {
			c.JSON(500, gin.H{"error": fmt.Sprintf("failed to get command: %v", err)})
		}
		return
	}

	c.JSON(200, gin.H{
		"command": cmd,
	})
}

// DeleteCommandHistory 删除命令历史
func (h *Handler) DeleteCommandHistoryRecord(c *gin.Context) {
	commandID := c.Param("command_id")

	if err := h.db.DeleteCommandHistory(commandID); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(404, gin.H{"error": "command not found"})
		} else {
			c.JSON(500, gin.H{"error": fmt.Sprintf("failed to delete command: %v", err)})
		}
		return
	}

	c.JSON(200, gin.H{"success": true})
}

// GetCommandStatistics 获取命令统计
func (h *Handler) GetCommandStatistics(c *gin.Context) {
	deviceID := c.Query("device_id")
	startTime := c.DefaultQuery("start_time", time.Now().AddDate(0, 0, -7).Format(time.RFC3339))
	endTime := c.DefaultQuery("end_time", time.Now().Format(time.RFC3339))

	start, err := time.Parse(time.RFC3339, startTime)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid start_time format"})
		return
	}

	end, err := time.Parse(time.RFC3339, endTime)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid end_time format"})
		return
	}

	stats, err := h.db.GetCommandStatistics(deviceID, start, end)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to get statistics: %v", err)})
		return
	}

	c.JSON(200, gin.H{
		"statistics": stats,
		"start_time": start,
		"end_time":   end,
	})
}

// CleanupCommandHistory 清理旧的命令历史
func (h *Handler) CleanupCommandHistory(c *gin.Context) {
	days := c.DefaultQuery("days", "30")
	var daysInt int
	fmt.Sscanf(days, "%d", &daysInt)

	if daysInt < 1 {
		c.JSON(400, gin.H{"error": "days must be greater than 0"})
		return
	}

	count, err := h.db.CleanupOldCommandHistory(daysInt)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to cleanup: %v", err)})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"deleted": count,
		"message": fmt.Sprintf("已清理 %d 天前的 %d 条命令历史", daysInt, count),
	})
}

// GetAllPendingCommands 获取所有待处理命令（用于命令队列页面）
func (h *Handler) GetAllPendingCommands(c *gin.Context) {
	// 从内存队列获取所有待处理命令
	allCommands := make(map[string]interface{})
	devices := h.deviceManager.ListDevices()

	for _, device := range devices {
		commands := h.commandQueue.ListCommands(device.DeviceID)
		if len(commands) > 0 {
			allCommands[device.DeviceID] = gin.H{
				"device_name": device.DeviceName,
				"commands":    commands,
			}
		}
	}

	c.JSON(200, gin.H{
		"pending_commands": allCommands,
		"total_devices":    len(allCommands),
	})
}

// ListConfigUploadHistory 列出设备配置上传历史（按时间戳目录）
func (h *Handler) ListConfigUploadHistory(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, "config")

	entries, err := os.ReadDir(uploadsDir)
	if err != nil {
		if os.IsNotExist(err) {
			c.JSON(200, gin.H{"device_id": deviceID, "history": []interface{}{}})
			return
		}
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	type HistoryEntry struct {
		Timestamp string             `json:"timestamp"`
		Files     []storage.FileInfo `json:"files"`
	}

	var history []HistoryEntry
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		tsDir := filepath.Join(uploadsDir, entry.Name())
		files, err := h.storageManager.ListFiles(tsDir)
		if err != nil {
			continue
		}
		history = append(history, HistoryEntry{
			Timestamp: entry.Name(),
			Files:     files,
		})
	}

	// 按时间戳倒序
	sort.Slice(history, func(i, j int) bool {
		return history[i].Timestamp > history[j].Timestamp
	})

	c.JSON(200, gin.H{
		"device_id": deviceID,
		"history":   history,
	})
}

// GetUploadedConfigContent 读取历史上传配置文件内容
func (h *Handler) GetUploadedConfigContent(c *gin.Context) {
	deviceID := c.Query("device_id")
	timestamp := c.Query("timestamp")
	filename := c.Query("filename")

	if deviceID == "" || timestamp == "" || filename == "" {
		c.JSON(400, gin.H{"error": "device_id, timestamp and filename are required"})
		return
	}

	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, "config")
	filePath := filepath.Join(uploadsDir, filepath.Base(timestamp), filepath.Base(filename))

	if !h.storageManager.FileExists(filePath) {
		c.JSON(404, gin.H{"error": "file not found"})
		return
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to read file: %v", err)})
		return
	}

	fileInfo, _ := h.storageManager.GetFileInfo(filePath)

	c.JSON(200, gin.H{
		"device_id":   deviceID,
		"timestamp":   timestamp,
		"filename":    filename,
		"content":     string(content),
		"size":        fileInfo.Size,
		"modified_at": fileInfo.ModifiedAt,
	})
}

// DeleteConfigUploadHistory 删除指定时间戳目录下的配置上传历史
func (h *Handler) DeleteConfigUploadHistory(c *gin.Context) {
	deviceID := c.Query("device_id")
	timestamp := c.Query("timestamp")

	if deviceID == "" || timestamp == "" {
		c.JSON(400, gin.H{"error": "device_id and timestamp are required"})
		return
	}

	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, "config")
	timestampDir := filepath.Join(uploadsDir, filepath.Base(timestamp))

	if err := os.RemoveAll(timestampDir); err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to delete: %v", err)})
		return
	}

	log.Printf("Deleted config upload history: device=%s, timestamp=%s", deviceID, timestamp)
	c.JSON(200, gin.H{"success": true})
}

// ===== 设备分组 API =====

// ListGroups 列出分组
func (h *Handler) ListGroups(c *gin.Context) {
	productID := c.Query("product_id")
	var groups []*database.DeviceGroup
	var err error
	if productID != "" {
		groups, err = h.db.ListDeviceGroupsByProduct(productID)
	} else {
		groups, err = h.db.ListDeviceGroups()
	}
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if groups == nil {
		groups = []*database.DeviceGroup{}
	}
	c.JSON(200, gin.H{"groups": groups})
}

// CreateGroup 创建分组
func (h *Handler) CreateGroup(c *gin.Context) {
	var req struct {
		GroupID       string `json:"group_id" binding:"required"`
		Name          string `json:"name" binding:"required"`
		Description   string `json:"description"`
		ProductID     string `json:"product_id" binding:"required"`
		TargetVersion string `json:"target_version"`
		AutoUpgrade   bool   `json:"auto_upgrade"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	g := &database.DeviceGroup{
		GroupID:       req.GroupID,
		Name:          req.Name,
		Description:   req.Description,
		ProductID:     req.ProductID,
		TargetVersion: req.TargetVersion,
		AutoUpgrade:   req.AutoUpgrade,
	}
	if err := h.db.CreateDeviceGroup(g); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "group": g})
}

// GetGroup 获取分组详情
func (h *Handler) GetGroup(c *gin.Context) {
	groupID := c.Param("group_id")
	g, err := h.db.GetDeviceGroup(groupID)
	if err != nil {
		c.JSON(404, gin.H{"error": "group not found"})
		return
	}
	c.JSON(200, g)
}

// UpdateGroup 更新分组
func (h *Handler) UpdateGroup(c *gin.Context) {
	groupID := c.Param("group_id")
	var req struct {
		Name          string `json:"name" binding:"required"`
		Description   string `json:"description"`
		TargetVersion string `json:"target_version"`
		AutoUpgrade   bool   `json:"auto_upgrade"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// 先获取现有分组以保留 product_id
	existing, err := h.db.GetDeviceGroup(groupID)
	if err != nil {
		c.JSON(404, gin.H{"error": "group not found"})
		return
	}

	existing.Name = req.Name
	existing.Description = req.Description
	existing.TargetVersion = req.TargetVersion
	existing.AutoUpgrade = req.AutoUpgrade

	if err := h.db.UpdateDeviceGroup(existing); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

// DeleteGroup 删除分组
func (h *Handler) DeleteGroup(c *gin.Context) {
	groupID := c.Param("group_id")
	if err := h.db.DeleteDeviceGroup(groupID); err != nil {
		c.JSON(404, gin.H{"error": "group not found"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

// AddDevicesToGroup 添加设备到分组
func (h *Handler) AddDevicesToGroup(c *gin.Context) {
	groupID := c.Param("group_id")
	var req struct {
		DeviceIDs []string `json:"device_ids" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := h.db.AddDevicesToGroup(groupID, req.DeviceIDs); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

// RemoveDevicesFromGroup 从分组移除设备
func (h *Handler) RemoveDevicesFromGroup(c *gin.Context) {
	groupID := c.Param("group_id")
	var req struct {
		DeviceIDs []string `json:"device_ids" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := h.db.RemoveDevicesFromGroup(groupID, req.DeviceIDs); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

// SetGroupDevices 设置分组设备（全量替换）
func (h *Handler) SetGroupDevices(c *gin.Context) {
	groupID := c.Param("group_id")
	var req struct {
		DeviceIDs []string `json:"device_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if req.DeviceIDs == nil {
		req.DeviceIDs = []string{}
	}
	if err := h.db.SetGroupDevices(groupID, req.DeviceIDs); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

// GroupBatchOperation 对分组内设备批量下发操作
func (h *Handler) GroupBatchOperation(c *gin.Context) {
	groupID := c.Param("group_id")

	var req struct {
		Operation string                 `json:"operation" binding:"required"`
		Params    map[string]interface{} `json:"params"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// 获取分组内设备
	deviceIDs, err := h.db.GetDeviceGroupMembers(groupID)
	if err != nil || len(deviceIDs) == 0 {
		c.JSON(400, gin.H{"error": "group not found or has no devices"})
		return
	}

	var cmdType string
	var priority int
	switch req.Operation {
	case "upgrade":
		cmdType = command.TypeUpgrade
		priority = command.PriorityUpgrade
	case "restart":
		cmdType = command.TypeRestart
		priority = command.PriorityRestart
	case "app_config_download":
		cmdType = command.TypeAppConfigDownload
		priority = command.PriorityAppConfigDownload
	case "collect_logs":
		cmdType = command.TypeUploadLogs
		priority = command.PriorityUploadLogs
	case "upload_databases":
		cmdType = command.TypeUploadDatabases
		priority = command.PriorityUploadDatabases
	case "upload_configs":
		cmdType = command.TypeUploadConfigs
		priority = command.PriorityUploadConfigs
	default:
		c.JSON(400, gin.H{"error": "invalid operation type"})
		return
	}

	results := make([]map[string]interface{}, 0, len(deviceIDs))
	successCount, failedCount := 0, 0

	for _, deviceID := range deviceIDs {
		result := map[string]interface{}{"device_id": deviceID}

		dev, exists := h.deviceManager.GetDevice(deviceID)
		if !exists {
			result["success"] = false
			result["error"] = "device not found"
			failedCount++
			results = append(results, result)
			continue
		}

		if req.Operation == "upgrade" {
			targetVersion, ok := req.Params["target_version"].(string)
			if !ok || targetVersion == "" {
				result["success"] = false
				result["error"] = "target_version is required for upgrade"
				failedCount++
				results = append(results, result)
				continue
			}
			productID := dev.ProductID
			binPath := h.storageManager.GetProductFilePath(productID, targetVersion, "app.bin")
			if !h.storageManager.FileExists(binPath) {
				result["success"] = false
				result["error"] = "target version not found"
				failedCount++
				results = append(results, result)
				continue
			}
			if req.Params == nil {
				req.Params = make(map[string]interface{})
			}
			req.Params["product_id"] = productID
		}

		cmd, err := h.commandQueue.AddCommand(deviceID, cmdType, req.Params, priority)
		if err != nil {
			result["success"] = false
			result["error"] = err.Error()
			failedCount++
		} else {
			result["success"] = true
			result["command_id"] = cmd.ID
			successCount++
		}
		results = append(results, result)
	}

	c.JSON(200, gin.H{
		"success":       true,
		"group_id":      groupID,
		"total":         len(deviceIDs),
		"success_count": successCount,
		"failed_count":  failedCount,
		"results":       results,
		"message":       fmt.Sprintf("批量操作完成：成功 %d 个，失败 %d 个", successCount, failedCount),
	})
}

// UploadPackage handles package upload for product version
// Route: POST /api/products/:product_id/upload-package?version=xxx&release_notes=xxx
func (h *Handler) UploadPackage(c *gin.Context) {
	productID := c.Param("product_id")
	version := c.Query("version")
	releaseNotes := c.Query("release_notes")

	if productID == "" || version == "" {
		c.JSON(400, gin.H{"error": "product_id and version are required"})
		return
	}

	// 检查产品是否存在
	if _, err := h.db.GetProduct(productID); err != nil {
		if err == sql.ErrNoRows {
			c.JSON(404, gin.H{"error": "product not found"})
		} else {
			c.JSON(500, gin.H{"error": fmt.Sprintf("failed to get product: %v", err)})
		}
		return
	}

	contentType := c.GetHeader("Content-Type")
	var packageReader io.Reader = c.Request.Body

	if strings.Contains(contentType, "multipart/form-data") {
		file, _, err := c.Request.FormFile("file")
		if err != nil {
			c.JSON(400, gin.H{"error": fmt.Sprintf("failed to get file from form: %v", err)})
			return
		}
		packageReader = file
		
		// 如果是 multipart/form-data，尝试从表单中获取 release_notes
		if formReleaseNotes := c.PostForm("release_notes"); formReleaseNotes != "" {
			releaseNotes = formReleaseNotes
		}
	}

	packagePath, checksum, err := h.storageManager.SavePackage(packageReader, productID, version)
	if err != nil {
		c.JSON(400, gin.H{"error": fmt.Sprintf("failed to save package: %v", err)})
		return
	}

	fileInfo, err := h.storageManager.GetFileInfo(packagePath)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to get package info: %v", err)})
		return
	}

	// 创建或更新数据库中的版本记录
	existingVersion, err := h.db.GetProductVersion(productID, version)
	if err != nil && err != sql.ErrNoRows {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to check existing version: %v", err)})
		return
	}

	if existingVersion != nil {
		// 版本已存在，删除旧版本记录
		if err := h.db.DeleteProductVersion(productID, version); err != nil {
			log.Printf("Warning: failed to delete existing version: %v", err)
		}
	}

	// 创建新的版本记录
	productVersion := &database.ProductVersion{
		ProductID:    productID,
		Version:      version,
		FilePath:     packagePath,
		FileSize:     fileInfo.Size,
		Checksum:     checksum,
		ReleaseNotes: releaseNotes,
	}

	if err := h.db.CreateProductVersion(productVersion); err != nil {
		// 如果数据库创建失败，删除已上传的文件
		h.storageManager.DeleteProductVersionDir(productID, version)
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to create product version: %v", err)})
		return
	}

	log.Printf("Package uploaded: product=%s, version=%s, size=%d, checksum=%s",
		productID, version, fileInfo.Size, checksum)

	c.JSON(200, gin.H{
		"success":      true,
		"product_id":   productID,
		"version":      version,
		"package_path": packagePath,
		"checksum":     checksum,
		"size":         fileInfo.Size,
	})
}

// DownloadPackage handles package download for product version
// Route: GET /api/download/package?product_id=xxx&version=xxx
func (h *Handler) DownloadPackage(c *gin.Context) {
	productID := c.Query("product_id")
	version := c.Query("version")

	if productID == "" || version == "" {
		c.JSON(400, gin.H{"error": "product_id and version are required"})
		return
	}

	packagePath := h.storageManager.GetPackagePath(productID, version)
	if !h.storageManager.FileExists(packagePath) {
		c.JSON(404, gin.H{"error": "package not found"})
		return
	}

	checksum, err := h.storageManager.CalculateChecksum(packagePath)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to calculate checksum: %v", err)})
		return
	}

	fileInfo, err := h.storageManager.GetFileInfo(packagePath)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to get file info: %v", err)})
		return
	}

	c.Header("Content-Type", "application/gzip")
	c.Header("Content-Length", fmt.Sprintf("%d", fileInfo.Size))
	c.Header("X-Checksum-SHA256", checksum)
	c.FileAttachment(packagePath, "upgrade.tar.gz")
}

// UploadDevicePackage handles package upload from device
// Route: POST /api/device/uploads/package?device_id=xxx
func (h *Handler) UploadDevicePackage(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		c.JSON(400, gin.H{"error": "device_id is required"})
		return
	}

	timestamp := time.Now().Format("2006-01-02-150405")

	uploadsDir := h.storageManager.GetDeviceUploadsDir(deviceID, "package")
	timestampDir := filepath.Join(uploadsDir, timestamp)

	if err := os.MkdirAll(timestampDir, 0755); err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to create upload directory: %v", err)})
		return
	}

	packagePath := filepath.Join(timestampDir, "upgrade.tar.gz")
	outFile, err := os.Create(packagePath)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to create package file: %v", err)})
		return
	}

	written, err := io.Copy(outFile, c.Request.Body)
	outFile.Close()
	if err != nil {
		os.Remove(packagePath)
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to save package: %v", err)})
		return
	}

	checksum, err := h.storageManager.CalculateChecksum(packagePath)
	if err != nil {
		os.Remove(packagePath)
		c.JSON(500, gin.H{"error": fmt.Sprintf("failed to calculate checksum: %v", err)})
		return
	}

	checksumPath := filepath.Join(timestampDir, "upgrade.tar.gz.sha256")
	checksumContent := fmt.Sprintf("%s  upgrade.tar.gz", checksum)
	if err := os.WriteFile(checksumPath, []byte(checksumContent), 0644); err != nil {
		log.Printf("Warning: failed to write checksum file: %v", err)
	}

	log.Printf("Device package uploaded: device=%s, size=%d, checksum=%s",
		deviceID, written, checksum)

	c.JSON(200, gin.H{
		"success":      true,
		"device_id":    deviceID,
		"timestamp":    timestamp,
		"package_size": written,
		"checksum":     checksum,
		"upload_dir":   filepath.Join("uploads", "package", timestamp),
	})
}
