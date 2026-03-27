# 系统架构文档

## 概述

这是一个基于 A/B 双分区策略的应用升级管理系统，专为 ARM32 平台和 Buildroot 系统设计。系统采用 Go 语言实现，具有资源占用小、可靠性高的特点。

## 核心设计理念

### 1. 客户端-服务器架构

系统分为两个部分：

**服务器端**：
- 存储应用程序文件（app.bin）和配置文件（config.toml）
- 提供版本查询和文件下载接口
- 不负责分区管理

**客户端**：
- 维护本地 A/B 双分区
- 定期检查服务器版本
- 下载新版本并进行 A/B 分区切换
- 管理启动和回滚
- 定期发送心跳保持在线状态
- 上报设备信息和版本信息

```
┌─────────────────────────────────────┐
│         升级管理服务器               │
│                                     │
│  ┌─────────────────────────────┐   │
│  │   config.toml (配置文件)    │   │
│  └─────────────────────────────┘   │
└─────────────────────────────────────┘
                 │
                 │ HTTP API
                 ▼
┌─────────────────────────────────────┐
│         升级客户端                   │
│                                     │
│  ┌──────────┐      ┌──────────┐   │
│  │ 分区 A   │      │ 分区 B   │   │
│  │ (活动)   │      │ (就绪)   │   │
│  │          │      │          │   │
│  │ v1.0.0   │      │ v1.0.1   │   │
│  └──────────┘      └──────────┘   │
│                                     │
│  ┌─────────────────────────────┐   │
│  │   partition.json (元数据)   │   │
│  └─────────────────────────────┘   │
│                                     │
│  ┌─────────────────────────────┐   │
│  │   boot.sh (启动脚本)        │   │
│  └─────────────────────────────┘   │
└─────────────────────────────────────┘
```

### 2. 升级流程

```
┌─────────┐     查询版本      ┌──────────┐
│ 客户端  │─────────────────▶│ 服务器   │
└─────────┘                   └──────────┘
     │                             │
     │◀────────────────────────────┘
     │        返回版本信息
     │
     │        比较版本
     │        (客户端本地)
     │
     │        下载 app.bin
     │─────────────────────────────▶
     │◀─────────────────────────────
     │
     │        下载 config.toml
     │─────────────────────────────▶
     │◀─────────────────────────────
     │
     │        保存到非活动分区
     │        (客户端本地)
     │
     │        验证文件完整性
     │        (客户端本地)
     │
     │        切换分区
     │        (客户端本地)
     │
     │        重启应用
     │        (客户端本地)
     │
     │        确认启动
     │        (客户端本地)
     │
     │        发送心跳（上报新版本）
     │─────────────────────────────▶
     │◀─────────────────────────────
     │        确认收到
```

### 3. 心跳流程

```
┌─────────┐                          ┌──────────┐
│ 客户端  │                          │ 服务器   │
└─────────┘                          └──────────┘
     │                                     │
     │        定期心跳（每 60 秒）          │
     │─────────────────────────────────▶│
     │        POST /api/heartbeat         │
     │        {                           │
     │          device_id,                │
     │          product_id,               │
     │          version,                  │
     │          status,                   │
     │          ...                       │
     │        }                           │
     │                                     │
     │◀─────────────────────────────────│
     │        返回确认 + 可选命令          │
     │        {                           │
     │          success: true,            │
     │          commands: [...]           │
     │        }                           │
     │                                     │
     │        执行服务器下发的命令          │
     │        (如有)                       │
     │                                     │
```

### 3. 回滚机制

如果新版本启动失败，系统自动回滚到旧版本：

```
启动 B 分区
    │
    ├─ 成功 ──▶ 确认启动 ──▶ B 成为活动分区 ──▶ 发送心跳上报
    │
    └─ 失败 ──▶ 自动回滚 ──▶ 切回 A 分区 ──▶ 重启 ──▶ 发送心跳上报错误
```

## 目录结构

### 服务器端

```
upgrade-manager/
├── cmd/
│   └── server/
│       └── main.go              # 服务入口
├── internal/
│   ├── api/                     # API 处理层
│   │   └── download.go          # 下载接口
│   └── config/                  # 配置管理
│       └── config.go
├── data/                        # 数据目录
│   ├── products/                # 产品文件（共享）
│   │   ├── product-a/
│   │   │   ├── 1.0.0/
│   │   │   │   ├── app.bin     # 应用程序二进制
│   │   │   │   └── app.db      # 应用数据库
│   │   │   └── 1.0.1/
│   │   │       ├── app.bin
│   │   │       └── app.db
│   │   └── product-b/
│   │       ├── 2.0.0/
│   │       │   ├── app.bin
│   │       │   └── app.db
│   │       └── 2.0.1/
│   │           ├── app.bin
│   │           └── app.db
│   └── devices/                 # 设备配置（独立）
│       ├── device-001/
│       │   ├── config.toml      # 当前配置
│       │   ├── history/         # 配置历史
│       │   │   ├── config.toml.2026-03-26-120000
│       │   │   └── config.toml.2026-03-25-100000
│       │   └── uploads/         # 设备上传文件
│       │       ├── logs/        # 日志文件
│       │       │   ├── app.log.2026-03-27-100000
│       │       │   └── app.log.2026-03-26-120000
│       │       └── database/    # 数据库文件
│       │           ├── app.db.2026-03-27-100000
│       │           └── app.db.2026-03-26-120000
│       ├── device-002/
│       │   ├── config.toml
│       │   ├── history/
│       │   └── uploads/
│       │       ├── logs/
│       │       └── database/
│       └── device-003/
│           ├── config.toml
│           ├── history/
│           └── uploads/
│               ├── logs/
│               └── database/
├── scripts/                     # 测试脚本
├── docs/                        # 文档
├── config.toml                  # 服务配置（包含多产品配置）
└── go.mod
```

**目录说明：**

- `products/`: 存储产品级别的文件（app.bin、app.db），按产品和版本组织
  - 同一产品的所有设备共享这些文件
  - 支持多版本共存，便于回滚
  
- `devices/`: 存储设备级别的配置文件（config.toml）
  - 每个设备有独立的配置文件夹
  - 保留配置历史版本，便于回滚和审计
  - config.toml 不随产品版本更新而更新
  
- `devices/{device_id}/uploads/`: 存储设备上传的文件
  - `logs/` - 设备日志文件
  - `database/` - 设备数据库文件
  - 支持历史版本管理

### 客户端

```
upgrade-client/
├── cmd/
│   └── client/
│       └── main.go              # 客户端入口
├── internal/
│   ├── client/                  # 客户端逻辑
│   │   └── client.go            # 升级客户端
│   ├── partition/               # 分区管理层
│   │   ├── manager.go           # 分区管理器
│   │   └── types.go             # 数据类型定义
│   └── config/                  # 配置管理
│       └── config.go
├── data/                        # 数据目录
│   ├── partition_a/             # A 分区
│   │   ├── app.bin              # 应用程序二进制
│   │   ├── app.db               # 应用数据库
│   │   └── app_config.toml      # 应用程序配置
│   ├── partition_b/             # B 分区
│   │   ├── app.bin
│   │   ├── app.db
│   │   └── app_config.toml
│   ├── partition.json           # 分区元数据
│   └── boot.sh                  # 启动脚本
├── client_config.toml           # 升级客户端配置（客户端自身配置）
├── scripts/                     # 客户端脚本
**关键接口：**
```go
// 版本管理
GET /api/version?product_id=xxx&version=xxx  // 获取指定产品版本信息
GET /api/products                            // 获取所有产品列表
GET /api/download/bin?product_id=xxx&version=xxx     // 下载指定产品版本的 app.bin
GET /api/download/db?product_id=xxx&version=xxx      // 下载指定产品版本的 app.db

// 设备配置管理
GET /api/download/config?device_id=xxx               // 下载设备配置
POST /api/device/config?device_id=xxx                // 更新设备配置（触发下发）
POST /api/device/config/request?device_id=xxx        // 请求获取设备配置（触发上传）
POST /api/device/config/upload?device_id=xxx         // 设备上传配置
GET /api/device/config/history?device_id=xxx         // 获取配置历史
POST /api/device/config/rollback?device_id=xxx       // 回滚设备配置

// 设备文件上传
POST /api/device/uploads/logs?device_id=xxx          // 设备上传日志文件
POST /api/device/uploads/db?device_id=xxx            // 设备上传数据库文件
GET /api/device/uploads/logs?device_id=xxx           // 获取日志文件列表
GET /api/device/uploads/db?device_id=xxx             // 获取数据库文件列表
GET /api/device/uploads/logs/:filename?device_id=xxx // 下载指定日志文件
GET /api/device/uploads/db/:filename?device_id=xxx   // 下载指定数据库文件
DELETE /api/device/uploads/logs/:filename?device_id=xxx // 删除日志文件
DELETE /api/device/uploads/db/:filename?device_id=xxx   // 删除数据库文件

// 设备文件上传
POST /api/device/uploads/logs?device_id=xxx          // 设备上传日志
POST /api/device/uploads/db?device_id=xxx            // 设备上传数据库
GET /api/device/uploads?device_id=xxx&type=xxx       // 获取上传文件列表
GET /api/device/uploads/download?device_id=xxx&file_path=xxx  // 下载上传的文件
DELETE /api/device/uploads/file?device_id=xxx&file_path=xxx   // 删除上传的文件

// 设备管理
POST /api/heartbeat                          // 客户端心跳接口
POST /api/device/register                    // 设备注册接口
GET /api/devices                             // 获取设备列表
GET /api/device/:device_id                   // 获取指定设备信息

// 命令队列管理
GET /api/device/commands?device_id=xxx       // 查看设备命令队列
POST /api/command/ack                        // 命令执行确认
DELETE /api/command/:command_id              // 取消命令
POST /api/command/:command_id/retry          // 重试失败命令
DELETE /api/device/commands?device_id=xxx    // 清空设备命令队列

// 分组管理
GET /api/groups                              // 获取分组列表
POST /api/groups                             // 创建分组
PUT /api/groups/:group_id                    // 更新分组
POST /api/groups/:group_id/devices           // 添加设备到分组
DELETE /api/groups/:group_id/devices         // 从分组移除设备
POST /api/groups/:group_id/config            // 批量下发配置
POST /api/groups/:group_id/upgrade           // 批量升级
```

**文件存储说明：**
- 产品文件（app.bin、app.db）：存储在 `data/products/{product_id}/{version}/`
  - 按产品和版本组织
  - 所有设备共享
  - 支持多版本共存
  
- 设备配置（config.toml）：存储在 `data/devices/{device_id}/`
  - 每个设备独立
  - 保留历史版本在 history 子目录
  - 不随产品版本更新
  - 支持双向同步（下发和获取）

- 设备上传文件：存储在 `data/devices/{device_id}/uploads/`
  - `logs/` - 日志文件，文件名格式：`app.log.YYYY-MM-DD-HHMMSS`
  - `database/` - 数据库文件，文件名格式：`app.db.YYYY-MM-DD-HHMMSS`
  - 数据库文件保留最近 1000 个
  - 支持查询、下载和删除

**命令队列机制：**
- 所有远程操作通过命令队列实现
- 设备心跳时获取并执行命令
- 支持命令优先级和过期时间
- 命令执行后需要回报结果

**多产品支持：**
- 所有接口都支持 `product_id` 参数来指定产品
- 版本号通过 `version` 参数指定
- 设备配置通过 `device_id` 参数指定

**设备管理：**
- 客户端定期发送心跳，上报设备状态
- 服务器记录设备在线状态和最后心跳时间
- 支持设备信息查询和统计
- 通过命令队列实现远程控制
  - 支持双向同步（下发和获取）

**命令队列机制：**
- 所有远程操作通过命令队列实现
- 设备心跳时获取并执行命令
- 支持命令优先级和过期时间
- 命令执行后需要回报结果

**多产品支持：**
- 所有接口都支持 `product_id` 参数来指定产品
- 版本号通过 `version` 参数指定
- 设备配置通过 `device_id` 参数指定

**设备管理：**
- 客户端定期发送心跳，上报设备状态
- 服务器记录设备在线状态和最后心跳时间
- 支持设备信息查询和统计
- 通过命令队列实现远程控制

### 客户端组件

#### 1. 配置文件说明

客户端使用两个独立的配置文件：

**1.1 升级客户端配置 (client_config.toml)**

用于配置升级客户端自身的运行参数，位于客户端根目录。

```toml
[client]
server_url = "http://192.168.1.100:8080"  # 服务器地址
product_id = "product-a"                   # 产品 ID
device_id = "device-001"                   # 设备 ID
device_name = "测试设备 001"                # 设备名称
check_interval = 300                       # 检查更新间隔（秒）

