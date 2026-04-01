package client

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"upgrade-client/internal/config"
	"upgrade-client/internal/download"
	"upgrade-client/internal/partition"
	"upgrade-client/internal/upload"
)

// getOutboundIP gets the outbound IP address of the local machine
func getOutboundIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return ""
	}
	defer conn.Close()
	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String()
}

// Client 升级客户端
type Client struct {
	config          *config.ClientConfig
	partitionMgr    *partition.Manager
	httpClient      *http.Client
	stopChan        chan struct{}
	heartbeatTicker *time.Ticker
	checkTicker     *time.Ticker
	registered      bool
	uploadManager   *upload.FileUploadManager
	downloadManager *download.ConfigDownloadManager
}

// NewClient 创建升级客户端
func NewClient(cfg *config.ClientConfig) (*Client, error) {
	// 创建分区管理器
	partitionMgr, err := partition.NewManager(cfg.Storage.DataDir, cfg.Storage.MaxRollback)
	if err != nil {
		return nil, fmt.Errorf("创建分区管理器失败: %w", err)
	}

	httpClient := &http.Client{
		Timeout: time.Duration(cfg.Heartbeat.Timeout) * time.Second,
	}

	return &Client{
		config:          cfg,
		partitionMgr:    partitionMgr,
		httpClient:      httpClient,
		stopChan:        make(chan struct{}),
		uploadManager:   upload.NewFileUploadManager(cfg, httpClient),
		downloadManager: download.NewConfigDownloadManager(cfg, httpClient),
	}, nil
}

// Start 启动客户端
func (c *Client) Start() error {
	// 尝试注册
	if err := c.register(); err != nil {
		log.Printf("初始注册失败: %v，将在后台重试", err)
		c.registered = false
		// 启动注册重试循环
		go c.registerRetryLoop()
	} else {
		c.registered = true
		// 注册成功后启动心跳
		c.startHeartbeat()
	}

	return nil
}

// startHeartbeat 启动心跳
func (c *Client) startHeartbeat() {
	if !c.config.Heartbeat.Enabled {
		return
	}

	if c.heartbeatTicker != nil {
		// 心跳已经在运行
		return
	}

	c.heartbeatTicker = time.NewTicker(time.Duration(c.config.Heartbeat.Interval) * time.Second)
	go c.heartbeatLoop()
	log.Println("心跳已启动，等待服务器命令触发升级")
}

// Stop 停止客户端
func (c *Client) Stop() {
	close(c.stopChan)
	if c.heartbeatTicker != nil {
		c.heartbeatTicker.Stop()
	}
	if c.checkTicker != nil {
		c.checkTicker.Stop()
	}
}

// register 设备注册
func (c *Client) register() error {
	url := fmt.Sprintf("%s/api/device/register", c.config.Client.ServerURL)

	metadata := c.partitionMgr.GetMetadata()
	currentPartition := metadata.CurrentPartition
	var currentVersion string
	if currentPartition == partition.PartitionA {
		currentVersion = metadata.PartitionA.Version
	} else {
		currentVersion = metadata.PartitionB.Version
	}

	reqBody := map[string]interface{}{
		"device_id":         c.config.Client.DeviceID,
		"product_id":        c.config.Client.ProductID,
		"device_name":       c.config.Client.DeviceName,
		"current_version":   currentVersion,
		"current_partition": currentPartition,
		"boot_time":         time.Now().Format(time.RFC3339),
		"network_info": map[string]interface{}{
			"ip_address": getOutboundIP(),
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("注册失败: %s", string(body))
	}

	log.Println("设备注册成功")
	c.registered = true
	return nil
}

// registerRetryLoop 注册重试循环
func (c *Client) registerRetryLoop() {
	retryInterval := time.Duration(c.config.Heartbeat.RetryInterval) * time.Second
	maxRetries := c.config.Heartbeat.RetryCount

	// 如果配置的重试次数为0，则无限重试
	if maxRetries == 0 {
		maxRetries = -1 // -1 表示无限重试
	}

	retryCount := 0
	ticker := time.NewTicker(retryInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if c.registered {
				log.Println("设备已注册，停止重试")
				return
			}

			retryCount++
			if maxRetries > 0 && retryCount > maxRetries {
				log.Printf("注册重试已达到最大次数 %d，停止重试", maxRetries)
				return
			}

			log.Printf("尝试重新注册 (第 %d 次)...", retryCount)
			if err := c.register(); err != nil {
				log.Printf("注册失败: %v", err)
			} else {
				log.Println("注册重试成功，启动心跳")
				// 注册成功后启动心跳
				c.startHeartbeat()
				return
			}

		case <-c.stopChan:
			log.Println("客户端停止，终止注册重试")
			return
		}
	}
}

