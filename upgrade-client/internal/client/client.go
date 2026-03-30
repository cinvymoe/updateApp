package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"upgrade-client/internal/config"
	"upgrade-client/internal/partition"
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
}

// NewClient 创建升级客户端
func NewClient(cfg *config.ClientConfig) (*Client, error) {
	// 创建分区管理器
	partitionMgr, err := partition.NewManager(cfg.Storage.DataDir, cfg.Storage.MaxRollback)
	if err != nil {
		return nil, fmt.Errorf("创建分区管理器失败: %w", err)
	}

	return &Client{
		config:       cfg,
		partitionMgr: partitionMgr,
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.Heartbeat.Timeout) * time.Second,
		},
		stopChan: make(chan struct{}),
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
			
		case "config_download":
			err = c.downloadAppConfig()
			if err == nil {
				message = "配置文件下载成功"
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

// downloadAppConfig 下载应用配置
func (c *Client) downloadAppConfig() error {
	currentPartition := c.partitionMgr.GetCurrentPartition()
	partitionPath := c.partitionMgr.GetPartitionPath(currentPartition)
	configPath := filepath.Join(partitionPath, "app_config.toml")

	url := fmt.Sprintf("%s/api/download/config?device_id=%s",
		c.config.Client.ServerURL, c.config.Client.DeviceID)

	return c.downloadFile(url, configPath)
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