[heartbeat]
enabled = true                             # 是否启用心跳
interval = 60                              # 心跳间隔（秒）
timeout = 10                               # 心跳超时（秒）
retry_count = 3                            # 失败重试次数
retry_interval = 5                         # 重试间隔（秒）

[metrics]
collect_cpu = true                         # 是否收集 CPU 使用率
collect_memory = true                      # 是否收集内存使用率
collect_disk = true                        # 是否收集磁盘使用率

[storage]
data_dir = "./data"                        # 数据目录
max_rollback = 3                           # 最大回滚次数
upgrade_history_limit = 10                 # 保留的升级历史记录数量

[logging]
level = "info"                             # 日志级别
output = "stdout"                          # 日志输出
log_file = "./logs/client.log"            # 日志文件路径
```

**配置说明：**

| 配置项 | 说明 | 默认值 |
|--------|------|--------|
| `client.server_url` | 升级服务器地址 | 必填 |
| `client.product_id` | 产品标识符 | 必填 |
| `client.device_id` | 设备唯一标识符 | 必填 |
| `client.device_name` | 设备显示名称 | 可选 |
| `client.check_interval` | 检查更新间隔 | 300 秒 |
| `heartbeat.interval` | 心跳发送间隔 | 60 秒 |
| `heartbeat.timeout` | 心跳请求超时时间 | 10 秒 |
| `heartbeat.retry_count` | 心跳失败重试次数 | 3 次 |
| `storage.max_rollback` | 最大回滚次数 | 3 次 |
| `upgrade_history_limit` | 本地保留的升级历史数量 | 10 条 |

**1.2 应用程序配置 (app_config.toml)**

用于配置被管理的应用程序，位于每个分区目录内（partition_a/app_config.toml 和 partition_b/app_config.toml）。

```toml
[app]
name = "my-app"                            # 应用名称
version = "1.0.0"                          # 应用版本（自动更新）
debug = false                              # 调试模式
log_level = "info"                         # 应用日志级别
port = 8080                                # 应用监听端口

[database]
path = "./app.db"                          # 数据库文件路径
max_connections = 10                       # 最大连接数
timeout = 30                               # 连接超时（秒）

[features]
enable_api = true                          # 是否启用 API
enable_web = true                          # 是否启用 Web 界面
enable_mqtt = false                        # 是否启用 MQTT

[custom]
# 应用自定义配置项
key1 = "value1"
key2 = "value2"
```

**配置特点：**

- 每个分区有独立的 `app_config.toml`
- 升级时会下载新版本的 `app_config.toml`
- 支持通过服务器远程更新（config_download 命令）
- 应用程序读取当前活动分区的配置文件

**1.3 配置文件关系**

```
客户端根目录/
├── client_config.toml          # 升级客户端配置（固定位置，不随升级变化）
└── data/
    ├── partition_a/
    │   ├── app.bin
    │   ├── app.db
    │   └── app_config.toml     # A 分区应用配置（随升级更新）
    ├── partition_b/
    │   ├── app.bin
    │   ├── app.db
    │   └── app_config.toml     # B 分区应用配置（随升级更新）
    └── partition.json          # 分区元数据
```

**配置文件用途对比：**

| 配置文件 | 用途 | 位置 | 更新方式 | 影响范围 |
|---------|------|------|---------|---------|
| `client_config.toml` | 升级客户端运行配置 | 客户端根目录 | 手动修改或远程推送 | 升级客户端 |
| `app_config.toml` | 应用程序运行配置 | 分区目录内 | 随版本升级或远程推送 | 应用程序 |

#### 2. Partition Manager (分区管理器)

负责管理 A/B 分区的状态和切换：

**主要功能：**
- 分区状态管理
- 文件校验（SHA256）
- 分区切换
- 启动确认
- 元数据持久化

**关键方法：**
```go
NewManager(dataDir, maxRollback) // 创建管理器
GetMetadata()                     // 获取元数据
GetInactivePartition()            // 获取非活动分区
SwitchPartition(partition)        // 切换分区
ConfirmBoot(partition)            // 确认启动
CalculateChecksum(filePath)       // 计算校验和
```

#### 3. Upgrade Client (升级客户端)

负责与服务器通信和本地升级管理：

**主要功能：**
- 读取客户端配置（client_config.toml）
- 查询当前版本信息
- 查询服务器版本
- 比较版本号
- 下载新版本文件（app.bin、app.db、app_config.toml）
- 下载应用配置（app_config.toml）到指定分区
- 上传应用配置到服务器
- 验证文件完整性
- 触发分区切换
- 管理升级流程
- 定期发送心跳
- 上报设备信息
- 接收并执行服务器命令
- 回报命令执行结果

**关键方法：**
```go
LoadClientConfig()      // 加载客户端配置（client_config.toml）
CheckUpdate()           // 检查更新
DownloadFiles()         // 下载文件（app.bin、app.db、app_config.toml）
DownloadAppConfig()     // 下载应用配置到指定分区
UploadAppConfig()       // 上传应用配置到服务器
VerifyFiles()           // 验证文件
PerformUpgrade()        // 执行升级
SendHeartbeat()         // 发送心跳
ReportDeviceInfo()      // 上报设备信息
ExecuteCommand()        // 执行服务器命令
AckCommand()            // 回报命令执行结果
```

**命令处理：**
- 心跳响应中接收服务器命令
- 按优先级执行命令
- 支持的命令类型：
  - `upgrade` - 升级到最新版本
  - `restart` - 重启应用
  - `client_config_download` - 下载升级客户端配置（client_config.toml）
  - `client_config_upload` - 上传升级客户端配置到服务器
  - `app_config_download` - 下载应用程序配置（app_config.toml）
  - `app_config_upload` - 上传应用程序配置到服务器
  - `db_upload` - 上传数据库
  - `collect_logs` - 收集日志
- 执行完成后回报结果

**文件下载说明：**
- `app.bin` 和 `app.db`：从产品目录下载，指定 product_id 和 version
- `app_config.toml`：从设备目录或产品目录下载，指定 device_id 或 product_id + version
- 应用配置可以随版本升级自动更新，也可以独立推送
- 配置更新通过命令队列触发

### 3. 元数据管理（客户端）

`partition.json` 存储在客户端，记录本地分区状态：

```json
{
  "current_partition": "A",
  "target_partition": "B",
  "partition_a": {
    "version": "1.0.0",
    "status": "active",
    "last_update": "2026-03-26T10:00:00Z",
    "checksum": {
      "app.bin": "abc123...",
      "app.db": "def456...",
      "app_config.toml": "ghi789..."
    }
  },
  "partition_b": {
    "version": "1.0.1",
    "status": "ready",
    "last_update": "2026-03-26T11:00:00Z",
    "checksum": {
      "app.bin": "xyz789...",
      "app.db": "uvw012...",
      "app_config.toml": "rst345..."
    }
  },
  "rollback_count": 0,
  "max_rollback": 3
}
```

**元数据说明：**

- `checksum` 包含三个文件的校验和：app.bin、app.db、app_config.toml
- 升级时会验证所有三个文件的完整性
- 每个分区独立维护应用配置文件

### 4. 启动脚本（客户端）

`boot.sh` 由客户端自动生成，负责：
- 读取目标分区
- 启动应用
- 监控启动状态
- 失败时自动回滚

### 5. 版本信息（服务器端）

服务器端的 `config.toml` 包含版本信息和多产品配置：

```toml
[server]
port = 8080
host = "0.0.0.0"

[storage]
data_dir = "./data"
max_rollback = 3

[security]
upload_token = "your-secret-token-change-me"

# 多产品配置
[[products]]
id = "product-a"
name = "产品 A"
version = "1.0.0"
data_path = "partition_A"
enabled = true

[[products]]
id = "product-b"
name = "产品 B"
version = "2.0.0"
data_path = "partition_B"
enabled = true
```

**多产品配置说明：**

- `products` 是一个数组，支持配置多个产品
- 每个产品有独立的 ID、名称、版本和数据路径
- 客户端通过产品 ID 查询和下载对应的版本
- 可以通过 `enabled` 字段控制产品是否可用

**文件存储结构：**

服务器端存储产品文件（包括应用配置模板）：

```
data/products/
├── product-a/
│   ├── 1.0.0/
│   │   ├── app.bin              # 应用程序二进制
│   │   ├── app.db               # 应用数据库模板
│   │   └── app_config.toml      # 应用配置模板（可选）
│   └── 1.0.1/
│       ├── app.bin
│       ├── app.db
│       └── app_config.toml
└── product-b/
    └── 2.0.0/
        ├── app.bin
        ├── app.db
        └── app_config.toml
```

**配置文件管理策略：**

1. **产品级配置模板**：存储在 `products/{product_id}/{version}/app_config.toml`
   - 随版本发布，所有设备共享
   - 升级时自动下载到新分区
   - 适用于版本相关的配置项

2. **设备级配置定制**：存储在 `devices/{device_id}/app_config.toml`
   - 每个设备独立配置
   - 通过 config_download 命令推送
   - 适用于设备特定的配置项

3. **配置合并策略**：
   - 优先级：设备级配置 > 产品级配置
   - 客户端可以合并两者，设备配置覆盖产品配置

## 多产品配置详解

### 1. 配置结构

服务器端通过 `config.toml` 支持多产品配置，每个产品可以有独立的版本、数据路径和状态。

#### 配置示例

```toml
[server]
port = 8080
host = "0.0.0.0"

[storage]
data_dir = "./data"
max_rollback = 3

[security]
upload_token = "your-secret-token-change-me"

# 产品配置数组
[[products]]
id = "product-a"
name = "产品 A"
description = "主要产品线"
version = "1.0.0"
data_path = "partition_A"
enabled = true

[[products]]
id = "product-b"
name = "产品 B"
description = "备用产品线"
version = "2.0.0"
data_path = "partition_B"
enabled = true

[[products]]
id = "product-c"
name = "产品 C"
description = "测试产品"
version = "0.9.0"
data_path = "partition_C"
enabled = false
```

#### 配置字段说明

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | string | 是 | 产品唯一标识符，用于 API 查询 |
| `name` | string | 是 | 产品显示名称 |
| `description` | string | 否 | 产品描述信息 |
| `version` | string | 是 | 当前产品版本号 |
| `data_path` | string | 是 | 产品数据存储路径（相对于 data_dir） |
| `enabled` | bool | 是 | 产品是否启用 |

### 2. 数据目录结构

服务器端采用产品和设备分离的存储结构：

#### 2.1 产品文件存储

产品级别的文件（app.bin、app.db）按产品和版本组织，所有设备共享：

```
data/products/
├── product-a/
│   ├── 1.0.0/
│   │   ├── app.bin              # 应用程序二进制文件
│   │   └── app.db               # 应用数据库文件
│   ├── 1.0.1/
│   │   ├── app.bin
│   │   └── app.db
│   └── 1.1.0/
│       ├── app.bin
│       └── app.db
├── product-b/
│   ├── 2.0.0/
│   │   ├── app.bin
│   │   └── app.db
│   └── 2.0.1/
│       ├── app.bin
│       └── app.db
```

**特点：**
- 按产品 ID 和版本号组织
- 支持多版本共存
- 所有设备共享，节省存储空间
- 便于版本管理和回滚

#### 2.2 设备配置存储

设备级别的配置文件（config.toml）和上传文件按设备组织，每个设备独立：

```
data/devices/
├── device-001/
│   ├── config.toml              # 当前配置文件
│   ├── history/                 # 配置历史版本
│   │   ├── config.toml.2026-03-26-120000
│   │   ├── config.toml.2026-03-25-100000
│   │   └── config.toml.2026-03-24-090000
│   └── uploads/                 # 设备上传文件
│       ├── logs/                # 日志文件
│       │   ├── app.log.2026-03-27-100000.gz
│       │   ├── app.log.2026-03-26-120000.gz
│       │   └── app.log.2026-03-25-100000.gz
│       └── database/            # 数据库文件
│           ├── app.db.2026-03-27-100000
│           ├── app.db.2026-03-26-120000
│           └── app.db.2026-03-25-100000
├── device-002/
│   ├── config.toml
│   ├── history/
│   │   ├── config.toml.2026-03-26-110000
│   │   └── config.toml.2026-03-23-150000
│   └── uploads/
│       ├── logs/
│       └── database/
├── device-003/
│   ├── config.toml
│   ├── history/
│   └── uploads/
│       ├── logs/
│       └── database/
```

**特点：**
- 每个设备有独立的配置文件夹
- 保留历史版本，格式：`config.toml.YYYY-MM-DD-HHMMSS`
- 配置文件不随产品版本更新而自动更新
- 支持配置回滚和审计
- 新增 uploads 目录存储设备上传的文件
  - logs 子目录：存储日志文件（支持 .gz 压缩）
  - database 子目录：存储数据库快照文件

**文件命名规范：**
- 配置文件：`config.toml.YYYY-MM-DD-HHMMSS`
- 日志文件：`app.log.YYYY-MM-DD-HHMMSS.gz`
- 数据库文件：`app.db.YYYY-MM-DD-HHMMSS`

**历史文件管理：**
- 配置历史：保留 30 天
- 日志文件：保留 30 天
- 数据库文件：保留 30 天
- 超过保留期的文件自动清理
- 单个文件大小限制：100MB

#### 2.3 文件类型说明

| 文件类型 | 存储位置 | 共享方式 | 版本管理 | 说明 |
|---------|---------|---------|---------|------|
| `app.bin` | products/{product_id}/{version}/ | 产品级共享 | 按产品版本 | 应用程序二进制 |
| `app.db` | products/{product_id}/{version}/ | 产品级共享 | 按产品版本 | 应用数据库模板 |
| `config.toml` | devices/{device_id}/ | 设备独立 | 保留历史 | 设备配置文件 |
| `app.log` | devices/{device_id}/uploads/logs/ | 设备独立 | 保留 30 天 | 设备日志文件 |
| `app.db` (运行时) | devices/{device_id}/uploads/database/ | 设备独立 | 保留 30 天 | 设备运行数据库 |

### 3. API 接口设计

#### 3.1 获取产品列表

```http
GET /api/products
```

**响应示例：**
```json
{
  "products": [
    {
      "id": "product-a",
      "name": "产品 A",
      "description": "主要产品线",
      "versions": ["1.0.0", "1.0.1", "1.1.0"],
      "latest_version": "1.1.0",
      "enabled": true
    },
    {
      "id": "product-b",
      "name": "产品 B",
      "description": "备用产品线",
      "versions": ["2.0.0", "2.0.1"],
      "latest_version": "2.0.1",
      "enabled": true
    }
  ]
}
```

#### 3.2 获取指定产品版本

```http
GET /api/version?product_id=product-a&version=1.0.1
```

**响应示例：**
```json
{
  "product_id": "product-a",
  "name": "产品 A",
  "version": "1.0.1",
  "files": {
    "app.bin": {
      "size": 1048576,
      "checksum": "abc123..."
    },
    "app.db": {
      "size": 524288,
      "checksum": "def456..."
    }
  }
}
```

#### 3.3 下载产品文件

```http
GET /api/download/bin?product_id=product-a&version=1.0.1
GET /api/download/db?product_id=product-a&version=1.0.1
```

**参数说明：**
- `product_id`: 必填，产品标识符
- `version`: 必填，版本号
- 文件从 `data/products/{product_id}/{version}/` 读取

#### 3.4 下载设备配置

```http
GET /api/download/config?device_id=device-001
```

**参数说明：**
- `device_id`: 必填，设备标识符
- 返回该设备的当前 config.toml
- 文件从 `data/devices/{device_id}/config.toml` 读取

#### 3.5 更新设备配置

```http
POST /api/device/config?device_id=device-001
Content-Type: text/plain

