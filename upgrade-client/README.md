# 升级客户端

基于 A/B 双分区策略的应用升级管理客户端，专为 ARM32 平台和 Buildroot 系统设计。

## 功能特性

- A/B 双分区管理
- 通过心跳命令触发升级（服务器控制）
- 文件完整性校验（SHA256）
- 自动回滚机制
- 心跳保持在线状态
- 远程命令执行
- 配置文件管理

## 目录结构

```
upgrade-client/
├── cmd/
│   └── client/
│       └── main.go              # 客户端入口
├── internal/
│   ├── client/                  # 客户端逻辑
│   │   └── client.go
│   ├── partition/               # 分区管理
│   │   ├── manager.go
│   │   └── types.go
│   └── config/                  # 配置管理
│       └── config.go
├── data/                        # 数据目录
│   ├── partition_a/             # A 分区
│   ├── partition_b/             # B 分区
│   └── partition.json           # 分区元数据
├── client_config.toml           # 客户端配置
├── go.mod
└── README.md
```

## 快速开始

### 1. 初始化

首次使用时，运行初始化脚本创建必要的目录和配置文件：

```bash
make init
```

或直接运行脚本：

```bash
bash scripts/init.sh
```

初始化脚本会：
- 创建 `data/partition_a`、`data/partition_b`、`logs` 目录
- 生成默认的 `client_config.toml` 配置文件（包含随机设备 ID）
- 创建空的日志文件 `logs/client.log`

### 2. 配置

编辑 `client_config.toml` 修改配置：

```toml
[client]
server_url = "http://localhost:8080"  # 服务器地址
product_id = "test"                    # 产品 ID
device_id = "f8b56de228bbee16"        # 设备 ID（自动生成）
device_name = "测试设备"               # 设备名称

[logging]
level = "info"
output = "stdout"
log_file = "./logs/client.log"        # 日志文件路径
```

### 3. 编译

## 编译

### 本地编译

```bash
go build -o upgrade-client cmd/client/main.go
```

### ARM32 交叉编译

```bash
GOOS=linux GOARCH=arm GOARM=7 go build -o upgrade-client cmd/client/main.go
```

### 静态编译（无依赖）

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -ldflags="-s -w" -o upgrade-client cmd/client/main.go
```

## 配置

编辑 `client_config.toml` 文件：

```toml
[client]
server_url = "http://192.168.1.100:8080"  # 服务器地址
product_id = "product-a"                   # 产品 ID
device_id = "device-001"                   # 设备 ID
device_name = "测试设备 001"                # 设备名称
# 注意：不再需要 check_interval，升级由服务器通过心跳命令触发

[heartbeat]
enabled = true                             # 是否启用心跳
interval = 60                              # 心跳间隔（秒）
timeout = 10                               # 心跳超时（秒）
retry_count = 3                            # 失败重试次数
retry_interval = 5                         # 重试间隔（秒）

[storage]
data_dir = "./data"                        # 数据目录
max_rollback = 3                           # 最大回滚次数
upgrade_history_limit = 10                 # 保留的升级历史记录数量
```

## 运行

```bash
./upgrade-client -config client_config.toml
```

## 工作流程

1. 启动时向服务器注册设备信息
2. 定期发送心跳保持在线状态
3. 心跳响应中接收服务器命令
4. 收到升级命令时下载新版本到非活动分区
5. 验证文件完整性
6. 切换分区
7. 重启应用程序使用新版本
8. 启动失败时自动回滚

## 升级触发机制

升级不再由客户端定期检查触发，而是由服务器通过心跳响应下发升级命令：

```json
{
  "success": true,
  "commands": [
    {
      "id": "cmd-001",
      "type": "upgrade",
      "target_version": "1.0.1",
      "priority": 1
    }
  ]
}
```

客户端收到升级命令后：
1. 检查 `target_version` 参数
2. 与当前版本比较
3. 如果版本不同，执行升级流程
4. 升级完成后回报执行结果

## 支持的命令

客户端通过心跳接收服务器命令：

- `upgrade` - 升级到指定版本（需要 `target_version` 参数）
- `restart` - 重启应用
- `config_download` - 下载应用配置
- `config_upload` - 上传应用配置
- `db_upload` - 上传数据库
- `collect_logs` - 收集日志

### 升级命令示例

```json
{
  "id": "cmd-001",
  "type": "upgrade",
  "target_version": "1.0.1"
}
```

## 系统要求

- ARM32 架构（ARMv7）
- Linux 内核 3.x+
- 磁盘空间 > 100MB
- 内存 > 32MB
- 网络连接

## 许可证

MIT License
