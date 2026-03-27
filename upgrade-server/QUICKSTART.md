# 快速入门指南

本指南将帮助你快速搭建和运行升级管理服务器。

## 前置要求

- Go 1.21 或更高版本
- Linux 操作系统
- 基本的命令行操作知识

## 步骤 1: 初始化项目

```bash
cd upgrade-server

# 下载依赖
make deps

# 初始化数据目录
make init
```

## 步骤 2: 配置服务器

编辑 `config.toml` 文件：

```toml
[server]
port = 8080
host = "0.0.0.0"

[storage]
data_dir = "./data"

[security]
upload_token = "your-secret-token-here"  # 修改为随机字符串

[[products]]
id = "product-a"
name = "产品 A"
version = "1.0.0"
enabled = true
auto_upgrade = true

[[device_groups]]
group_id = "stable"
name = "稳定组"
product_id = "product-a"
target_version = "1.0.0"
auto_upgrade = true
devices = []
```

## 步骤 3: 创建产品版本

使用脚本创建示例产品：

```bash
./scripts/create-product.sh product-a 1.0.0
```

或手动创建：

```bash
mkdir -p data/products/product-a/1.0.0
echo "Example app binary" > data/products/product-a/1.0.0/app.bin
echo "Example app database" > data/products/product-a/1.0.0/app.db
```

## 步骤 4: 启动服务器

### 方式 1: 直接运行

```bash
make run
```

### 方式 2: 编译后运行

```bash
make build
./bin/upgrade-server -config config.toml
```

服务器将在 `http://localhost:8080` 启动。

## 步骤 5: 测试 API

### 健康检查

```bash
curl http://localhost:8080/health
```

### 获取产品列表

```bash
curl http://localhost:8080/api/products
```

### 运行完整测试

```bash
./scripts/test-api.sh
```

## 步骤 6: 模拟设备注册

```bash
curl -X POST http://localhost:8080/api/device/register \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "device-001",
    "product_id": "product-a",
    "device_name": "测试设备",
    "current_version": "1.0.0",
    "current_partition": "A",
    "hardware_info": {"cpu": "ARM Cortex-A7"},
    "os_info": {"name": "Buildroot"},
    "network_info": {"ip_address": "192.168.1.100"},
    "upgrade_history": [],
    "boot_time": "2026-03-27T08:00:00Z",
    "timestamp": "2026-03-27T08:00:05Z"
  }'
```

## 步骤 7: 模拟心跳

```bash
curl -X POST http://localhost:8080/api/heartbeat \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "device-001",
    "product_id": "product-a",
    "current_version": "1.0.0",
    "current_partition": "A",
    "status": "running",
    "uptime": 3600,
    "ip_address": "192.168.1.100",
    "timestamp": "2026-03-27T10:00:00Z"
  }'
```

## 常见问题

### 1. 端口被占用

修改 `config.toml` 中的 `server.port` 为其他端口。

### 2. 权限不足

确保数据目录有写权限：

```bash
chmod -R 755 data/
```

### 3. 找不到产品

检查产品文件是否存在：

```bash
ls -la data/products/product-a/1.0.0/
```

## 下一步

- 阅读 [完整配置文档](../docs/CONFIG.md)
- 查看 [API 文档](../docs/SERVER_API.md)
- 了解 [架构设计](../docs/ARCHITECTURE.md)
- 配置客户端连接服务器

## 生产部署建议

1. 使用 HTTPS 加密传输
2. 配置防火墙规则
3. 设置强随机的 upload_token
4. 定期备份数据目录
5. 配置日志轮转
6. 监控服务器状态
7. 使用 systemd 管理服务

## 获取帮助

如有问题，请查看：
- [架构文档](../docs/ARCHITECTURE.md)
- [配置文档](../docs/CONFIG.md)
- [API 文档](../docs/SERVER_API.md)