[app]
name = "my-app"
debug = false
```

**功能：**
- 更新设备的配置文件
- 自动备份旧配置到 history 目录
- 备份文件名格式：`config.toml.YYYY-MM-DD-HHMMSS`

#### 3.6 获取设备配置历史

```http
GET /api/device/config/history?device_id=device-001
```

**响应示例：**
```json
{
  "device_id": "device-001",
  "current": {
    "path": "config.toml",
    "modified_at": "2026-03-27T10:00:00Z",
#### 3.7 回滚设备配置

```http
POST /api/device/config/rollback?device_id=device-001
Content-Type: application/json

{
  "history_file": "config.toml.2026-03-26-120000"
}
```

**功能：**
- 将指定的历史配置恢复为当前配置
- 当前配置会先备份到 history 目录

#### 3.8 设备上传日志

```http
POST /api/device/uploads/logs?device_id=device-001
Content-Type: application/octet-stream

<日志文件内容>
```

**功能：**
- 设备上传日志文件到服务器
- 服务器保存到 `devices/{device_id}/uploads/logs/`
- 文件名格式：`app.log.YYYY-MM-DD-HHMMSS`
- 自动生成时间戳

**响应示例：**
```json
{
  "success": true,
  "file_path": "uploads/logs/app.log.2026-03-27-100000",
  "file_size": 102400,
  "saved_at": "2026-03-27T10:00:00Z"
}
```

#### 3.9 设备上传数据库

```http
POST /api/device/uploads/db?device_id=device-001
Content-Type: application/octet-stream

<数据库文件内容>
```

**功能：**
- 设备上传运行时的 app.db 文件到服务器
- 服务器保存到 `devices/{device_id}/uploads/database/`
- 文件名格式：`app.db.YYYY-MM-DD-HHMMSS`
- 保留最近 1000 个数据库文件
- 超过 1000 个时，自动删除最旧的文件

**响应示例：**
```json
{
  "success": true,
  "file_path": "uploads/database/app.db.2026-03-27-100000",
  "file_size": 2048576,
  "saved_at": "2026-03-27T10:00:00Z",
  "total_count": 856,
  "deleted_count": 0
}
```

#### 3.10 获取设备上传文件列表

```http
GET /api/device/uploads?device_id=device-001&type=logs&page=1&limit=20
```

**查询参数：**
- `device_id`: 必填，设备 ID
- `type`: 可选，文件类型（logs/database）
- `page`: 可选，页码（默认 1）
- `limit`: 可选，每页数量（默认 20）

**响应示例：**
```json
{
  "device_id": "device-001",
  "type": "logs",
  "total": 150,
  "page": 1,
  "limit": 20,
  "files": [
    {
      "name": "app.log.2026-03-27-100000",
      "path": "uploads/logs/app.log.2026-03-27-100000",
      "size": 102400,
      "uploaded_at": "2026-03-27T10:00:00Z"
    },
    {
      "name": "app.log.2026-03-26-120000",
      "path": "uploads/logs/app.log.2026-03-26-120000",
      "size": 98304,
      "uploaded_at": "2026-03-26T12:00:00Z"
    }
  ]
}
```

#### 3.11 下载设备上传的文件

```http
GET /api/device/uploads/download?device_id=device-001&file_path=uploads/logs/app.log.2026-03-27-100000
```

**功能：**
- 下载设备上传的日志或数据库文件
- 用于管理员查看或分析

#### 3.12 删除设备上传的文件

```http
DELETE /api/device/uploads/file?device_id=device-001&file_path=uploads/logs/app.log.2026-03-27-100000
```

**功能：**
- 删除指定的上传文件
- 用于手动清理
}
```

#### 3.7 回滚设备配置

```http
POST /api/device/config/rollback?device_id=device-001
Content-Type: application/json

{
  "history_file": "config.toml.2026-03-26-120000"
}
```

**功能：**
- 将指定的历史配置恢复为当前配置
- 当前配置会先备份到 history 目录

### 4. 客户端配置

客户端需要在配置文件中指定要使用的产品 ID 和设备信息：

```toml
[client]
server_url = "http://192.168.1.100:8080"
product_id = "product-a"
device_id = "device-001"
device_name = "测试设备 001"
check_interval = 300

[heartbeat]
enabled = true
interval = 60                    # 心跳间隔（秒）
timeout = 10                     # 心跳超时（秒）
retry_count = 3                  # 失败重试次数
retry_interval = 5               # 重试间隔（秒）

[metrics]
collect_cpu = true               # 是否收集 CPU 使用率
collect_memory = true            # 是否收集内存使用率
collect_disk = true              # 是否收集磁盘使用率

[storage]
data_dir = "./data"
max_rollback = 3
```

### 5. 升级流程（多产品）

```
┌─────────┐     查询产品列表    ┌──────────┐
│ 客户端  │─────────────────▶│ 服务器   │
└─────────┘                   └──────────┘
     │                             │
     │◀────────────────────────────┘
     │        返回产品列表
     │
     │        查询指定产品版本
     │        (带 product_id)
     │─────────────────────────────▶
     │◀─────────────────────────────
     │        返回版本信息
     │
     │        比较版本
     │        (客户端本地)
     │
     │        下载产品文件
     │        (带 product_id)
     │─────────────────────────────▶
     │◀─────────────────────────────
     │
     │        保存到非活动分区
     │        执行升级流程
     │        ...
```

### 6. 基于分组的升级流程

```
┌─────────┐                          ┌──────────┐
│ 客户端  │                          │ 服务器   │
└─────────┘                          └──────────┘
     │                                     │
     │        开机注册                      │
     │─────────────────────────────────▶│
     │        POST /api/device/register   │
     │        { device_id, version, ... } │
     │                                     │
     │                服务器查找设备分组     │
     │                分配 group_id         │
     │                                     │
     │◀─────────────────────────────────│
     │        返回分组信息                  │
     │        { group_id, target_version }│
     │                                     │
     │        定期心跳                      │
     │─────────────────────────────────▶│
     │        { device_id, version, ... } │
     │                                     │
     │                比较版本              │
     │                current != target?   │
     │                                     │
     │◀─────────────────────────────────│
     │        下发升级命令（如需要）         │
     │        { commands: [upgrade] }     │
     │                                     │
     │        下载新版本文件                │
     │─────────────────────────────────▶│
     │◀─────────────────────────────────│
     │                                     │
     │        执行升级                      │
     │        切换分区                      │
     │        重启                          │
     │                                     │
     │        开机注册（新版本）             │
     │─────────────────────────────────▶│
     │        { version: new_version }    │
     │                                     │
     │◀─────────────────────────────────│
     │        确认升级成功                  │
     │                                     │
```

### 6. 使用场景

#### 场景 1：多设备类型

不同硬件设备运行不同的产品版本：

```toml
[[products]]
id = "device-type-a"
name = "设备类型 A"
version = "1.0.0"
data_path = "device_a"
enabled = true

[[products]]
id = "device-type-b"
name = "设备类型 B"
version = "1.0.0"
data_path = "device_b"
enabled = true
```

#### 场景 2：测试和生产环境

同一服务器同时提供测试版和生产版：

```toml
[[products]]
id = "production"
name = "生产版本"
version = "1.0.0"
data_path = "prod"
enabled = true

[[products]]
id = "staging"
name = "测试版本"
version = "1.1.0-beta"
data_path = "staging"
enabled = true
```

#### 场景 3：灰度发布

逐步推送新版本：

```toml
[[products]]
id = "stable"
name = "稳定版"
version = "1.0.0"
data_path = "stable"
enabled = true

[[products]]
id = "canary"
name = "金丝雀版本"
version = "1.1.0"
data_path = "canary"
enabled = true
```

### 7. 最佳实践

1. **产品 ID 命名规范**
   - 使用小写字母和连字符
   - 具有描述性，如 `device-type-a`、`production`
   - 避免使用特殊字符

2. **版本号管理**
   - 遵循语义化版本规范（Semantic Versioning）
   - 格式：`major.minor.patch`
   - 测试版本可以使用 `-beta`、`-rc` 后缀

3. **数据路径组织**
   - 每个产品使用独立的目录
   - 目录名称与产品 ID 保持一致或相关
   - 避免路径冲突

4. **启用/禁用控制**
   - 使用 `enabled` 字段控制产品可用性
   - 禁用的产品不会出现在产品列表中
   - 可以用于临时下线某个产品

5. **安全考虑**
   - 不同产品可以使用不同的上传令牌（未来扩展）
   - 限制客户端只能访问授权的产品
   - 记录产品访问日志

## 设备管理与心跳机制

### 1. 概述

客户端通过定期发送心跳来保持与服务器的连接，服务器可以实时了解设备的在线状态、版本信息和运行状况。系统采用设备分组策略，服务器可以对不同分组的设备推送不同的版本。

### 2. 设备分组策略

#### 2.1 分组管理

服务器端统一管理设备分组，客户端只需上报设备 ID，服务器根据配置决定设备属于哪个组，并推送对应的版本。

**服务器配置示例：**

```toml
# 定义设备分组
[[device_groups]]
group_id = "stable"
name = "稳定组"
description = "生产环境设备"
product_id = "product-a"
target_version = "1.0.0"
auto_upgrade = true
devices = ["device-001", "device-002", "device-003"]

[[device_groups]]
group_id = "canary"
name = "金丝雀组"
description = "灰度发布设备"
product_id = "product-a"
target_version = "1.1.0"
auto_upgrade = true
devices = ["device-004", "device-005"]

[[device_groups]]
group_id = "beta"
name = "测试组"
description = "测试新版本"
product_id = "product-a"
target_version = "1.2.0-beta"
auto_upgrade = false
devices = ["device-006"]
```

**分组字段说明：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `group_id` | string | 是 | 分组唯一标识符 |
| `name` | string | 是 | 分组显示名称 |
| `description` | string | 否 | 分组描述 |
| `product_id` | string | 是 | 关联的产品 ID |
| `target_version` | string | 是 | 该组设备的目标版本 |
| `auto_upgrade` | bool | 是 | 是否自动升级 |
| `devices` | array | 是 | 设备 ID 列表 |

#### 2.2 版本推送逻辑

```
设备发送心跳
    ↓
服务器查找设备所属分组
    ↓
获取分组的 target_version
    ↓
比较设备 current_version 和 target_version
    ↓
如果版本不同且 auto_upgrade = true
    ↓
在心跳响应中下发升级命令
```

#### 2.3 分组使用场景

**场景 1：灰度发布**
```
stable 组（90%设备）→ 1.0.0
canary 组（10%设备）→ 1.1.0（新版本）
观察 canary 组运行稳定后，将 stable 组升级到 1.1.0
```

**场景 2：区域部署**
```
region-east 组 → 1.0.1
region-west 组 → 1.0.0
region-south 组 → 1.1.0-beta
```

**场景 3：设备类型**
```
high-end 组（高配设备）→ 1.1.0（新功能）
low-end 组（低配设备）→ 1.0.0（稳定版）
```

### 3. 心跳机制

#### 3.1 心跳流程

```
┌─────────┐                          ┌──────────┐
│ 客户端  │                          │ 服务器   │
└─────────┘                          └──────────┘
     │                                     │
     │        定期心跳（每 60 秒）          │
     │─────────────────────────────────▶│
     │        POST /api/heartbeat         │
     │        {                           │
     │          device_id,                │
     │          product_id,               │
     │          current_version,          │
     │          current_partition,        │
     │          status,                   │
     │          uptime,                   │
     │          ip_address,               │
     │          timestamp                 │
     │        }                           │
     │                                     │
     │                服务器查找设备分组     │
     │                判断是否需要升级       │
     │                从命令队列取出命令     │
     │                                     │
     │◀─────────────────────────────────│
     │        返回确认 + 升级命令 + 队列命令 │
     │        {                           │
     │          success: true,            │
     │          group_id: "stable",       │
     │          target_version: "1.0.1",  │
     │          commands: [               │
     │            {type: "upgrade", ...}, │
     │            {type: "config_download", ...}│
     │          ]                         │
     │        }                           │
     │                                     │
     │        执行命令（按优先级）          │
     │                                     │
     │        回报执行结果                  │
     │─────────────────────────────────▶│
     │        POST /api/command/ack       │
     │                                     │
```

#### 3.2 心跳数据结构

**请求体（客户端 → 服务器）：**

```json
{
  "device_id": "device-001",
  "product_id": "product-a",
  "current_version": "1.0.0",
  "current_partition": "A",
  "status": "running",
  "uptime": 3600,
  "ip_address": "192.168.1.100",
  "timestamp": "2026-03-27T10:00:00Z"
}
```

**字段说明：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `device_id` | string | 是 | 设备唯一标识符 |
| `product_id` | string | 是 | 产品 ID |
| `current_version` | string | 是 | 当前运行版本 |
| `current_partition` | string | 是 | 当前活动分区（A 或 B） |
| `status` | string | 是 | 设备状态：running, updating, error, idle |
| `uptime` | int | 是 | 运行时长（秒） |
| `ip_address` | string | 是 | 设备 IP 地址 |
| `timestamp` | string | 是 | 心跳时间戳 |

**响应体（服务器 → 客户端）：**

```json
{
  "success": true,
  "server_time": "2026-03-27T10:00:01Z",
  "group_id": "stable",
  "target_version": "1.0.1",
  "upgrade_required": true,
  "next_check_interval": 60,
  "commands": [
    {
      "type": "upgrade",
      "params": {
        "version": "1.0.1",
        "force": false
      }
    }
  ]
}
```

**字段说明：**

| 字段 | 类型 | 说明 |
|------|------|------|
| `success` | bool | 心跳是否成功 |
| `server_time` | string | 服务器时间 |
| `group_id` | string | 设备所属分组 ID |
| `target_version` | string | 分组的目标版本 |
| `upgrade_required` | bool | 是否需要升级 |
| `next_check_interval` | int | 下次心跳间隔（秒） |
| `commands` | array | 服务器下发的命令（可选） |

#### 3.3 设备状态

设备可以处于以下状态：

| 状态 | 说明 |
|------|------|
| `running` | 正常运行中 |
| `updating` | 正在更新 |
| `error` | 错误状态 |
| `idle` | 空闲状态 |

服务器端维护的设备在线状态：

| 状态 | 说明 |
|------|------|
| `online` | 在线（最近收到心跳） |
| `offline` | 离线（超过心跳超时时间） |

### 4. 设备注册

#### 4.1 开机注册

客户端每次开机启动时需要向服务器发送注册信息，包含完整的硬件信息和升级历史：

```http
POST /api/device/register
```

**请求体：**

```json
{
  "device_id": "device-001",
  "product_id": "product-a",
  "device_name": "测试设备 001",
  "current_version": "1.0.0",
  "current_partition": "A",
  "hardware_info": {
    "cpu": "ARM Cortex-A7",
    "memory_total": 512,
    "storage_total": 4096
  },
  "os_info": {
    "name": "Buildroot",
    "version": "2023.02",
    "kernel": "5.10.0"
  },
  "network_info": {
    "mac_address": "00:11:22:33:44:55",
    "ip_address": "192.168.1.100"
  },
  "upgrade_history": [
    {
      "from_version": "0.9.0",
      "to_version": "1.0.0",
      "upgraded_at": "2026-03-26T12:00:00Z",
      "status": "success",
      "partition": "A"
    },
    {
      "from_version": "0.8.0",
      "to_version": "0.9.0",
      "upgraded_at": "2026-03-20T10:00:00Z",
      "status": "success",
      "partition": "B"
    }
  ],
  "boot_time": "2026-03-27T08:00:00Z",
  "timestamp": "2026-03-27T08:00:05Z"
}
```

**字段说明：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `device_id` | string | 是 | 设备唯一标识符 |
| `product_id` | string | 是 | 产品 ID |
| `device_name` | string | 否 | 设备名称 |
| `current_version` | string | 是 | 当前版本 |
| `current_partition` | string | 是 | 当前分区 |
| `hardware_info` | object | 是 | 硬件信息 |
| `hardware_info.cpu` | string | 是 | CPU 型号 |
| `hardware_info.memory_total` | int | 是 | 总内存（MB） |
| `hardware_info.storage_total` | int | 是 | 总存储（MB） |
| `os_info` | object | 是 | 操作系统信息 |
| `os_info.name` | string | 是 | 系统名称 |
| `os_info.version` | string | 是 | 系统版本 |
| `os_info.kernel` | string | 是 | 内核版本 |
| `network_info` | object | 是 | 网络信息 |
| `network_info.mac_address` | string | 是 | MAC 地址 |
| `network_info.ip_address` | string | 是 | IP 地址 |
| `upgrade_history` | array | 是 | 升级历史（最近 10 条） |
| `boot_time` | string | 是 | 开机时间 |
| `timestamp` | string | 是 | 注册时间戳 |

**升级历史字段说明：**

| 字段 | 类型 | 说明 |
|------|------|------|
| `from_version` | string | 升级前版本 |
| `to_version` | string | 升级后版本 |
| `upgraded_at` | string | 升级时间 |
| `status` | string | 升级状态：success, failed, rollback |
| `partition` | string | 升级到的分区 |

**响应体：**

```json
{
  "success": true,
  "device_id": "device-001",
  "group_id": "stable",
  "target_version": "1.0.0",
  "registered_at": "2026-03-27T08:00:05Z",
  "heartbeat_interval": 60,
  "config": {
    "check_update_interval": 300,
    "max_retry": 3
  }
}
```

**响应字段说明：**

| 字段 | 类型 | 说明 |
|------|------|------|
| `success` | bool | 注册是否成功 |
| `device_id` | string | 设备 ID |
| `group_id` | string | 服务器分配的分组 ID |
| `target_version` | string | 分组的目标版本 |
| `registered_at` | string | 注册时间 |
| `heartbeat_interval` | int | 心跳间隔（秒） |
| `config` | object | 服务器下发的配置 |

#### 4.2 注册时机

客户端在以下情况下发送注册请求：

1. **首次启动**：设备第一次运行时
2. **每次开机**：设备重启后
3. **升级完成后**：完成版本升级并重启后

#### 4.3 注册与心跳的区别

| 特性 | 注册 | 心跳 |
|------|------|------|
| 触发时机 | 开机时 | 定期（每 60 秒） |
| 数据量 | 大（包含完整信息） | 小（只包含状态） |
| 包含硬件信息 | 是 | 否 |
| 包含升级历史 | 是 | 否 |
| 频率 | 低（每次开机） | 高（每分钟） |

### 5. 设备信息查询

#### 5.1 获取设备列表

```http
GET /api/devices?product_id=product-a&group_id=stable&status=online&page=1&limit=20
```

**查询参数：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `product_id` | string | 否 | 按产品 ID 过滤 |
| `group_id` | string | 否 | 按分组 ID 过滤 |
| `status` | string | 否 | 按状态过滤（online/offline） |
| `version` | string | 否 | 按版本过滤 |
| `page` | int | 否 | 页码（默认 1） |
| `limit` | int | 否 | 每页数量（默认 20） |

**响应示例：**

```json
{
  "total": 100,
  "page": 1,
  "limit": 20,
  "devices": [
    {
      "device_id": "device-001",
      "product_id": "product-a",
      "group_id": "stable",
      "device_name": "测试设备 001",
      "current_version": "1.0.0",
      "target_version": "1.0.1",
      "current_partition": "A",
      "status": "online",
      "ip_address": "192.168.1.100",
      "last_heartbeat": "2026-03-27T10:00:00Z",
      "uptime": 3600,
      "boot_time": "2026-03-27T08:00:00Z",
      "registered_at": "2026-03-26T10:00:00Z"
    }
  ]
}
```

#### 5.2 获取指定设备信息

```http
GET /api/device/device-001
```

**响应示例：**

```json
{
  "device_id": "device-001",
  "product_id": "product-a",
  "group_id": "stable",
  "device_name": "测试设备 001",
  "current_version": "1.0.0",
  "target_version": "1.0.1",
  "current_partition": "A",
  "status": "online",
  "hardware_info": {
    "cpu": "ARM Cortex-A7",
    "memory_total": 512,
    "storage_total": 4096
  },
  "os_info": {
    "name": "Buildroot",
    "version": "2023.02",
    "kernel": "5.10.0"
  },
  "network_info": {
    "mac_address": "00:11:22:33:44:55",
    "ip_address": "192.168.1.100"
  },
  "last_heartbeat": "2026-03-27T10:00:00Z",
  "boot_time": "2026-03-27T08:00:00Z",
  "uptime": 3600,
  "registered_at": "2026-03-26T10:00:00Z",
  "upgrade_history": [
    {
      "from_version": "0.9.0",
      "to_version": "1.0.0",
      "upgraded_at": "2026-03-26T12:00:00Z",
      "status": "success",
      "partition": "A"
    },
    {
      "from_version": "0.8.0",
      "to_version": "0.9.0",
      "upgraded_at": "2026-03-20T10:00:00Z",
      "status": "success",
      "partition": "B"
    }
  ]
}
```

#### 5.3 获取分组信息

```http
GET /api/groups?product_id=product-a
```

**响应示例：**

```json
{
  "product_id": "product-a",
  "groups": [
    {
      "group_id": "stable",
      "name": "稳定组",
      "description": "生产环境设备",
      "target_version": "1.0.0",
      "auto_upgrade": true,
      "device_count": 85,
      "online_count": 80,
      "offline_count": 5
    },
    {
      "group_id": "canary",
      "name": "金丝雀组",
      "description": "灰度发布设备",
      "target_version": "1.1.0",
      "auto_upgrade": true,
      "device_count": 10,
      "online_count": 9,
      "offline_count": 1
    }
  ]
}
```

### 6. 客户端配置

客户端使用两个独立的配置文件：

#### 6.1 升级客户端配置 (client_config.toml)

位于客户端根目录，用于配置升级客户端自身的运行参数：

```toml
[client]
server_url = "http://192.168.1.100:8080"
product_id = "product-a"
device_id = "device-001"
device_name = "测试设备 001"
check_interval = 300

[heartbeat]
enabled = true
interval = 60                    # 心跳间隔（秒）
timeout = 10                     # 心跳超时（秒）
retry_count = 3                  # 失败重试次数
retry_interval = 5               # 重试间隔（秒）

[metrics]
collect_cpu = true               # 是否收集 CPU 使用率
collect_memory = true            # 是否收集内存使用率
collect_disk = true              # 是否收集磁盘使用率

[storage]
data_dir = "./data"
max_rollback = 3
upgrade_history_limit = 10       # 保留的升级历史记录数量

[logging]
level = "info"
output = "stdout"
log_file = "./logs/client.log"
```

**配置说明：**

| 配置项 | 说明 | 默认值 |
|--------|------|--------|
| `client.server_url` | 升级服务器地址 | 必填 |
| `client.product_id` | 产品标识符 | 必填 |
| `client.device_id` | 设备唯一标识符，建议使用 MAC 地址生成 | 必填 |
| `client.device_name` | 设备显示名称 | 可选 |
| `client.check_interval` | 检查更新间隔 | 300 秒 |
| `heartbeat.interval` | 心跳发送间隔 | 60 秒 |
| `heartbeat.timeout` | 心跳请求超时时间 | 10 秒 |
| `heartbeat.retry_count` | 心跳失败重试次数 | 3 次 |
| `storage.max_rollback` | 最大回滚次数 | 3 次 |
| `upgrade_history_limit` | 本地保留的升级历史数量 | 10 条 |

#### 6.2 应用程序配置 (app_config.toml)

位于每个分区目录内（partition_a/app_config.toml 和 partition_b/app_config.toml），用于配置被管理的应用程序：

```toml
[app]
name = "my-app"
version = "1.0.0"                # 由升级客户端自动更新
debug = false
log_level = "info"
port = 8080

[database]
path = "./app.db"
max_connections = 10
timeout = 30

[features]
enable_api = true
enable_web = true
enable_mqtt = false

[custom]
# 应用自定义配置
device_specific_key = "value"
```

**配置特点：**

- 每个分区有独立的 `app_config.toml`
- 升级时会下载新版本的 `app_config.toml`
- 支持通过服务器远程更新（config_download 命令）
- 应用程序读取当前活动分区的配置文件

#### 6.3 配置文件位置

```
客户端根目录/
├── client_config.toml           # 升级客户端配置（固定位置）
├── data/
│   ├── partition_a/
│   │   ├── app.bin
│   │   ├── app.db
│   │   └── app_config.toml     # A 分区应用配置
│   ├── partition_b/
│   │   ├── app.bin
│   │   ├── app.db
│   │   └── app_config.toml     # B 分区应用配置
│   └── partition.json
└── logs/
    └── client.log
```

#### 6.4 配置文件对比

| 配置文件 | 用途 | 位置 | 更新方式 | 影响范围 |
|---------|------|------|---------|---------|
| `client_config.toml` | 升级客户端运行配置 | 客户端根目录 | 手动修改或远程推送 | 升级客户端 |
| `app_config.toml` | 应用程序运行配置 | 分区目录内 | 随版本升级或远程推送 | 应用程序 |

### 7. 服务器端数据存储

服务器需要存储设备信息，可以使用内存存储或持久化存储：

#### 7.1 内存存储（简单场景）

```go
type DeviceManager struct {
    devices map[string]*DeviceInfo
    groups  map[string]*GroupInfo
    mu      sync.RWMutex
}

type DeviceInfo struct {
    DeviceID        string
    ProductID       string
    GroupID         string
    CurrentVersion  string
    TargetVersion   string
    Status          string
    LastHeartbeat   time.Time
    UpgradeHistory  []UpgradeRecord
    // ... 其他字段
}

type GroupInfo struct {
    GroupID       string
    ProductID     string
    TargetVersion string
    AutoUpgrade   bool
    Devices       []string
}

type UpgradeRecord struct {
    FromVersion string
    ToVersion   string
    UpgradedAt  time.Time
    Status      string
    Partition   string
}
```

#### 7.2 持久化存储（生产环境）

可以使用 SQLite、PostgreSQL 或其他数据库存储设备信息：

```sql
-- 设备表
CREATE TABLE devices (
    device_id VARCHAR(64) PRIMARY KEY,
    product_id VARCHAR(64) NOT NULL,
    group_id VARCHAR(64),
    device_name VARCHAR(128),
    current_version VARCHAR(32),
    current_partition VARCHAR(8),
    status VARCHAR(32),
    ip_address VARCHAR(64),
    last_heartbeat TIMESTAMP,
    boot_time TIMESTAMP,
    registered_at TIMESTAMP,
    hardware_info JSON,
    os_info JSON,
    network_info JSON
);

-- 设备分组表
CREATE TABLE device_groups (
    group_id VARCHAR(64) PRIMARY KEY,
    product_id VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    description TEXT,
    target_version VARCHAR(32) NOT NULL,
    auto_upgrade BOOLEAN DEFAULT true,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

-- 设备分组关系表
CREATE TABLE device_group_members (
    device_id VARCHAR(64) NOT NULL,
    group_id VARCHAR(64) NOT NULL,
    joined_at TIMESTAMP,
    PRIMARY KEY (device_id, group_id),
    FOREIGN KEY (device_id) REFERENCES devices(device_id),
    FOREIGN KEY (group_id) REFERENCES device_groups(group_id)
);

-- 升级历史表
CREATE TABLE upgrade_history (
    id SERIAL PRIMARY KEY,
    device_id VARCHAR(64) NOT NULL,
    from_version VARCHAR(32),
    to_version VARCHAR(32) NOT NULL,
    upgraded_at TIMESTAMP NOT NULL,
    status VARCHAR(32) NOT NULL,
    partition VARCHAR(8),
    error_message TEXT,
    FOREIGN KEY (device_id) REFERENCES devices(device_id)
);

-- 索引
CREATE INDEX idx_devices_product_id ON devices(product_id);
CREATE INDEX idx_devices_group_id ON devices(group_id);
CREATE INDEX idx_devices_status ON devices(status);
CREATE INDEX idx_devices_last_heartbeat ON devices(last_heartbeat);
CREATE INDEX idx_device_groups_product_id ON device_groups(product_id);
CREATE INDEX idx_upgrade_history_device_id ON upgrade_history(device_id);
CREATE INDEX idx_upgrade_history_upgraded_at ON upgrade_history(upgraded_at);
```

```sql
CREATE TABLE devices (
    device_id VARCHAR(64) PRIMARY KEY,
    product_id VARCHAR(64) NOT NULL,
    device_name VARCHAR(128),
    version VARCHAR(32),
    partition VARCHAR(8),
    status VARCHAR(32),
    ip_address VARCHAR(64),
    last_heartbeat TIMESTAMP,
    registered_at TIMESTAMP,
    hardware_info JSON,
    os_info JSON,
    network_info JSON,
    metrics JSON
);

CREATE INDEX idx_product_id ON devices(product_id);
CREATE INDEX idx_status ON devices(status);
CREATE INDEX idx_last_heartbeat ON devices(last_heartbeat);
```

### 8. 心跳超时检测

服务器需要定期检测设备心跳超时：

```go
// 伪代码
func (dm *DeviceManager) CheckHeartbeatTimeout() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        dm.mu.Lock()
        now := time.Now()
        timeout := 3 * time.Minute // 3 分钟无心跳视为离线
        
        for deviceID, device := range dm.devices {
            if now.Sub(device.LastHeartbeat) > timeout {
                device.Status = "offline"
                log.Printf("设备 %s 离线", deviceID)
            }
        }
        dm.mu.Unlock()
    }
}
```

### 9. 设备统计

服务器可以提供设备统计接口：

```http
GET /api/devices/stats?product_id=product-a&group_id=stable
```

**响应示例：**

```json
{
  "product_id": "product-a",
  "group_id": "stable",
  "total_devices": 100,
  "online_devices": 85,
  "offline_devices": 15,
  "updating_devices": 5,
  "error_devices": 2,
  "version_distribution": {
    "1.0.0": 60,
    "1.0.1": 25,
    "0.9.0": 15
  },
  "group_statistics": [
    {
      "group_id": "stable",
      "name": "稳定组",
      "target_version": "1.0.0",
      "device_count": 85,
      "online_count": 80,
      "version_match_count": 75,
      "version_mismatch_count": 10
    },
    {
      "group_id": "canary",
      "name": "金丝雀组",
      "target_version": "1.1.0",
      "device_count": 10,
      "online_count": 9,
      "version_match_count": 8,
      "version_mismatch_count": 2
    }
  ],
  "last_updated": "2026-03-27T10:00:00Z"
}
```

### 10. 远程命令下发

服务器通过命令队列机制向设备下发命令，设备在心跳时获取并执行命令。

#### 10.1 命令队列机制

**工作原理：**

```
管理员/系统触发操作
    ↓