// heartbeatLoop 心跳循环
func (c *Client) heartbeatLoop() {
	failureCount := 0
	maxFailures := c.config.Heartbeat.RetryCount

	for {
		select {
		case <-c.heartbeatTicker.C:
			// 检查是否已注册
			if !c.registered {
				log.Println("设备未注册，跳过心跳")
				continue
			}

			if err := c.sendHeartbeat(); err != nil {
				failureCount++
				log.Printf("心跳发送失败 (%d/%d): %v", failureCount, maxFailures, err)

				// 如果连续失败次数达到阈值，停止心跳并尝试重新注册
				if failureCount >= maxFailures {
					log.Println("心跳连续失败，停止心跳并尝试重新注册...")
					c.registered = false

					// 停止当前心跳
					if c.heartbeatTicker != nil {
						c.heartbeatTicker.Stop()
						c.heartbeatTicker = nil
					}

					// 启动注册重试循环
					go c.registerRetryLoop()
					return
				}
			} else {
				failureCount = 0 // 心跳成功，重置失败计数
			}
		case <-c.stopChan:
			return
		}
	}
}

// sendHeartbeat 发送心跳
func (c *Client) sendHeartbeat() error {
	url := fmt.Sprintf("%s/api/heartbeat", c.config.Client.ServerURL)

	metadata := c.partitionMgr.GetMetadata()
	currentPartition := metadata.CurrentPartition
	var currentVersion string
	if currentPartition == partition.PartitionA {
		currentVersion = metadata.PartitionA.Version
	} else {
		currentVersion = metadata.PartitionB.Version
	}

	reqBody := map[string]interface{}{
		"device_id":         c.config.Client.DeviceID,
		"product_id":        c.config.Client.ProductID,
		"current_version":   currentVersion,
		"current_partition": currentPartition,
		"status":            "running",
		"timestamp":         time.Now().Format(time.RFC3339),
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("心跳失败: %s", string(body))
	}

	// 解析响应
	var heartbeatResp struct {
		Success  bool                     `json:"success"`
		Commands []map[string]interface{} `json:"commands"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&heartbeatResp); err != nil {
		return err
	}

	// 处理服务器命令
	if len(heartbeatResp.Commands) > 0 {
		log.Printf("收到 %d 个服务器命令", len(heartbeatResp.Commands))
		go c.executeCommands(heartbeatResp.Commands)
	}

	log.Println("心跳发送成功")
	return nil
}

// performUpgrade 执行升级
func (c *Client) performUpgrade(version string) error {
	log.Printf("开始升级到版本: %s", version)

	// 获取非活动分区
	inactivePartition := c.partitionMgr.GetInactivePartition()
	partitionPath := c.partitionMgr.GetPartitionPath(inactivePartition)

	// 确保分区目录存在
	if err := os.MkdirAll(partitionPath, 0755); err != nil {
		return fmt.Errorf("创建分区目录失败: %w", err)
	}

	// 下载文件
	checksums := make(map[string]string)

	// 下载 app.bin
	binPath := filepath.Join(partitionPath, "app.bin")
	if err := c.downloadFile(
		fmt.Sprintf("%s/api/download/bin?product_id=%s&version=%s",
			c.config.Client.ServerURL, c.config.Client.ProductID, version),
		binPath,
	); err != nil {
		return fmt.Errorf("下载 app.bin 失败: %w", err)
	}
	checksum, _ := c.partitionMgr.CalculateChecksum(binPath)
	checksums["app.bin"] = checksum

	// 下载 app.db
	dbPath := filepath.Join(partitionPath, "app.db")
	if err := c.downloadFile(
		fmt.Sprintf("%s/api/download/db?product_id=%s&version=%s",
			c.config.Client.ServerURL, c.config.Client.ProductID, version),
		dbPath,
	); err != nil {
		return fmt.Errorf("下载 app.db 失败: %w", err)
	}
	checksum, _ = c.partitionMgr.CalculateChecksum(dbPath)
	checksums["app.db"] = checksum

	// 下载 app_config.toml（优先从产品版本下载）
	configPath := filepath.Join(partitionPath, "app_config.toml")

	// 先尝试从产品版本下载配置模板
	configURL := fmt.Sprintf("%s/api/download/config?product_id=%s&version=%s&type=app_config",
		c.config.Client.ServerURL, c.config.Client.ProductID, version)

	if err := c.downloadFile(configURL, configPath); err != nil {
		// 如果产品版本没有配置，尝试从设备目录下载
		configURL = fmt.Sprintf("%s/api/download/config?device_id=%s&type=app_config",
			c.config.Client.ServerURL, c.config.Client.DeviceID)

		if err := c.downloadFile(configURL, configPath); err != nil {
			log.Printf("下载配置文件失败（可选）: %v", err)
		} else {
			checksum, _ = c.partitionMgr.CalculateChecksum(configPath)
			checksums["app_config.toml"] = checksum
			log.Println("已下载设备专属配置文件")
		}
	} else {
		checksum, _ = c.partitionMgr.CalculateChecksum(configPath)
		checksums["app_config.toml"] = checksum
		log.Printf("已下载产品版本 %s 的配置文件", version)
	}

	// 更新分区信息
	if err := c.partitionMgr.UpdatePartitionInfo(inactivePartition, version, checksums); err != nil {
		return fmt.Errorf("更新分区信息失败: %w", err)
	}

	// 切换分区
	if err := c.partitionMgr.SwitchPartition(inactivePartition); err != nil {
		return fmt.Errorf("切换分区失败: %w", err)
	}

	log.Printf("升级完成，已切换到分区 %s", inactivePartition)
	log.Println("请重启应用程序以使用新版本")

	return nil
}

// downloadFile 下载文件
func (c *Client) downloadFile(url, destPath string) error {
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("下载失败: %s", string(body))
	}

	out, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

// executeCommands 执行服务器命令
func (c *Client) executeCommands(commands []map[string]interface{}) {
	for _, cmd := range commands {
		cmdType, ok := cmd["type"].(string)
		if !ok {
			log.Println("命令缺少 type 字段")
			continue
		}

		cmdID, _ := cmd["id"].(string)

		log.Printf("执行命令: %s (ID: %s)", cmdType, cmdID)

		var err error
		var message string

		switch cmdType {
		case "upgrade":
			// 从命令参数中获取目标版本
			var targetVersion string
			if cmd["params"] != nil {
				if params, ok := cmd["params"].(map[string]interface{}); ok {
					if tv, ok := params["target_version"].(string); ok {
						targetVersion = tv
					}
				}
			}

			if targetVersion == "" {
				err = fmt.Errorf("升级命令缺少 target_version 参数")
				log.Printf("错误: %v", err)
			} else {
				// 获取当前版本
				metadata := c.partitionMgr.GetMetadata()
				currentPartition := metadata.CurrentPartition
				var currentVersion string
				if currentPartition == partition.PartitionA {
					currentVersion = metadata.PartitionA.Version
				} else {
					currentVersion = metadata.PartitionB.Version
				}

				log.Printf("收到升级命令: %s -> %s", currentVersion, targetVersion)

				// 检查版本是否相同
				if targetVersion == currentVersion {
					message = fmt.Sprintf("当前版本已是 %s，无需升级", currentVersion)
					log.Println(message)
				} else {
					// 执行升级
					err = c.performUpgrade(targetVersion)
					if err == nil {
						message = fmt.Sprintf("升级到版本 %s 成功", targetVersion)
					}
				}
			}

		case "restart":
			log.Println("收到重启命令，请手动重启应用")
			message = "重启命令已接收，需要手动重启应用"

		case "app_config_download":
			err = c.downloadConfig("app_config", cmd["params"])
			if err == nil {
				message = "应用配置下载成功"
			}

		case "app_config_upload", "client_config_upload":
			err = c.uploadManager.UploadConfigs()
			if err == nil {
				message = "配置文件上传成功"
			}

		case "upload_logs":
			err = c.uploadManager.UploadLogs()
			if err == nil {
				message = "日志文件上传成功"
			}

		case "collect_db", "db_upload":
			var dbContent string
			dbContent, err = c.collectDbs()
			if err == nil {
				message = "数据库收集成功"
				log.Printf("已收集数据库，长度: %d 字节", len(dbContent))
			}

		case "upload_databases":
			err = c.uploadManager.UploadDatabases()
			if err == nil {
				message = "数据库文件上传成功"
			}

		case "upload_configs":
			err = c.uploadManager.UploadConfigs()
			if err == nil {
				message = "配置文件上传成功"
			}

		case "replace_config":
			var filename string
			if cmd["params"] != nil {
				if params, ok := cmd["params"].(map[string]interface{}); ok {
					if fn, ok := params["filename"].(string); ok {
						filename = fn
					}
				}
			}
			if filename == "" {
				err = fmt.Errorf("replace_config命令缺少filename参数")
			} else {
				// 根据 filename 在 config_files 中查找对应的完整路径
				targetPath := c.findConfigFilePath(filename)
				err = c.downloadManager.DownloadAndReplaceConfig(filename, targetPath)
				if err == nil {
					message = "配置文件替换成功"
				}
			}

		default:
			err = fmt.Errorf("未知命令类型: %s", cmdType)
			log.Printf("错误: %v", err)
		}

		// 回报命令执行结果
		status := "success"
		if message == "" {
			message = "命令执行成功"
		}
		if err != nil {
			status = "failed"
			message = err.Error()
		}

		c.ackCommand(cmdID, status, message)
	}
}

// downloadConfig 下载配置文件
func (c *Client) downloadConfig(configType string, params interface{}) error {
	// 从参数中获取下载 URL
	var downloadURL string
	if params != nil {
		if paramsMap, ok := params.(map[string]interface{}); ok {
			if url, ok := paramsMap["download_url"].(string); ok {
				downloadURL = url
			}
		}
	}

	// 如果参数中没有 URL，使用默认 URL
	if downloadURL == "" {
		downloadURL = fmt.Sprintf("/api/download/config?device_id=%s&type=%s",
			c.config.Client.DeviceID, configType)
	}

	// 确保 URL 是完整的
	if len(downloadURL) > 0 && downloadURL[0] == '/' {
		downloadURL = c.config.Client.ServerURL + downloadURL
	}

	// 从 URL 中提取实际的 type 参数，用于确定保存路径
	actualType := configType
	if parsed, err := url.Parse(downloadURL); err == nil {
		if t := parsed.Query().Get("type"); t != "" {
			actualType = t
		}
	}

	// 确定保存路径：先在 config_files 中查找，找不到再用默认逻辑
	configPath := c.findConfigFilePath(actualType)
	if configPath == "" {
		if actualType == "client_config" || strings.HasPrefix(actualType, "client_config") {
			configPath = "./client_config.toml"
		} else {
			// 默认保存到当前分区
			currentPartition := c.partitionMgr.GetCurrentPartition()
			partitionPath := c.partitionMgr.GetPartitionPath(currentPartition)
			configPath = filepath.Join(partitionPath, actualType+".toml")
		}
	}

	log.Printf("下载配置: type=%s, url=%s, path=%s", actualType, downloadURL, configPath)

	if err := c.downloadFile(downloadURL, configPath); err != nil {
		return fmt.Errorf("下载配置失败: %w", err)
	}

	log.Printf("配置文件已保存到: %s", configPath)
	return nil
}

// uploadConfig 上传配置文件
func (c *Client) uploadConfig(configType string, params interface{}) error {
	// 从参数中获取上传 URL
	var uploadURL string
	if params != nil {
		if paramsMap, ok := params.(map[string]interface{}); ok {
			if url, ok := paramsMap["upload_url"].(string); ok {
				uploadURL = url
			}
		}
	}

	// 如果参数中没有 URL，使用默认 URL
	if uploadURL == "" {
		uploadURL = fmt.Sprintf("/api/device/config/upload?device_id=%s&type=%s",
			c.config.Client.DeviceID, configType)
	}

	// 确保 URL 是完整的
	if uploadURL[0] == '/' {
		uploadURL = c.config.Client.ServerURL + uploadURL
	}

	// 确定配置文件路径
	var configPath string
	if configType == "client_config" {
		// 客户端配置
		configPath = "./client_config.toml"
	} else {
		// 应用配置从当前分区读取
		currentPartition := c.partitionMgr.GetCurrentPartition()
		partitionPath := c.partitionMgr.GetPartitionPath(currentPartition)
		configPath = filepath.Join(partitionPath, "app_config.toml")
	}

	// 检查文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return fmt.Errorf("配置文件不存在: %s", configPath)
	}

	// 读取配置文件
	configData, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	log.Printf("上传配置: type=%s, url=%s, path=%s, size=%d",
		configType, uploadURL, configPath, len(configData))

	// 上传配置
	resp, err := c.httpClient.Post(uploadURL, "application/toml", bytes.NewReader(configData))
	if err != nil {
		return fmt.Errorf("上传配置请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("服务器返回错误 (状态码 %d): %s", resp.StatusCode, string(body))
	}

	log.Printf("配置文件已成功上传到服务器")
	return nil
}

// collectLogs 收集客户端日志并上传到服务器
func (c *Client) collectLogs() (string, error) {
	// 从配置读取日志文件夹路径
	logDir := c.config.Logging.LogDir
	if logDir == "" {
		// 如果未指定 log_dir，则从 log_file 推断
		logPath := c.config.Logging.LogFile
		if logPath == "" {
			return "", fmt.Errorf("配置中未指定日志文件夹路径 (log_dir) 或日志文件路径 (log_file)")
		}
		logDir = filepath.Dir(logPath)
	}

	// 检查目录是否存在
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		return "", fmt.Errorf("日志目录不存在: %s", logDir)
	}

	// 查找目录下所有 .log 文件
	logFiles, err := filepath.Glob(filepath.Join(logDir, "*.log"))
	if err != nil {
		return "", fmt.Errorf("查找日志文件失败: %w", err)
	}

	if len(logFiles) == 0 {
		return "", fmt.Errorf("未找到任何 .log 文件在目录: %s", logDir)
	}

	log.Printf("找到 %d 个日志文件在目录: %s", len(logFiles), logDir)

	// 创建 tar.gz 压缩包
	var buf bytes.Buffer
	gzWriter := gzip.NewWriter(&buf)
	tarWriter := tar.NewWriter(gzWriter)

	var totalSize int64
	for _, logFile := range logFiles {
		// 读取文件
		file, err := os.Open(logFile)
		if err != nil {
			log.Printf("警告: 无法打开文件 %s: %v", logFile, err)
			continue
		}

		stat, err := file.Stat()
		if err != nil {
			file.Close()
			log.Printf("警告: 无法获取文件信息 %s: %v", logFile, err)
			continue
		}

		// 添加到 tar 包
		header := &tar.Header{
			Name:    filepath.Base(logFile),
			Size:    stat.Size(),
			Mode:    int64(stat.Mode()),
			ModTime: stat.ModTime(),
		}

		if err := tarWriter.WriteHeader(header); err != nil {
			file.Close()
			log.Printf("警告: 无法写入 tar header %s: %v", logFile, err)
			continue
		}

		written, err := io.Copy(tarWriter, file)
		file.Close()

		if err != nil {
			log.Printf("警告: 无法写入文件内容 %s: %v", logFile, err)
			continue
		}

		totalSize += written
		log.Printf("已添加日志文件: %s，大小: %d 字节", filepath.Base(logFile), written)
	}

	// 关闭 tar 和 gzip writer
	if err := tarWriter.Close(); err != nil {
		return "", fmt.Errorf("关闭 tar writer 失败: %w", err)
	}
	if err := gzWriter.Close(); err != nil {
		return "", fmt.Errorf("关闭 gzip writer 失败: %w", err)
	}

	compressedData := buf.Bytes()
	log.Printf("日志文件已压缩，原始大小: %d 字节，压缩后: %d 字节", totalSize, len(compressedData))

	// 上传日志到服务器
	if err := c.uploadLogs(compressedData); err != nil {
		return "", fmt.Errorf("上传日志失败: %w", err)
	}

	return fmt.Sprintf("已上传 %d 个日志文件，总大小: %d 字节，压缩后: %d 字节",
		len(logFiles), totalSize, len(compressedData)), nil
}

// uploadLogs 上传日志到服务器
func (c *Client) uploadLogs(logContent []byte) error {
	// 修正 URL 路径，匹配服务器端路由
	url := fmt.Sprintf("%s/api/device/uploads/logs?device_id=%s",
		c.config.Client.ServerURL,
		c.config.Client.DeviceID)

	// 发送压缩后的日志包
	resp, err := c.httpClient.Post(url, "application/gzip", bytes.NewReader(logContent))
	if err != nil {
		return fmt.Errorf("发送日志请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("服务器返回错误 (状态码 %d): %s", resp.StatusCode, string(body))
	}

	log.Printf("日志已成功上传到服务器，大小: %d 字节", len(logContent))
	return nil
}

// collectDbs 收集所有数据库文件
func (c *Client) collectDbs() (string, error) {
	// 从配置读取数据库文件夹路径
	dbDir := c.config.Storage.DbDir
	if dbDir == "" {
		return "", fmt.Errorf("配置中未指定数据库文件夹路径 (db_dir)")
	}

	// 检查目录是否存在
	if _, err := os.Stat(dbDir); os.IsNotExist(err) {
		return "", fmt.Errorf("数据库目录不存在: %s", dbDir)
	}

	// 查找目录下所有 .db 文件
	dbFiles, err := filepath.Glob(filepath.Join(dbDir, "*.db"))
	if err != nil {
		return "", fmt.Errorf("查找数据库文件失败: %w", err)
	}

	if len(dbFiles) == 0 {
		return "", fmt.Errorf("未找到任何 .db 文件在目录: %s", dbDir)
	}

	log.Printf("找到 %d 个数据库文件在目录: %s", len(dbFiles), dbDir)

	// 创建 tar.gz 压缩包
	var buf bytes.Buffer
	gzWriter := gzip.NewWriter(&buf)
	tarWriter := tar.NewWriter(gzWriter)

	var totalSize int64
	for _, dbFile := range dbFiles {
		// 读取文件
		file, err := os.Open(dbFile)
		if err != nil {
			log.Printf("警告: 无法打开文件 %s: %v", dbFile, err)
			continue
		}

		stat, err := file.Stat()
		if err != nil {
			file.Close()
			log.Printf("警告: 无法获取文件信息 %s: %v", dbFile, err)
			continue
		}

		// 添加到 tar 包
		header := &tar.Header{
			Name:    filepath.Base(dbFile),
			Size:    stat.Size(),
			Mode:    int64(stat.Mode()),
			ModTime: stat.ModTime(),
		}

		if err := tarWriter.WriteHeader(header); err != nil {
			file.Close()
			log.Printf("警告: 无法写入 tar header %s: %v", dbFile, err)
			continue
		}

		written, err := io.Copy(tarWriter, file)
		file.Close()

		if err != nil {
			log.Printf("警告: 无法写入文件内容 %s: %v", dbFile, err)
			continue
		}

		totalSize += written
		log.Printf("已添加数据库文件: %s，大小: %d 字节", filepath.Base(dbFile), written)
	}

	// 关闭 tar 和 gzip writer
	if err := tarWriter.Close(); err != nil {
		return "", fmt.Errorf("关闭 tar writer 失败: %w", err)
	}
	if err := gzWriter.Close(); err != nil {
		return "", fmt.Errorf("关闭 gzip writer 失败: %w", err)
	}

	compressedData := buf.Bytes()
	log.Printf("数据库文件已压缩，原始大小: %d 字节，压缩后: %d 字节", totalSize, len(compressedData))

	// 上传数据库到服务器
	if err := c.uploadDbs(compressedData); err != nil {
		return "", fmt.Errorf("上传数据库失败: %w", err)
	}

	return fmt.Sprintf("已上传 %d 个数据库文件，总大小: %d 字节，压缩后: %d 字节",
		len(dbFiles), totalSize, len(compressedData)), nil
}

// uploadDbs 上传数据库到服务器
func (c *Client) uploadDbs(dbContent []byte) error {
	// 使用服务器端路由
	url := fmt.Sprintf("%s/api/device/uploads/db?device_id=%s",
		c.config.Client.ServerURL,
		c.config.Client.DeviceID)

	// 发送压缩后的数据库包
	resp, err := c.httpClient.Post(url, "application/gzip", bytes.NewReader(dbContent))
	if err != nil {
		return fmt.Errorf("发送数据库请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("服务器返回错误 (状态码 %d): %s", resp.StatusCode, string(body))
	}

	log.Printf("数据库已成功上传到服务器，大小: %d 字节", len(dbContent))
	return nil
}

// findConfigFilePath 根据文件名在 config_files 配置中查找对应的完整路径
// 匹配规则：文件名（不含扩展名）与 config_files 中路径的文件名（不含扩展名）相同
// 如果未找到，返回空字符串（由 DownloadAndReplaceConfig 使用默认逻辑）
func (c *Client) findConfigFilePath(filename string) string {
	// 去掉扩展名用于匹配
	baseName := strings.TrimSuffix(filename, filepath.Ext(filename))

	for _, cfgPath := range c.config.Upload.ConfigFiles {
		cfgBase := filepath.Base(cfgPath)
		cfgBaseName := strings.TrimSuffix(cfgBase, filepath.Ext(cfgBase))
		if cfgBaseName == baseName || cfgBase == filename {
			log.Printf("找到配置文件路径: %s -> %s", filename, cfgPath)
			return cfgPath
		}
	}

	log.Printf("未在 config_files 中找到 %s 的路径，将使用默认路径", filename)
	return ""
}

// ackCommand 回报命令执行结果
func (c *Client) ackCommand(commandID, status, message string) {
	url := fmt.Sprintf("%s/api/command/ack", c.config.Client.ServerURL)

	reqBody := map[string]interface{}{
		"device_id":   c.config.Client.DeviceID,
		"command_id":  commandID,
		"status":      status,
		"message":     message,
		"executed_at": time.Now().Format(time.RFC3339),
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		log.Printf("序列化命令确认失败: %v", err)
		return
	}

	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		log.Printf("发送命令确认失败: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("命令确认失败: %s", string(body))
	}
}
