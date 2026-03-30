package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"upgrade-client/internal/client"
	"upgrade-client/internal/config"
)

func main() {
	configPath := flag.String("config", "client_config.toml", "配置文件路径")
	configOnly := flag.Bool("config-only", false, "仅验证配置后退出")
	flag.Parse()

	// 加载配置
	cfg, err := config.LoadClientConfig(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 仅验证配置模式
	if *configOnly {
		log.Println("配置验证通过")
		return
	}

	// 创建升级客户端
	upgradeClient, err := client.NewClient(cfg)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	// 启动客户端
	if err := upgradeClient.Start(); err != nil {
		log.Fatalf("启动客户端失败: %v", err)
	}

	log.Println("升级客户端已启动")

	// 等待退出信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("正在关闭客户端...")
	upgradeClient.Stop()
	time.Sleep(time.Second)
	log.Println("客户端已关闭")
}