服务器创建命令并加入设备队列
命令状态：pending
    ↓
等待设备心跳
    ↓
设备发送心跳
    ↓
服务器从队列取出命令（按优先级）
命令状态：pending → sent
    ↓
服务器在心跳响应中返回命令
    ↓
设备执行命令
    ↓
设备回报执行结果
    ↓
服务器更新命令状态
命令状态：sent → success/failed
    ↓
命令从队列中移除（已消费）
```

**命令消费规则：**

1. **单次消费**
   - 每个命令只能被消费一次
   - 命令下发后立即标记为 `sent` 状态
   - 下次心跳不会再次返回该命令

2. **状态流转**
   ```
   pending（等待发送）
      ↓
   sent（已发送给设备）
      ↓
   success（执行成功）或 failed（执行失败）
   ```

3. **心跳处理逻辑**
   ```go
   // 伪代码
   func HandleHeartbeat(deviceID string) []Command {
       // 1. 查询该设备状态为 pending 的命令
       commands := GetPendingCommands(deviceID)
       
       // 2. 按优先级排序
       sort.Slice(commands, func(i, j int) bool {
           return commands[i].Priority > commands[j].Priority
       })
       
       // 3. 标记为已发送
       for _, cmd := range commands {
           UpdateCommandStatus(cmd.ID, "sent")
       }
       
       // 4. 返回命令给设备
       return commands
   }
   ```

4. **失败重试**
   - 如果设备执行失败，命令状态变为 `failed`
   - 不会自动重试
   - 管理员可以手动创建新命令重试

5. **命令过期**
   - 命令可以设置过期时间
   - 超过过期时间未被消费，状态变为 `expired`
   - 过期命令不会被下发

**示例场景：**

```
时间线：
10:00 - 管理员点击"升级"按钮
        服务器创建 upgrade 命令，状态：pending

