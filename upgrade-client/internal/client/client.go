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
	// 发送注册信息
	if err := c.register(); err != nil {
		log.Printf("注册失败: %v", err)
	}

	// 启动心跳
	if c.config.Heartbeat.Enabled {
		c.heartbeatTicker = time.NewTicker(time.Duration(c.config.Heartbeat.Interval) * time.Second)
		go c.heartbeatLoop()
	}

	// 启动版本检查
	c.checkTicker = time.NewTicker(time.Duration(c.config.Client.CheckInterval) * time.Second)
	go c.checkUpdateLoop()

	return nil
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
	return nil
}

// heartbeatLoop 心跳循环
func (c *Client) heartbeatLoop() {
	for {
		select {
		case <-c.heartbeatTicker.C:
			if err := c.sendHeartbeat(); err != nil {
				log.Printf("心跳发送失败: %v", err)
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
		go c.executeCommands(heartbeatResp.Commands)
	}

	log.Println("心跳发送成功")
	return nil
}

// checkUpdateLoop 检查更新循环
func (c *Client) checkUpdateLoop() {
	for {
		select {
		case <-c.checkTicker.C:
			if err := c.checkUpdate(); err != nil {
				log.Printf("检查更新失败: %v", err)
			}
		case <-c.stopChan:
			return
		}
	}
}

// checkUpdate 检查更新
func (c *Client) checkUpdate() error {
	url := fmt.Sprintf("%s/api/version?product_id=%s",
		c.config.Client.ServerURL, c.config.Client.ProductID)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("查询版本失败: %s", string(body))
	}

	var versionInfo struct {
		ProductID string `json:"product_id"`
		Version   string `json:"version"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&versionInfo); err != nil {
		return err
	}

	// 比较版本
	metadata := c.partitionMgr.GetMetadata()
	currentPartition := metadata.CurrentPartition
	var currentVersion string
	if currentPartition == partition.PartitionA {
		currentVersion = metadata.PartitionA.Version
	} else {
		currentVersion = metadata.PartitionB.Version
	}

	log.Printf("检查版本: %s (当前: %s)", versionInfo.Version, currentVersion)

	if versionInfo.Version != currentVersion {
		log.Printf("发现新版本: %s (当前: %s)", versionInfo.Version, currentVersion)
		// 执行升级
		go c.performUpgrade(versionInfo.Version)
	}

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

	// 下载 app_config.toml
	configPath := filepath.Join(partitionPath, "app_config.toml")
	if err := c.downloadFile(
		fmt.Sprintf("%s/api/download/config?device_id=%s",
			c.config.Client.ServerURL, c.config.Client.DeviceID),
		configPath,
	); err != nil {
		log.Printf("下载配置文件失败（可选）: %v", err)
	} else {
		checksum, _ = c.partitionMgr.CalculateChecksum(configPath)
		checksums["app_config.toml"] = checksum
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
			continue
		}

		cmdID, _ := cmd["id"].(string)

		log.Printf("执行命令: %s (ID: %s)", cmdType, cmdID)

		var err error
		switch cmdType {
		case "upgrade":
			// 触发升级检查
			err = c.checkUpdate()
		case "restart":
			log.Println("收到重启命令，请手动重启应用")
		case "config_download":
			err = c.downloadAppConfig()
		default:
			log.Printf("未知命令类型: %s", cmdType)
		}

		// 回报命令执行结果
		status := "success"
		message := "命令执行成功"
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