10:01 - 设备发送心跳
        服务器返回 upgrade 命令
        命令状态：pending → sent

10:02 - 设备发送心跳（第二次）
        服务器不返回任何命令（upgrade 已经是 sent 状态）

10:05 - 设备执行完成，回报结果
        命令状态：sent → success
        命令从活动队列移除
```

#### 10.2 命令数据结构

**命令定义：**

```go
type Command struct {
    ID        string                 `json:"id"`
    Type      string                 `json:"type"`
    Params    map[string]interface{} `json:"params"`
    Priority  int                    `json:"priority"`
    CreatedAt time.Time              `json:"created_at"`
    ExpiresAt time.Time              `json:"expires_at"`
}
```

**心跳响应中的命令：**

```json
{
  "success": true,
  "group_id": "stable",
  "target_version": "1.0.1",
  "commands": [
    {
      "id": "cmd-001",
      "type": "config_download",
      "params": {
        "download_url": "/api/download/config?device_id=device-001"
      },
      "priority": 5,
      "created_at": "2026-03-27T10:00:00Z",
      "expires_at": "2026-03-27T11:00:00Z"
    }
  ]
}
```

#### 10.3 支持的命令类型

| 命令类型 | 说明 | 参数 | 优先级 |
|---------|------|------|--------|
| `upgrade` | 升级到最新版本 | 无 | 10 |
| `restart` | 重启应用 | 无 | 8 |
| `client_config_download` | 下载升级客户端配置 | `download_url` | 6 |
| `client_config_upload` | 上传升级客户端配置 | `upload_url` | 6 |
| `app_config_download` | 下载应用程序配置 | `download_url` | 5 |
| `app_config_upload` | 上传应用程序配置 | `upload_url` | 5 |
| `db_upload` | 上传数据库文件 | `upload_url` | 4 |
| `collect_logs` | 收集日志 | `upload_url` | 3 |

**优先级说明：**
- 数字越大优先级越高
- 同优先级按创建时间排序（先创建先执行）

**命令详细说明：**

1. **upgrade** - 版本升级
   - 自动升级到设备所属分组的 target_version
   - 无需指定版本号，由服务器根据分组配置决定
   - 下载 app.bin、app.db、app_config.toml
   - 执行 A/B 分区切换
   - 优先级最高

2. **restart** - 应用重启
   - 重启应用程序
   - 不影响升级客户端运行
   - 不影响系统运行

3. **client_config_download** - 升级客户端配置下发
   - 设备下载服务器端的升级客户端配置
   - 参数：`download_url` - 配置文件下载地址
   - 保存到客户端根目录 client_config.toml
   - 需要重启升级客户端使配置生效

4. **client_config_upload** - 升级客户端配置上传
   - 设备上传当前升级客户端配置到服务器
   - 参数：`upload_url` - 配置文件上传地址
   - 读取客户端根目录 client_config.toml
   - 服务器自动备份历史版本

5. **app_config_download** - 应用程序配置下发
   - 设备下载服务器端的应用程序配置
   - 参数：`download_url` - 配置文件下载地址
   - 保存到当前活动分区 app_config.toml
   - 需要重启应用程序使配置生效

6. **app_config_upload** - 应用程序配置上传
   - 设备上传当前应用程序配置到服务器
   - 参数：`upload_url` - 配置文件上传地址
   - 读取当前活动分区 app_config.toml
   - 服务器自动备份历史版本

7. **db_upload** - 数据库上传
   - 上传设备运行时的 app.db 文件
   - 参数：`upload_url` - 数据库上传地址
   - 用于故障诊断和数据分析
   - 上传到服务器 uploads/database/ 目录
   - 文件名格式：`app.db.YYYY-MM-DD-HHMMSS`

8. **collect_logs** - 日志收集
   - 收集设备日志文件
   - 参数：`upload_url` - 日志上传地址
   - 上传到服务器 uploads/logs/ 目录
   - 文件名格式：`app.log.YYYY-MM-DD-HHMMSS`
   - 支持压缩上传（.gz）

5. **collect_logs** - 日志收集
   - 收集设备日志并上传到服务器
   - 参数：`upload_url` - 日志上传地址
   - 日志文件名格式：`app.log.YYYY-MM-DD-HHMMSS`

6. **db_upload** - 数据库上传
   - 上传设备运行时保存的 app.db 文件
   - 参数：`upload_url` - 数据库上传地址
   - 数据库文件名格式：`app.db.YYYY-MM-DD-HHMMSS`
   - 服务器保留最近 1000 个数据库文件

#### 10.4 命令执行确认

设备执行命令后需要回报结果：

```http
POST /api/command/ack
```

**请求体：**

```json
{
  "device_id": "device-001",
  "command_id": "cmd-001",
  "status": "success",
  "message": "配置下载成功",
  "executed_at": "2026-03-27T10:01:00Z",
  "details": {
    "file_size": 1024,
    "checksum": "abc123..."
  }
}
```

**状态值：**
- `success` - 执行成功
- `failed` - 执行失败
- `timeout` - 执行超时
- `skipped` - 跳过执行

#### 10.5 命令队列存储

**内存存储（简单场景）：**

```go
type CommandQueue struct {
    commands map[string][]Command  // device_id -> commands
    mu       sync.RWMutex
}

type Command struct {
    ID        string
    DeviceID  string
    Type      string
    Params    map[string]interface{}
    Priority  int
    Status    string  // pending, sent, success, failed, expired
    CreatedAt time.Time
    SentAt    *time.Time
    ExpiresAt time.Time
}

// 获取待发送的命令（只返回 pending 状态）
func (cq *CommandQueue) GetPendingCommands(deviceID string) []Command {
    cq.mu.Lock()
    defer cq.mu.Unlock()
    
    var pending []Command
    for _, cmd := range cq.commands[deviceID] {
        if cmd.Status == "pending" && time.Now().Before(cmd.ExpiresAt) {
            pending = append(pending, cmd)
        }
    }
    
    // 按优先级排序
    sort.Slice(pending, func(i, j int) bool {
        if pending[i].Priority != pending[j].Priority {
            return pending[i].Priority > pending[j].Priority
        }
        return pending[i].CreatedAt.Before(pending[j].CreatedAt)
    })
    
    return pending
}

// 标记命令为已发送
func (cq *CommandQueue) MarkAsSent(commandIDs []string) {
    cq.mu.Lock()
    defer cq.mu.Unlock()
    
    now := time.Now()
    for deviceID, cmds := range cq.commands {
        for i := range cmds {
            for _, id := range commandIDs {
                if cmds[i].ID == id {
                    cmds[i].Status = "sent"
                    cmds[i].SentAt = &now
                }
            }
        }
        cq.commands[deviceID] = cmds
    }
}

// 更新命令状态（设备回报结果）
func (cq *CommandQueue) UpdateStatus(commandID, status string) {
    cq.mu.Lock()
    defer cq.mu.Unlock()
    
    for deviceID, cmds := range cq.commands {
        for i := range cmds {
            if cmds[i].ID == commandID {
                cmds[i].Status = status
                
                // 如果是终态（success/failed），从队列移除
                if status == "success" || status == "failed" {
                    cq.commands[deviceID] = append(cmds[:i], cmds[i+1:]...)
                }
                return
            }
        }
    }
}
```

**持久化存储（生产环境）：**

```sql
CREATE TABLE device_commands (
    id VARCHAR(64) PRIMARY KEY,
    device_id VARCHAR(64) NOT NULL,
    type VARCHAR(32) NOT NULL,
    params JSON,
    priority INT DEFAULT 0,
    status VARCHAR(32) DEFAULT 'pending',
    created_at TIMESTAMP NOT NULL,
    sent_at TIMESTAMP,
    executed_at TIMESTAMP,
    expires_at TIMESTAMP,
    result TEXT,
    error_message TEXT,
    retry_count INT DEFAULT 0,
    max_retry INT DEFAULT 3,
    FOREIGN KEY (device_id) REFERENCES devices(device_id)
);

CREATE INDEX idx_device_commands_device_id ON device_commands(device_id);
CREATE INDEX idx_device_commands_status ON device_commands(status);
CREATE INDEX idx_device_commands_priority ON device_commands(priority DESC);
CREATE INDEX idx_device_commands_device_status ON device_commands(device_id, status);
```

**查询待发送命令的 SQL：**

```sql
-- 获取设备的待发送命令
SELECT * FROM device_commands
WHERE device_id = ?
  AND status = 'pending'
  AND expires_at > NOW()
ORDER BY priority DESC, created_at ASC;

-- 标记为已发送
UPDATE device_commands
SET status = 'sent', sent_at = NOW()
WHERE id IN (?);

-- 更新命令状态
UPDATE device_commands
SET status = ?, executed_at = NOW(), result = ?
WHERE id = ?;

-- 清理已完成的命令（定期任务）
DELETE FROM device_commands
WHERE status IN ('success', 'failed')
  AND executed_at < NOW() - INTERVAL '7 days';
```

**命令状态：**
- `pending` - 等待发送（可被心跳消费）
- `sent` - 已发送给设备（不会再次下发）
- `success` - 执行成功（终态）
- `failed` - 执行失败（终态）
- `expired` - 已过期（终态）
- `cancelled` - 已取消（终态）

**状态转换规则：**
```
pending → sent → success ✓
pending → sent → failed ✓
pending → expired ✓
pending → cancelled ✓
sent → cancelled ✗ (不允许，已发送无法取消)
```

### 11. 配置文件管理

服务器端支持两种配置文件的双向管理：升级客户端配置和应用程序配置。

#### 11.1 配置文件类型

**1. 升级客户端配置 (client_config.toml)**
- 位置：客户端根目录
- 用途：配置升级客户端自身运行参数
- 管理方式：通过 `client_config_download` 和 `client_config_upload` 命令

**2. 应用程序配置 (app_config.toml)**
- 位置：每个分区目录内
- 用途：配置被管理的应用程序
- 管理方式：通过 `app_config_download` 和 `app_config_upload` 命令

#### 11.2 升级客户端配置下发流程（服务器 → 设备）

管理员更新升级客户端配置，通过命令队列推送给设备。

**流程图：**

```
管理员更新客户端配置
    ↓
POST /api/device/client-config?device_id=device-001
    ↓
服务器保存新配置到 devices/device-001/client_config.toml
服务器备份旧配置到 history/
    ↓
服务器创建 client_config_download 命令
    ↓
命令加入设备队列
    ↓
等待设备心跳
    ↓
设备发送心跳
    ↓
服务器返回 client_config_download 命令
    ↓
设备下载新配置
GET /api/download/client-config?device_id=device-001
    ↓
设备备份当前配置
    ↓
设备应用新配置到根目录 client_config.toml
    ↓
设备重启升级客户端（使配置生效）
    ↓
设备回报执行结果
POST /api/command/ack
```

**触发配置下发：**

```http
POST /api/device/client-config?device_id=device-001
Content-Type: text/plain

[client]
server_url = "http://192.168.1.100:8080"
product_id = "product-a"
device_id = "device-001"
check_interval = 300

[heartbeat]
enabled = true
interval = 60
timeout = 10
retry_count = 3

[storage]
data_dir = "./data"
max_rollback = 3
```

**服务器操作：**
1. 备份当前配置到 `history/client_config.toml.YYYY-MM-DD-HHMMSS`
2. 保存新配置到 `client_config.toml`
3. 创建命令：
```json
{
  "type": "client_config_download",
  "params": {
    "download_url": "/api/download/client-config?device_id=device-001"
  },
  "priority": 6
}
```

#### 11.3 升级客户端配置上传流程（设备 → 服务器）

管理员需要查看设备当前的升级客户端配置，通过命令队列请求设备上传。

**流程图：**

```
管理员请求获取客户端配置
    ↓
POST /api/device/client-config/request?device_id=device-001
    ↓
服务器创建 client_config_upload 命令
    ↓
命令加入设备队列
    ↓
等待设备心跳
    ↓
设备发送心跳
    ↓
服务器返回 client_config_upload 命令
    ↓
设备读取本地 client_config.toml（根目录）
    ↓
设备上传配置
POST /api/device/client-config/upload?device_id=device-001
    ↓
服务器备份旧配置到 history/
服务器保存新配置到 client_config.toml
    ↓
设备回报执行结果
POST /api/command/ack
    ↓
管理员可以查看配置
GET /api/download/client-config?device_id=device-001
```

**触发配置获取：**

```http
POST /api/device/client-config/request?device_id=device-001
```

**服务器创建命令：**
```json
{
  "type": "client_config_upload",
  "params": {
    "upload_url": "/api/device/client-config/upload?device_id=device-001"
  },
  "priority": 6
}
```

#### 11.4 应用程序配置下发流程（服务器 → 设备）

管理员更新应用程序配置，通过命令队列推送给设备。

**流程图：**

```
管理员更新应用配置
    ↓
POST /api/device/app-config?device_id=device-001
    ↓
服务器保存新配置到 devices/device-001/app_config.toml
服务器备份旧配置到 history/
    ↓
服务器创建 app_config_download 命令
    ↓
命令加入设备队列
    ↓
等待设备心跳
    ↓
设备发送心跳
    ↓
服务器返回 app_config_download 命令
    ↓
设备下载新配置
GET /api/download/app-config?device_id=device-001
    ↓
设备备份当前配置
    ↓
设备应用新配置到当前活动分区
    ↓
设备重启应用程序（使配置生效）
    ↓
设备回报执行结果
POST /api/command/ack
```

**触发配置下发：**

```http
POST /api/device/app-config?device_id=device-001
Content-Type: text/plain

[app]
name = "my-app"
debug = false
port = 8080
timeout = 30

[database]
path = "./app.db"
max_connections = 10
```

**服务器操作：**
1. 备份当前配置到 `history/app_config.toml.YYYY-MM-DD-HHMMSS`
2. 保存新配置到 `app_config.toml`
3. 创建命令：
```json
{
  "type": "app_config_download",
  "params": {
    "download_url": "/api/download/app-config?device_id=device-001"
  },
  "priority": 5
}
```

#### 11.5 应用程序配置上传流程（设备 → 服务器）

管理员需要查看设备当前的应用程序配置，通过命令队列请求设备上传。

**流程图：**

```
管理员请求获取应用配置
    ↓
POST /api/device/app-config/request?device_id=device-001
    ↓
服务器创建 app_config_upload 命令
    ↓
命令加入设备队列
    ↓
等待设备心跳
    ↓
设备发送心跳
    ↓
服务器返回 app_config_upload 命令
    ↓
设备读取当前活动分区的 app_config.toml
    ↓
设备上传配置
POST /api/device/app-config/upload?device_id=device-001
    ↓
服务器备份旧配置到 history/
服务器保存新配置到 app_config.toml
    ↓
设备回报执行结果
POST /api/command/ack
    ↓
管理员可以查看配置
GET /api/download/app-config?device_id=device-001
```

**触发配置获取：**

```http
POST /api/device/app-config/request?device_id=device-001
```

**服务器创建命令：**
```json
{
  "type": "app_config_upload",
  "params": {
    "upload_url": "/api/device/app-config/upload?device_id=device-001"
  },
  "priority": 5
}
```

#### 11.6 配置管理 API

**升级客户端配置 API：**

```http
# 下发客户端配置
POST /api/device/client-config?device_id=xxx
Content-Type: text/plain
Body: client_config.toml 内容

# 请求获取客户端配置
POST /api/device/client-config/request?device_id=xxx

# 设备上传客户端配置
POST /api/device/client-config/upload?device_id=xxx
Content-Type: text/plain
Body: client_config.toml 内容

# 下载客户端配置
GET /api/download/client-config?device_id=xxx

# 查看客户端配置历史
GET /api/device/client-config/history?device_id=xxx

# 回滚客户端配置
POST /api/device/client-config/rollback?device_id=xxx
{
  "history_file": "client_config.toml.2026-03-26-120000"
}
```

**应用程序配置 API：**

```http
# 下发应用配置
POST /api/device/app-config?device_id=xxx
Content-Type: text/plain
Body: app_config.toml 内容

# 请求获取应用配置
POST /api/device/app-config/request?device_id=xxx

# 设备上传应用配置
POST /api/device/app-config/upload?device_id=xxx
Content-Type: text/plain
Body: app_config.toml 内容

# 下载应用配置
GET /api/download/app-config?device_id=xxx

# 查看应用配置历史
GET /api/device/app-config/history?device_id=xxx

# 回滚应用配置
POST /api/device/app-config/rollback?device_id=xxx
{
  "history_file": "app_config.toml.2026-03-26-120000"
}
```

#### 11.7 配置文件版本管理

**服务器端目录结构：**

```
devices/device-001/
├── client_config.toml                   # 当前客户端配置
├── app_config.toml                      # 当前应用配置
└── history/                             # 历史版本
    ├── client_config.toml.2026-03-27-100000
    ├── client_config.toml.2026-03-26-120000
    ├── app_config.toml.2026-03-27-100000
    ├── app_config.toml.2026-03-26-120000
    └── app_config.toml.2026-03-25-100000
```

**备份策略：**
- 每次更新配置时自动备份
- 备份文件名格式：`{config_type}.toml.YYYY-MM-DD-HHMMSS`
- 保留最近 30 天的历史版本
- 超过 30 天的自动清理

**配置来源标识（可选）：**

```
client_config.toml.2026-03-27-100000.uploaded    # 设备上传
client_config.toml.2026-03-26-120000.updated     # 管理员更新
app_config.toml.2026-03-27-100000.uploaded       # 设备上传
app_config.toml.2026-03-26-120000.updated        # 管理员更新
```

#### 11.8 配置同步状态

服务器记录设备两种配置的同步状态：

```json
{
  "device_id": "device-001",
  "client_config_status": {
    "server_version": "2026-03-27T10:00:00Z",
    "device_version": "2026-03-26T12:00:00Z",
    "synced": false,
    "last_sync_at": "2026-03-26T12:00:00Z",
    "pending_command": "client_config_download"
  },
  "app_config_status": {
    "server_version": "2026-03-27T11:00:00Z",
    "device_version": "2026-03-27T11:00:00Z",
    "synced": true,
    "last_sync_at": "2026-03-27T11:00:00Z",
    "pending_command": null
  }
}
```

**状态说明：**
- `synced: true` - 设备配置与服务器一致
- `synced: false` - 设备配置与服务器不一致
- `pending_command` - 等待执行的配置命令

#### 11.9 命令类型和优先级

| 命令类型 | 说明 | 优先级 | 影响范围 |
|---------|------|--------|---------|
| `client_config_download` | 下载升级客户端配置 | 6 | 升级客户端 |
| `client_config_upload` | 上传升级客户端配置 | 6 | 升级客户端 |
| `app_config_download` | 下载应用程序配置 | 5 | 应用程序 |
| `app_config_upload` | 上传应用程序配置 | 5 | 应用程序 |
| `upgrade` | 版本升级 | 10 | 应用程序 |
| `restart` | 重启应用 | 8 | 应用程序 |
| `db_upload` | 上传数据库 | 4 | 应用程序 |
| `collect_logs` | 收集日志 | 3 | 应用程序 |

**优先级说明：**
- 数字越大优先级越高
- `client_config_download` 优先级高于 `app_config_download`
- 客户端配置更新需要重启升级客户端
- 应用配置更新只需要重启应用程序

#### 11.1 创建分组

```http
POST /api/groups
```

**请求体：**

```json
{
  "group_id": "new-group",
  "name": "新分组",
  "description": "测试分组",
  "product_id": "product-a",
  "target_version": "1.0.0",
  "auto_upgrade": true
}
```

#### 11.2 更新分组

```http
PUT /api/groups/stable
```

**请求体：**

```json
{
  "target_version": "1.0.1",
  "auto_upgrade": true
}
```

#### 11.3 添加设备到分组

```http
POST /api/groups/stable/devices
```

**请求体：**

```json
{
  "device_ids": ["device-007", "device-008", "device-009"]
}
```

#### 11.4 从分组移除设备

```http
DELETE /api/groups/stable/devices
```

**请求体：**

```json
{
  "device_ids": ["device-007"]
}
```

### 12. 设备文件上传管理

服务器支持设备上传日志和数据库文件，用于故障诊断和数据分析。

#### 12.1 日志文件上传

**触发方式：**

管理员通过命令队列触发日志收集：

```http
POST /api/device/logs/request?device_id=device-001
```

**服务器创建命令：**
```json
{
  "type": "collect_logs",
  "params": {
    "upload_url": "/api/device/uploads/logs?device_id=device-001"
  },
  "priority": 3
}
```

**设备上传日志：**

```http
POST /api/device/uploads/logs?device_id=device-001
Content-Type: application/gzip

[日志文件二进制内容]
```

**服务器保存：**
- 路径：`data/devices/device-001/uploads/logs/`
- 文件名：`app.log.YYYY-MM-DD-HHMMSS.gz`
- 自动备份，保留 30 天

#### 12.2 数据库文件上传

**触发方式：**

管理员通过命令队列触发数据库上传：

```http
POST /api/device/db/request?device_id=device-001
```

**服务器创建命令：**
```json
{
  "type": "db_upload",
  "params": {
    "upload_url": "/api/device/uploads/db?device_id=device-001"
  },
  "priority": 4
}
```

**设备上传数据库：**

```http
POST /api/device/uploads/db?device_id=device-001
Content-Type: application/octet-stream

[数据库文件二进制内容]
```

**服务器保存：**
- 路径：`data/devices/device-001/uploads/database/`
- 文件名：`app.db.YYYY-MM-DD-HHMMSS`
- 自动备份，保留 30 天

#### 12.3 查看上传文件列表

**查看日志文件列表：**

```http
GET /api/device/uploads/logs?device_id=device-001
```

**响应示例：**

```json
{
  "device_id": "device-001",
  "files": [
    {
      "filename": "app.log.2026-03-27-100000.gz",
      "size": 1048576,
      "uploaded_at": "2026-03-27T10:00:00Z",
      "path": "uploads/logs/app.log.2026-03-27-100000.gz"
    },
    {
      "filename": "app.log.2026-03-26-120000.gz",
      "size": 987654,
      "uploaded_at": "2026-03-26T12:00:00Z",
      "path": "uploads/logs/app.log.2026-03-26-120000.gz"
    }
  ],
  "total_size": 2036230,
  "total_count": 2
}
```

**查看数据库文件列表：**

```http
GET /api/device/uploads/db?device_id=device-001
```

**响应示例：**

```json
{
  "device_id": "device-001",
  "files": [
    {
      "filename": "app.db.2026-03-27-100000",
      "size": 5242880,
      "uploaded_at": "2026-03-27T10:00:00Z",
      "path": "uploads/database/app.db.2026-03-27-100000"
    },
    {
      "filename": "app.db.2026-03-26-120000",
      "size": 5120000,
      "uploaded_at": "2026-03-26T12:00:00Z",
      "path": "uploads/database/app.db.2026-03-26-120000"
    }
  ],
  "total_size": 10362880,
  "total_count": 2
}
```

#### 12.4 下载上传的文件

**下载日志文件：**

```http
GET /api/device/uploads/logs/app.log.2026-03-27-100000.gz?device_id=device-001
```

**下载数据库文件：**

```http
GET /api/device/uploads/db/app.db.2026-03-27-100000?device_id=device-001
```

#### 12.5 删除上传的文件

**删除日志文件：**

```http
DELETE /api/device/uploads/logs/app.log.2026-03-26-120000.gz?device_id=device-001
```

**删除数据库文件：**

```http
DELETE /api/device/uploads/db/app.db.2026-03-26-120000?device_id=device-001
```

#### 12.6 文件管理策略

**自动清理：**
- 保留期限：30 天
- 每天凌晨 2:00 执行清理任务
- 删除超过 30 天的文件

**文件大小限制：**
- 单个日志文件：最大 50MB（压缩后）
- 单个数据库文件：最大 100MB
- 设备总存储配额：1GB

**压缩策略：**
- 日志文件：强制 gzip 压缩
- 数据库文件：不压缩（保持原始格式）

**安全控制：**
- 只允许设备上传自己的文件
- 只允许管理员下载和删除文件
- 文件名必须符合规范格式
- 防止路径遍历攻击

#### 12.7 批量操作

**批量请求日志：**

```http
POST /api/groups/stable/logs/request
```

**功能：**
- 为该组所有设备创建 collect_logs 命令
- 设备陆续上传日志文件

**批量请求数据库：**

```http
POST /api/groups/stable/db/request
```

**功能：**
- 为该组所有设备创建 db_upload 命令
- 设备陆续上传数据库文件

### 13. 分组管理操作

#### 12.1 创建分组

```http
POST /api/groups
```

**请求体：**

```json
{
  "group_id": "new-group",
  "name": "新分组",
  "description": "测试分组",
  "product_id": "product-a",
  "target_version": "1.0.0",
  "auto_upgrade": true
}
```

#### 12.2 更新分组

```http
PUT /api/groups/stable
```

**请求体：**

```json
{
  "target_version": "1.0.1",
  "auto_upgrade": true
}
```

**自动触发：**
- 更新分组的 target_version 后
- 服务器自动为该组所有设备创建 upgrade 命令
- 设备下次心跳时收到升级命令

#### 12.3 添加设备到分组

```http
POST /api/groups/stable/devices
```

**请求体：**

```json
{
  "device_ids": ["device-007", "device-008", "device-009"]
}
```

#### 12.4 从分组移除设备

```http
DELETE /api/groups/stable/devices
```

**请求体：**

```json
{
  "device_ids": ["device-007"]
}
```

#### 12.5 批量操作

**批量下发配置：**

```http
POST /api/groups/stable/config
Content-Type: text/plain

[app]
name = "my-app"
timeout = 30
```

**功能：**
- 为该组所有设备更新配置
- 为每个设备创建 config_download 命令

**批量升级：**

```http
POST /api/groups/stable/upgrade
{
  "target_version": "1.0.1"
}
```

**功能：**
- 更新分组的 target_version
- 为该组所有设备创建 upgrade 命令

### 14. 命令管理 API

#### 13.1 查看设备命令队列

```http
GET /api/device/commands?device_id=device-001
```

**响应示例：**

```json
{
  "device_id": "device-001",
  "pending_commands": [
    {
      "id": "cmd-001",
      "type": "config_download",
      "priority": 5,
      "status": "pending",
      "created_at": "2026-03-27T10:00:00Z",
      "expires_at": "2026-03-27T11:00:00Z"
    },
    {
      "id": "cmd-002",
      "type": "upgrade",
      "priority": 10,
      "status": "pending",
      "created_at": "2026-03-27T10:05:00Z"
    }
  ],
  "history_commands": [
    {
      "id": "cmd-000",
      "type": "restart",
      "status": "success",
      "executed_at": "2026-03-27T09:00:00Z"
    }
  ]
}
```

#### 13.2 取消命令

```http
DELETE /api/command/cmd-001
```

**功能：**
- 取消等待执行的命令
- 已发送或已执行的命令无法取消

#### 13.3 重试失败命令

```http
POST /api/command/cmd-001/retry
```

**功能：**
- 重新将失败的命令加入队列
- 重置重试计数

#### 13.4 清空设备命令队列

```http
DELETE /api/device/commands?device_id=device-001
```

**功能：**
- 清空该设备所有等待执行的命令
- 已执行的命令不受影响

### 15. 最佳实践

1. **设备 ID 生成**
   - 使用 MAC 地址或硬件序列号生成唯一 ID
   - 首次启动时生成并持久化
   - 格式：`device-{产品类型}-{序列号}`

2. **心跳间隔设置**
   - 正常情况：60 秒
   - 更新中：30 秒（更频繁监控）
   - 错误状态：15 秒（快速响应）
   - 根据网络状况动态调整

3. **失败重试策略**
   - 心跳失败后立即重试
   - 使用指数退避算法
   - 最多重试 3 次
   - 记录失败日志

4. **数据安全**
   - 使用 HTTPS 传输心跳数据
   - 对敏感信息加密
   - 验证设备身份（使用 token 或证书）

5. **性能优化**
   - 批量处理心跳请求
   - 使用连接池
   - 异步处理心跳数据
   - 定期清理过期设备数据

6. **监控告警**
   - 设备离线告警
   - 版本分布异常告警
   - 心跳失败率告警
   - 设备资源使用告警

## 状态机

### 分区状态（客户端）

```
┌──────────┐
│ inactive │ 初始状态
└─────┬────┘
      │ 开始下载
      ▼
┌──────────┐
│ updating │ 下载中
└─────┬────┘
      │ 下载完成
      ▼
┌──────────┐
│  ready   │ 准备就绪
└─────┬────┘
      │ 切换分区
      ▼
┌──────────┐
│  active  │ 活动运行
└──────────┘
      │ 启动失败
      ▼
┌──────────┐
│ invalid  │ 无效状态
└──────────┘
```

## 并发控制

### 客户端

客户端使用读写锁（sync.RWMutex）保护元数据：

```go
type Manager struct {
    metadata *Metadata
    mu       sync.RWMutex
}

// 读操作
func (m *Manager) GetMetadata() *Metadata {
    m.mu.RLock()
    defer m.mu.RUnlock()
    return m.metadata
}

// 写操作
func (m *Manager) SwitchPartition(partition string) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    // ... 修改元数据
}
```

### 服务器端

服务器端无状态，只提供文件下载服务，支持并发访问。

## 安全机制

### 1. 文件校验

- 使用 SHA256 计算文件校验和
- 客户端下载后验证完整性
- 防止文件损坏或篡改

### 2. 原子操作（客户端）

- 使用软链接切换分区（原子操作）
- 元数据写入使用临时文件 + 重命名
- 保证操作的原子性

### 3. 回滚保护（客户端）

- 限制最大回滚次数
- 防止无限回滚循环
- 记录回滚历史

### 4. 版本验证（客户端）

- 比较版本号，只升级到更高版本
- 防止降级攻击
- 记录版本历史

## 性能优化

### 服务器端

- 静态编译，无外部依赖
- 可执行文件 < 5MB
- 运行内存 < 10MB
- 支持并发下载
- 文件流式传输

### 客户端

- 静态编译，无外部依赖
- 可执行文件 < 10MB
- 运行内存 < 15MB
- CPU 占用极低
- 支持断点续传
- 最小化磁盘写入

## 扩展性

### 1. 支持多应用（客户端）

客户端可以扩展为管理多个应用：

```
data/
├── app1/
│   ├── partition_a/
│   └── partition_b/
├── app2/
│   ├── partition_a/
│   └── partition_b/
```

### 2. 增量更新

可以添加差分更新功能：
- 只下载变化的部分
- 减少网络传输
- 加快更新速度

### 3. 版本管理（服务器端）

服务器可以保留多个历史版本和多个产品：

**多产品多版本管理：**
```
data/products/
├── product-a/
│   ├── 0.9.0/
│   │   ├── app.bin
│   │   └── app.db
│   ├── 1.0.0/
│   │   ├── app.bin
│   │   └── app.db
│   └── 1.0.1/
│       ├── app.bin
│       └── app.db
├── product-b/
│   ├── 2.0.0/
│   │   ├── app.bin
│   │   └── app.db
│   └── 2.0.1/
│       ├── app.bin
│       └── app.db
```

**设备配置管理：**
```
data/devices/
├── device-001/
│   ├── config.toml              # 当前配置
│   └── history/                 # 历史版本
│       ├── config.toml.2026-03-26-120000
│       ├── config.toml.2026-03-25-100000
│       └── config.toml.2026-03-24-090000
├── device-002/
│   ├── config.toml
│   └── history/
```

**功能：**
- 支持客户端回滚到任意版本
- 版本对比和查询
- 版本发布管理
- 多产品独立版本管理
- 设备配置独立管理和历史追溯

### 4. 多服务器支持（客户端）

客户端可以配置多个服务器地址：
- 主服务器 + 备用服务器
- 自动故障切换
- 负载均衡

## 客户端配置文件管理

### 1. 配置文件分离

客户端采用双配置文件设计，将升级客户端配置和应用程序配置分离：

#### 1.1 升级客户端配置 (client_config.toml)

**位置：** 客户端根目录

**用途：** 配置升级客户端自身的运行参数

**特点：**
- 固定位置，不随升级变化
- 手动修改或通过远程管理推送
- 控制升级行为、心跳、日志等

**示例：**
```toml
[client]
server_url = "http://192.168.1.100:8080"
product_id = "product-a"
device_id = "device-001"
device_name = "测试设备 001"
check_interval = 300

[heartbeat]
enabled = true
interval = 60
timeout = 10
retry_count = 3
retry_interval = 5

[storage]
data_dir = "./data"
max_rollback = 3

[logging]
level = "info"
output = "stdout"
log_file = "./logs/client.log"
```

#### 1.2 应用程序配置 (app_config.toml)

**位置：** 每个分区目录内（partition_a/app_config.toml, partition_b/app_config.toml）

**用途：** 配置被管理的应用程序

**特点：**
- 每个分区独立维护
- 随版本升级自动更新
- 支持远程推送更新
- 应用程序读取当前活动分区的配置

**示例：**
```toml
[app]
name = "my-app"
version = "1.0.0"
debug = false
log_level = "info"
port = 8080

[database]
path = "./app.db"
max_connections = 10
timeout = 30

[features]
enable_api = true
enable_web = true
enable_mqtt = false
```

### 2. 配置文件生命周期

#### 2.1 客户端配置生命周期

```
首次部署
  ↓
手动创建 client_config.toml
  ↓
客户端启动，读取配置
  ↓
运行期间保持不变
  ↓
需要修改时：
  ├─ 手动编辑文件
  └─ 或通过远程管理推送
  ↓
重启客户端生效
```

#### 2.2 应用配置生命周期

```
版本发布
  ↓
服务器存储 app_config.toml 模板
  ↓
客户端升级
  ↓
下载新版本的 app_config.toml 到非活动分区
  ↓
切换分区
  ↓
应用程序读取新分区的 app_config.toml
  ↓
运行期间可通过 config_download 命令更新
```

### 3. 配置更新机制

#### 3.1 升级时自动更新

升级流程中会下载三个文件到非活动分区：

```
下载 app.bin
  ↓
下载 app.db
  ↓
下载 app_config.toml（如果存在）
  ↓
验证文件完整性（SHA256）
  ↓
切换分区
  ↓
应用程序使用新配置启动
```

#### 3.2 独立配置推送

通过命令队列独立更新应用配置，不需要升级版本：

```
管理员触发配置更新
  ↓
服务器创建 config_download 命令
  ↓
设备心跳时接收命令
  ↓
下载新的 app_config.toml
  ↓
保存到当前活动分区
  ↓
重启应用程序
  ↓
应用程序使用新配置
```

### 4. 服务器端配置管理

#### 4.1 产品级配置模板

存储在产品版本目录，所有设备共享：

```
data/products/
├── product-a/
│   ├── 1.0.0/
│   │   ├── app.bin
│   │   ├── app.db
│   │   └── app_config.toml      # 产品级配置模板
│   └── 1.0.1/
│       ├── app.bin
│       ├── app.db
│       └── app_config.toml
```

**特点：**
- 随版本发布
- 包含版本相关的默认配置
- 所有设备共享

#### 4.2 设备级配置定制

存储在设备目录，每个设备独立：

```
data/devices/
├── device-001/
│   ├── app_config.toml          # 设备定制配置
│   └── history/
│       ├── app_config.toml.2026-03-27-100000
│       └── app_config.toml.2026-03-26-120000
```

**特点：**
- 设备特定配置
- 支持历史版本管理
- 可以覆盖产品级配置

#### 4.3 配置合并策略

客户端可以实现配置合并逻辑：

```
1. 读取产品级配置（app_config.toml from products/）
2. 读取设备级配置（app_config.toml from devices/）
3. 合并配置（设备级覆盖产品级）
4. 应用最终配置
```

**示例：**

产品级配置：
```toml
[app]
port = 8080
debug = false
timeout = 30
```

设备级配置：
```toml
[app]
port = 9090        # 覆盖产品级配置
debug = true       # 覆盖产品级配置
# timeout 使用产品级默认值 30
```

最终配置：
```toml
[app]
port = 9090
debug = true
timeout = 30
```

### 5. API 接口

#### 5.1 下载应用配置

```http
# 下载产品级配置模板
GET /api/download/app-config?product_id=product-a&version=1.0.0

# 下载设备级定制配置
GET /api/download/app-config?device_id=device-001
```

#### 5.2 上传应用配置

```http
# 设备上传当前应用配置
POST /api/device/app-config/upload?device_id=device-001
Content-Type: text/plain

[app]
name = "my-app"
port = 8080
```

#### 5.3 更新设备配置

```http
# 管理员更新设备配置（触发 config_download 命令）
POST /api/device/app-config?device_id=device-001
Content-Type: text/plain

[app]
name = "my-app"
port = 9090
debug = true
```

### 6. 最佳实践

#### 6.1 配置分层

- **产品级配置：** 版本相关的通用配置
- **设备级配置：** 设备特定的定制配置
- **环境变量：** 敏感信息（密码、密钥等）

#### 6.2 配置版本管理

- 产品级配置随版本发布，使用版本号管理
- 设备级配置保留历史版本，支持回滚
- 配置变更记录审计日志

#### 6.3 配置更新策略

- 小范围配置变更：使用 config_download 命令独立推送
- 大范围配置变更：随版本升级一起发布
- 紧急配置修复：优先级高的 config_download 命令

#### 6.4 配置安全

- 敏感信息不要写入配置文件
- 使用环境变量或密钥管理系统
- 配置文件权限控制（只读）
- 配置变更审计

### 7. 故障处理

#### 7.1 配置文件损坏

```
应用启动失败
  ↓
检测到配置文件损坏
  ↓
尝试从备份恢复
  ↓
如果无法恢复，使用默认配置
  ↓
记录错误日志
  ↓
通知管理员
```

#### 7.2 配置更新失败

```
接收 config_download 命令
  ↓
下载新配置失败
  ↓
重试 3 次
  ↓
仍然失败
  ↓
保持当前配置
  ↓
回报命令执行失败
  ↓
管理员手动介入
```

## 故障处理

### 服务器端

#### 1. 服务故障

- 健康检查接口
- 自动重启机制
- 日志记录

### 客户端

#### 1. 网络故障

- 下载失败自动重试
- 支持断点续传
- 超时自动放弃
- 切换备用服务器

#### 2. 磁盘故障

- 检查磁盘空间
- 写入失败回滚
- 保护元数据完整性

#### 3. 应用崩溃

- 启动超时检测
- 自动回滚到旧版本
- 记录失败日志

## 监控和日志

### 服务器端

#### 1. 健康检查

```bash
GET /health
```

#### 2. 版本查询

```bash
GET /api/version
```

#### 3. 日志记录

- 使用 Gin 框架的日志中间件
- 记录所有 API 请求
- 记录错误和异常

### 客户端

#### 1. 升级日志

- 记录每次升级操作
- 记录下载进度
- 记录错误和回滚

#### 2. 状态查询

- 查询当前分区状态
- 查询版本信息
- 查询升级历史

## 最佳实践

### 服务器端

1. **定期备份**应用文件
2. **监控磁盘空间**，确保有足够空间
3. **使用 HTTPS** 保护传输安全
4. **限制访问 IP**，只允许可信来源
5. **版本管理**，保留历史版本以支持回滚
6. **监控设备状态**，及时发现离线设备
7. **记录心跳日志**，分析设备行为
8. **设置告警规则**，异常情况及时通知
9. **定期清理**过期设备数据
10. **提供统计报表**，了解设备分布和版本情况

### 客户端

1. **定期备份** partition.json
2. **监控磁盘空间**，确保有足够空间存储两个分区
3. **定期检查更新**，保持应用最新
4. **测试回滚**机制，确保可靠性
5. **监控升级状态**，及时发现问题
6. **配置重试策略**，应对网络不稳定
7. **保持心跳连接**，确保服务器能监控设备状态
8. **上报准确信息**，包括版本、状态、资源使用情况
9. **处理服务器命令**，及时响应远程指令
10. **记录心跳日志**，便于故障排查

## 技术栈

### 服务器端

- **语言**: Go 1.21+
- **Web 框架**: Gin
- **配置解析**: go-toml/v2
- **加密**: crypto/sha256

### 客户端

- **语言**: Go 1.21+
- **HTTP 客户端**: net/http
- **配置解析**: go-toml/v2
- **加密**: crypto/sha256
- **并发**: sync.RWMutex
- **文件操作**: os, io, path/filepath

## 系统要求

### 服务器端

- 任意架构（x86_64, ARM32, ARM64 等）
- Linux 内核 3.x+
- 磁盘空间 > 50MB
- 内存 > 16MB
- 网络连接

### 客户端

- ARM32 架构（ARMv7）
- Linux 内核 3.x+
- 磁盘空间 > 100MB（需要存储两个分区）
- 内存 > 32MB
- 网络连接
