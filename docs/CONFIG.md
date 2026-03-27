# 服务器配置文档 (config.toml)

## 概述

本文档详细说明了升级管理服务器的配置文件 `config.toml` 的所有参数及其用途。配置文件采用 TOML 格式，支持多产品管理、设备分组、命令队列、文件管理等功能。

## 配置文件结构

配置文件分为以下几个主要部分：

1. 服务器基础配置 (`[server]`)
2. 存储配置 (`[storage]`)
3. 安全配置 (`[security]`)
4. 设备管理配置 (`[device_management]`)
5. 命令队列配置 (`[command_queue]`)
6. 文件管理配置 (`[file_management]`)
7. 产品配置 (`[[products]]`)
8. 设备分组配置 (`[[device_groups]]`)
9. 日志配置 (`[logging]`)
10. 数据库配置 (`[database]`)
11. 监控和统计配置 (`[monitoring]`)
12. 性能优化配置 (`[performance]`)
13. 通知配置 (`[notification]`)

---

## 1. 服务器基础配置 [server]

控制 HTTP 服务器的基本行为。

```toml
[server]
port = 8080                      # 服务监听端口
host = "0.0.0.0"                 # 监听地址，0.0.0.0 表示监听所有网络接口
read_timeout = 30                # HTTP 读取超时时间（秒）
write_timeout = 30               # HTTP 写入超时时间（秒）
max_header_bytes = 1048576       # 最大请求头大小（字节，默认 1MB）
```

**参数说明：**

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `port` | int | 8080 | 服务监听端口，建议使用 1024 以上端口 |
| `host` | string | "0.0.0.0" | 监听地址，"0.0.0.0" 表示所有接口，"127.0.0.1" 仅本地 |
| `read_timeout` | int | 30 | 读取请求超时时间（秒） |
| `write_timeout` | int | 30 | 写入响应超时时间（秒） |
| `max_header_bytes` | int | 1048576 | 最大请求头大小（字节） |

---

## 2. 存储配置 [storage]

定义数据存储的目录结构和策略。

```toml
[storage]
data_dir = "./data"              # 数据根目录
products_dir = "products"        # 产品文件目录（相对于 data_dir）
devices_dir = "devices"          # 设备配置目录（相对于 data_dir）
max_rollback = 3                 # 客户端最大回滚次数
```

**参数说明：**

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `data_dir` | string | "./data" | 数据根目录，存储所有产品和设备数据 |
| `products_dir` | string | "products" | 产品文件子目录，存储 app.bin 和 app.db |
| `devices_dir` | string | "devices" | 设备配置子目录，存储设备配置和上传文件 |
| `max_rollback` | int | 3 | 客户端允许的最大回滚次数，防止无限回滚 |

**目录结构示例：**

```
./data/
├── products/
│   ├── product-a/
│   │   ├── 1.0.0/
│   │   │   ├── app.bin
│   │   │   └── app.db
│   │   └── 1.0.1/
│   │       ├── app.bin
│   │       └── app.db
│   └── product-b/
│       └── 2.0.0/
│           ├── app.bin
│           └── app.db
└── devices/
    ├── device-001/
    │   ├── config.toml
    │   ├── history/
    │   └── uploads/
    └── device-002/
        ├── config.toml
        ├── history/
        └── uploads/
```

---

## 3. 安全配置 [security]

控制访问权限和安全策略。

```toml
[security]
upload_token = "your-secret-token-change-me"  # 上传令牌（必须修改！）
enable_https = false             # 是否启用 HTTPS
cert_file = ""                   # SSL 证书文件路径
key_file = ""                    # SSL 密钥文件路径
allowed_ips = []                 # 允许访问的 IP 列表（空表示不限制）
```

**参数说明：**

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `upload_token` | string | - | 上传文件时的认证令牌，**必须修改为强随机字符串** |
| `enable_https` | bool | false | 是否启用 HTTPS 加密传输 |
| `cert_file` | string | "" | SSL 证书文件路径（启用 HTTPS 时必填） |
| `key_file` | string | "" | SSL 私钥文件路径（启用 HTTPS 时必填） |
| `allowed_ips` | array | [] | IP 白名单，空数组表示不限制 |

**安全建议：**

1. **生成强随机令牌：**
   ```bash
   openssl rand -hex 32
   ```

2. **启用 HTTPS（生产环境）：**
   ```toml
   enable_https = true
   cert_file = "/path/to/cert.pem"
   key_file = "/path/to/key.pem"
   ```

3. **限制访问 IP（可选）：**
   ```toml
   allowed_ips = ["192.168.1.0/24", "10.0.0.100"]
   ```

---

## 4. 设备管理配置 [device_management]

控制设备心跳、在线状态检测等功能。

```toml
[device_management]
heartbeat_timeout = 180          # 心跳超时时间（秒），超过此时间视为离线
heartbeat_check_interval = 30    # 心跳检查间隔（秒）
default_heartbeat_interval = 60  # 默认心跳间隔（秒）
max_devices = 10000              # 最大设备数量
device_id_pattern = "^device-[a-zA-Z0-9-]+$"  # 设备 ID 格式验证正则
```

**参数说明：**

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `heartbeat_timeout` | int | 180 | 心跳超时时间（秒），超过此时间未收到心跳则标记为离线 |
| `heartbeat_check_interval` | int | 30 | 服务器检查设备心跳超时的间隔（秒） |
| `default_heartbeat_interval` | int | 60 | 建议客户端使用的心跳间隔（秒） |
| `max_devices` | int | 10000 | 系统支持的最大设备数量 |
| `device_id_pattern` | string | - | 设备 ID 格式验证正则表达式 |

**心跳机制说明：**

- 客户端每 60 秒发送一次心跳
- 服务器每 30 秒检查一次设备状态
- 超过 180 秒未收到心跳，设备标记为离线
- 建议：`heartbeat_timeout` ≥ 3 × `default_heartbeat_interval`

---

## 5. 命令队列配置 [command_queue]

控制远程命令下发和管理。

```toml
[command_queue]
default_command_timeout = 3600   # 命令默认过期时间（秒）
max_pending_commands = 100       # 单个设备最大待处理命令数
command_cleanup_interval = 3600  # 命令清理间隔（秒）
command_history_retention = 7    # 命令历史保留天数
```

**参数说明：**

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `default_command_timeout` | int | 3600 | 命令默认过期时间（秒），超时未执行则标记为过期 |
| `max_pending_commands` | int | 100 | 单个设备队列中最大待处理命令数 |
| `command_cleanup_interval` | int | 3600 | 清理已完成命令的间隔（秒） |
| `command_history_retention` | int | 7 | 命令历史记录保留天数 |

**命令状态流转：**

```
pending（等待发送）→ sent（已发送）→ success/failed（终态）
pending → expired（超时）
pending → cancelled（取消）
```

**支持的命令类型：**

| 命令类型 | 优先级 | 说明 |
|---------|--------|------|
| `upgrade` | 10 | 版本升级 |
| `restart` | 8 | 重启应用 |
| `config_download` | 5 | 下载配置 |
| `config_upload` | 5 | 上传配置 |
| `db_upload` | 4 | 上传数据库 |
| `collect_logs` | 3 | 收集日志 |

---

## 6. 文件管理配置 [file_management]

控制配置文件、日志文件、数据库文件的管理策略。

```toml
[file_management]
# 配置文件管理
config_history_retention = 30    # 配置历史保留天数
max_config_history = 100         # 单个设备最大配置历史数量

# 日志文件管理
log_file_max_size = 52428800     # 单个日志文件最大大小（字节，50MB）
log_retention_days = 30          # 日志保留天数
log_compression = true           # 是否要求压缩日志（gzip）

# 数据库文件管理
db_file_max_size = 104857600     # 单个数据库文件最大大小（字节，100MB）
db_retention_days = 30           # 数据库文件保留天数
max_db_files_per_device = 1000   # 单个设备最大数据库文件数量

# 设备存储配额
device_storage_quota = 1073741824  # 单个设备总存储配额（字节，1GB）

# 文件清理
cleanup_schedule = "0 2 * * *"   # 清理任务执行时间（cron 格式）
enable_auto_cleanup = true       # 是否启用自动清理
```

**参数说明：**

### 配置文件管理

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `config_history_retention` | int | 30 | 配置历史保留天数 |
| `max_config_history` | int | 100 | 单个设备最大配置历史文件数量 |

### 日志文件管理

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `log_file_max_size` | int | 52428800 | 单个日志文件最大大小（字节） |
| `log_retention_days` | int | 30 | 日志文件保留天数 |
| `log_compression` | bool | true | 是否要求客户端上传压缩日志 |

### 数据库文件管理

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `db_file_max_size` | int | 104857600 | 单个数据库文件最大大小（字节） |
| `db_retention_days` | int | 30 | 数据库文件保留天数 |
| `max_db_files_per_device` | int | 1000 | 单个设备最大数据库文件数量 |

### 存储配额和清理

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `device_storage_quota` | int | 1073741824 | 单个设备总存储配额（字节） |
| `cleanup_schedule` | string | "0 2 * * *" | 清理任务执行时间（cron 格式） |
| `enable_auto_cleanup` | bool | true | 是否启用自动清理过期文件 |

**Cron 格式说明：**

```
* * * * *
│ │ │ │ │
│ │ │ │ └─ 星期几 (0-6, 0=周日)
│ │ │ └─── 月份 (1-12)
│ │ └───── 日期 (1-31)
│ └─────── 小时 (0-23)
└───────── 分钟 (0-59)
```

**示例：**
- `"0 2 * * *"` - 每天凌晨 2:00
- `"0 */6 * * *"` - 每 6 小时
- `"0 0 * * 0"` - 每周日凌晨

---

## 7. 产品配置 [[products]]

定义系统支持的产品列表。使用数组表（`[[products]]`）支持多个产品。

```toml
[[products]]
id = "product-a"                 # 产品唯一标识符
name = "产品 A"                  # 产品显示名称
description = "主要产品线"        # 产品描述
version = "1.0.0"                # 当前最新版本
enabled = true                   # 是否启用该产品
auto_upgrade = true              # 是否允许自动升级

[[products]]
id = "product-b"
name = "产品 B"
description = "备用产品线"
version = "2.0.0"
enabled = true
auto_upgrade = false

[[products]]
id = "product-c"
name = "产品 C"
description = "测试产品"
version = "0.9.0-beta"
enabled = false                  # 禁用的产品不会出现在产品列表中
auto_upgrade = false
```

**参数说明：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `id` | string | 是 | 产品唯一标识符，用于 API 查询和文件路径 |
| `name` | string | 是 | 产品显示名称 |
| `description` | string | 否 | 产品描述信息 |
| `version` | string | 是 | 当前最新版本号 |
| `enabled` | bool | 是 | 是否启用该产品 |
| `auto_upgrade` | bool | 是 | 是否允许自动升级（影响分组行为） |

**产品文件存储结构：**

```
data/products/
├── product-a/
│   ├── 1.0.0/
│   │   ├── app.bin              # 应用程序二进制
│   │   └── app.db               # 应用数据库模板
│   ├── 1.0.1/
│   │   ├── app.bin
│   │   └── app.db
│   └── 1.1.0/
│       ├── app.bin
│       └── app.db
└── product-b/
    └── 2.0.0/
        ├── app.bin
        └── app.db
```

**使用场景：**

1. **多设备类型：** 不同硬件运行不同产品
2. **测试和生产：** 同时提供测试版和生产版
3. **灰度发布：** 逐步推送新版本

**版本号规范：**

建议遵循语义化版本规范（Semantic Versioning）：
- 格式：`major.minor.patch`
- 示例：`1.0.0`, `1.2.3`, `2.0.0-beta`

---

## 8. 设备分组配置 [[device_groups]]

定义设备分组策略，支持灰度发布和版本管理。使用数组表（`[[device_groups]]`）支持多个分组。

```toml
[[device_groups]]
group_id = "stable"              # 分组唯一标识符
name = "稳定组"                  # 分组显示名称
description = "生产环境设备"      # 分组描述
product_id = "product-a"         # 关联的产品 ID
target_version = "1.0.0"         # 该组设备的目标版本
auto_upgrade = true              # 是否自动升级
devices = [                      # 设备 ID 列表
    "device-001",
    "device-002",
    "device-003"
]

[[device_groups]]
group_id = "canary"
name = "金丝雀组"
description = "灰度发布设备（10%）"
product_id = "product-a"
target_version = "1.1.0"         # 新版本先在这个组测试
auto_upgrade = true
devices = [
    "device-004",
    "device-005"
]

[[device_groups]]
group_id = "beta"
name = "测试组"
description = "内部测试设备"
product_id = "product-a"
target_version = "1.2.0-beta"
auto_upgrade = false             # 手动触发升级
devices = ["device-006"]

[[device_groups]]
group_id = "region-east"
name = "华东区域"
description = "华东地区设备"
product_id = "product-b"
target_version = "2.0.0"
auto_upgrade = true
devices = [
    "device-101",
    "device-102",
    "device-103"
]
```

**参数说明：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `group_id` | string | 是 | 分组唯一标识符 |
| `name` | string | 是 | 分组显示名称 |
| `description` | string | 否 | 分组描述信息 |
| `product_id` | string | 是 | 关联的产品 ID，必须在 products 中定义 |
| `target_version` | string | 是 | 该组设备的目标版本号 |
| `auto_upgrade` | bool | 是 | 是否自动升级到目标版本 |
| `devices` | array | 是 | 设备 ID 列表 |

**分组工作机制：**

1. **设备注册：** 设备开机时向服务器注册，服务器根据配置分配分组
2. **版本检查：** 设备心跳时，服务器比较设备当前版本和分组目标版本
3. **自动升级：** 如果 `auto_upgrade = true` 且版本不匹配，服务器下发升级命令
4. **手动升级：** 如果 `auto_upgrade = false`，需要管理员手动触发升级

**灰度发布示例：**

```
阶段 1：新版本发布到 canary 组（10% 设备）
[[device_groups]]
group_id = "canary"
target_version = "1.1.0"
devices = ["device-004", "device-005"]  # 10% 设备

阶段 2：观察 canary 组运行稳定后，升级 stable 组
[[device_groups]]
group_id = "stable"
target_version = "1.1.0"  # 更新目标版本
devices = ["device-001", "device-002", "device-003"]  # 90% 设备
```

**区域部署示例：**

```toml
[[device_groups]]
group_id = "region-east"
name = "华东区域"
target_version = "1.0.1"

[[device_groups]]
group_id = "region-west"
name = "华西区域"
target_version = "1.0.0"

[[device_groups]]
group_id = "region-south"
name = "华南区域"
target_version = "1.1.0-beta"
```

**注意事项：**

1. 一个设备只能属于一个分组
2. 设备 ID 不能在多个分组中重复
3. `target_version` 必须是该产品已发布的版本
4. 修改 `target_version` 后，服务器会自动为该组设备创建升级命令

---

## 9. 日志配置 [logging]

控制服务器日志的输出和管理。

```toml
[logging]
level = "info"                   # 日志级别：debug, info, warn, error
format = "json"                  # 日志格式：json, text
output = "stdout"                # 日志输出：stdout, file, both
log_file = "./logs/server.log"  # 日志文件路径（output 包含 file 时有效）
max_size = 100                   # 单个日志文件最大大小（MB）
max_backups = 10                 # 保留的日志文件数量
max_age = 30                     # 日志文件保留天数
compress = true                  # 是否压缩旧日志文件
```

**参数说明：**

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `level` | string | "info" | 日志级别：debug, info, warn, error |
| `format` | string | "json" | 日志格式：json（结构化）, text（纯文本） |
| `output` | string | "stdout" | 日志输出位置：stdout, file, both |
| `log_file` | string | "./logs/server.log" | 日志文件路径 |
| `max_size` | int | 100 | 单个日志文件最大大小（MB） |
| `max_backups` | int | 10 | 保留的日志文件数量 |
| `max_age` | int | 30 | 日志文件保留天数 |
| `compress` | bool | true | 是否压缩旧日志文件（gzip） |

**日志级别说明：**

| 级别 | 说明 | 使用场景 |
|------|------|---------|
| `debug` | 调试信息 | 开发和调试阶段 |
| `info` | 一般信息 | 生产环境推荐 |
| `warn` | 警告信息 | 只记录警告和错误 |
| `error` | 错误信息 | 只记录错误 |

**日志格式示例：**

JSON 格式：
```json
{"level":"info","time":"2026-03-27T10:00:00Z","msg":"设备心跳","device_id":"device-001","version":"1.0.0"}
```

Text 格式：
```
2026-03-27 10:00:00 INFO 设备心跳 device_id=device-001 version=1.0.0
```

**日志轮转：**

当日志文件达到 `max_size` 时，自动创建新文件：
```
server.log           # 当前日志
server.log.1         # 第一个备份
server.log.2         # 第二个备份
server.log.3.gz      # 压缩的旧日志
```

**推荐配置：**

开发环境：
```toml
[logging]
level = "debug"
format = "text"
output = "stdout"
```

生产环境：
```toml
[logging]
level = "info"
format = "json"
output = "both"
log_file = "/var/log/upgrade-manager/server.log"
max_size = 100
max_backups = 30
max_age = 90
compress = true
```

---

## 10. 数据库配置 [database]

可选配置，用于持久化存储设备信息、命令队列等数据。

```toml
[database]
enabled = false                  # 是否启用数据库（false 使用内存存储）
type = "sqlite"                  # 数据库类型：sqlite, postgres, mysql
connection_string = "./data/upgrade-manager.db"  # 连接字符串
max_open_conns = 25              # 最大打开连接数
max_idle_conns = 5               # 最大空闲连接数
conn_max_lifetime = 300          # 连接最大生命周期（秒）
auto_migrate = true              # 是否自动迁移数据库表结构
```

**参数说明：**

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `enabled` | bool | false | 是否启用数据库，false 使用内存存储 |
| `type` | string | "sqlite" | 数据库类型 |
| `connection_string` | string | - | 数据库连接字符串 |
| `max_open_conns` | int | 25 | 最大打开连接数 |
| `max_idle_conns` | int | 5 | 最大空闲连接数 |
| `conn_max_lifetime` | int | 300 | 连接最大生命周期（秒） |
| `auto_migrate` | bool | true | 是否自动创建/更新表结构 |

**连接字符串示例：**

SQLite：
```toml
type = "sqlite"
connection_string = "./data/upgrade-manager.db"
```

PostgreSQL：
```toml
type = "postgres"
connection_string = "host=localhost port=5432 user=postgres password=secret dbname=upgrade_manager sslmode=disable"
```

MySQL：
```toml
type = "mysql"
connection_string = "user:password@tcp(localhost:3306)/upgrade_manager?charset=utf8mb4&parseTime=True"
```

**内存存储 vs 数据库存储：**

| 特性 | 内存存储 | 数据库存储 |
|------|---------|-----------|
| 性能 | 高 | 中 |
| 持久化 | 否（重启丢失） | 是 |
| 适用场景 | 小规模、测试 | 生产环境 |
| 设备数量 | < 100 | 无限制 |

**推荐配置：**

小规模部署（< 100 设备）：
```toml
[database]
enabled = false  # 使用内存存储
```

生产环境（> 100 设备）：
```toml
[database]
enabled = true
type = "sqlite"
connection_string = "/var/lib/upgrade-manager/data.db"
max_open_conns = 50
max_idle_conns = 10
conn_max_lifetime = 600
```

---

## 11. 监控和统计配置 [monitoring]

控制系统监控和健康检查功能。

```toml
[monitoring]
enabled = true                   # 是否启用监控
metrics_port = 9090              # 监控指标端口（Prometheus 格式）
health_check_path = "/health"    # 健康检查路径
stats_update_interval = 60       # 统计数据更新间隔（秒）
enable_pprof = false             # 是否启用性能分析（pprof）
pprof_port = 6060                # pprof 端口
```

**参数说明：**

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `enabled` | bool | true | 是否启用监控功能 |
| `metrics_port` | int | 9090 | Prometheus 指标端口 |
| `health_check_path` | string | "/health" | 健康检查 API 路径 |
| `stats_update_interval` | int | 60 | 统计数据更新间隔（秒） |
| `enable_pprof` | bool | false | 是否启用 Go pprof 性能分析 |
| `pprof_port` | int | 6060 | pprof 服务端口 |

**健康检查 API：**

```bash
curl http://localhost:8080/health
```

响应示例：
```json
{
  "status": "healthy",
  "uptime": 3600,
  "version": "1.0.0",
  "devices": {
    "total": 100,
    "online": 85,
    "offline": 15
  }
}
```

**Prometheus 指标：**

访问 `http://localhost:9090/metrics` 获取监控指标：

```
# 设备统计
upgrade_manager_devices_total 100
upgrade_manager_devices_online 85
upgrade_manager_devices_offline 15

# 命令统计
upgrade_manager_commands_pending 10
upgrade_manager_commands_sent 5
upgrade_manager_commands_success 100
upgrade_manager_commands_failed 2

# HTTP 请求统计
upgrade_manager_http_requests_total{method="GET",path="/api/heartbeat"} 1000
upgrade_manager_http_request_duration_seconds{method="GET",path="/api/heartbeat"} 0.05
```

**性能分析（pprof）：**

启用后可以访问：
- `http://localhost:6060/debug/pprof/` - 性能分析首页
- `http://localhost:6060/debug/pprof/heap` - 内存分析
- `http://localhost:6060/debug/pprof/goroutine` - 协程分析

---

## 12. 性能优化配置 [performance]

控制系统性能相关的参数。

```toml
[performance]
max_concurrent_downloads = 100   # 最大并发下载数
download_buffer_size = 32768     # 下载缓冲区大小（字节，32KB）
enable_gzip = true               # 是否启用 HTTP gzip 压缩
cache_enabled = false            # 是否启用响应缓存
cache_ttl = 300                  # 缓存过期时间（秒）
worker_pool_size = 10            # 后台任务工作池大小
```

**参数说明：**

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `max_concurrent_downloads` | int | 100 | 最大并发下载连接数 |
| `download_buffer_size` | int | 32768 | 文件下载缓冲区大小（字节） |
| `enable_gzip` | bool | true | 是否启用 HTTP gzip 压缩 |
| `cache_enabled` | bool | false | 是否启用响应缓存 |
| `cache_ttl` | int | 300 | 缓存过期时间（秒） |
| `worker_pool_size` | int | 10 | 后台任务工作池大小 |

**性能调优建议：**

1. **并发下载数：**
   - 小规模（< 50 设备）：50
   - 中等规模（50-500 设备）：100
   - 大规模（> 500 设备）：200

2. **缓冲区大小：**
   - 网络良好：64KB (65536)
   - 网络一般：32KB (32768)
   - 网络较差：16KB (16384)

3. **响应缓存：**
   - 适用于版本信息、产品列表等不常变化的数据
   - 不适用于心跳、命令队列等实时数据

4. **工作池大小：**
   - 根据 CPU 核心数调整
   - 推荐：CPU 核心数 × 2

**示例配置：**

高性能服务器：
```toml
[performance]
max_concurrent_downloads = 200
download_buffer_size = 65536
enable_gzip = true
cache_enabled = true
cache_ttl = 600
worker_pool_size = 20
```

低配置服务器：
```toml
[performance]
max_concurrent_downloads = 50
download_buffer_size = 16384
enable_gzip = false
cache_enabled = false
worker_pool_size = 4
```

---

## 13. 通知配置 [notification]

可选配置，用于系统事件通知。

```toml
[notification]
enabled = false                  # 是否启用通知
webhook_url = ""                 # Webhook URL（支持钉钉、企业微信、Slack 等）
notify_on_device_offline = true  # 设备离线时通知
notify_on_upgrade_failed = true  # 升级失败时通知
notify_on_version_mismatch = true  # 版本不匹配时通知
notify_on_command_failed = true  # 命令执行失败时通知
notification_interval = 300      # 同一事件通知间隔（秒），防止频繁通知
```

**参数说明：**

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `enabled` | bool | false | 是否启用通知功能 |
| `webhook_url` | string | "" | Webhook URL |
| `notify_on_device_offline` | bool | true | 设备离线时是否通知 |
| `notify_on_upgrade_failed` | bool | true | 升级失败时是否通知 |
| `notify_on_version_mismatch` | bool | true | 版本不匹配时是否通知 |
| `notify_on_command_failed` | bool | true | 命令执行失败时是否通知 |
| `notification_interval` | int | 300 | 同一事件通知间隔（秒） |

**Webhook 集成示例：**

钉钉机器人：
```toml
[notification]
enabled = true
webhook_url = "https://oapi.dingtalk.com/robot/send?access_token=YOUR_TOKEN"
```

企业微信机器人：
```toml
[notification]
enabled = true
webhook_url = "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=YOUR_KEY"
```

Slack：
```toml
[notification]
enabled = true
webhook_url = "https://hooks.slack.com/services/YOUR/WEBHOOK/URL"
```

**通知消息格式：**

```json
{
  "msgtype": "text",
  "text": {
    "content": "【升级管理系统告警】\n设备 device-001 离线\n时间：2026-03-27 10:00:00\n最后心跳：2026-03-27 09:57:00"
  }
}
```

**通知事件类型：**

| 事件 | 触发条件 | 示例消息 |
|------|---------|---------|
| 设备离线 | 超过心跳超时时间 | "设备 device-001 离线" |
| 升级失败 | 设备回报升级失败 | "设备 device-001 升级到 1.0.1 失败" |
| 版本不匹配 | 设备版本与目标版本不一致 | "设备 device-001 版本 1.0.0，目标版本 1.0.1" |
| 命令失败 | 命令执行失败 | "设备 device-001 执行命令 config_download 失败" |

---

## 完整配置示例

### 示例 1：最小配置（开发环境）

```toml
[server]
port = 8080
host = "0.0.0.0"

[storage]
data_dir = "./data"
max_rollback = 3

[security]
upload_token = "dev-token-change-me"

[device_management]
heartbeat_timeout = 180
default_heartbeat_interval = 60

[logging]
level = "debug"
format = "text"
output = "stdout"

[[products]]
id = "test-product"
name = "测试产品"
version = "1.0.0"
enabled = true
auto_upgrade = true

[[device_groups]]
group_id = "default"
name = "默认组"
product_id = "test-product"
target_version = "1.0.0"
auto_upgrade = true
devices = []
```

---

### 示例 2：生产环境配置

```toml
# ============================================
# 服务器基础配置
# ============================================
[server]
port = 8080
host = "0.0.0.0"
read_timeout = 30
write_timeout = 30
max_header_bytes = 1048576

# ============================================
# 存储配置
# ============================================
[storage]
data_dir = "/var/lib/upgrade-manager/data"
products_dir = "products"
devices_dir = "devices"
max_rollback = 3

# ============================================
# 安全配置
# ============================================
[security]
upload_token = "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6"  # 使用 openssl rand -hex 32 生成
enable_https = true
cert_file = "/etc/ssl/certs/upgrade-manager.crt"
key_file = "/etc/ssl/private/upgrade-manager.key"
allowed_ips = ["192.168.1.0/24", "10.0.0.0/8"]

# ============================================
# 设备管理配置
# ============================================
[device_management]
heartbeat_timeout = 180
heartbeat_check_interval = 30
default_heartbeat_interval = 60
max_devices = 10000
device_id_pattern = "^device-[a-zA-Z0-9-]+$"

# ============================================
# 命令队列配置
# ============================================
[command_queue]
default_command_timeout = 3600
max_pending_commands = 100
command_cleanup_interval = 3600
command_history_retention = 7

# ============================================
# 文件管理配置
# ============================================
[file_management]
# 配置文件管理
config_history_retention = 30
max_config_history = 100

# 日志文件管理
log_file_max_size = 52428800
log_retention_days = 30
log_compression = true

# 数据库文件管理
db_file_max_size = 104857600
db_retention_days = 30
max_db_files_per_device = 1000

# 设备存储配额
device_storage_quota = 1073741824

# 文件清理
cleanup_schedule = "0 2 * * *"
enable_auto_cleanup = true

# ============================================
# 产品配置
# ============================================
[[products]]
id = "product-a"
name = "产品 A"
description = "主要产品线"
version = "1.0.1"
enabled = true
auto_upgrade = true

[[products]]
id = "product-b"
name = "产品 B"
description = "备用产品线"
version = "2.0.0"
enabled = true
auto_upgrade = true

# ============================================
# 设备分组配置
# ============================================
[[device_groups]]
group_id = "stable"
name = "稳定组"
description = "生产环境设备（90%）"
product_id = "product-a"
target_version = "1.0.1"
auto_upgrade = true
devices = [
    "device-001", "device-002", "device-003",
    "device-007", "device-008", "device-009"
]

[[device_groups]]
group_id = "canary"
name = "金丝雀组"
description = "灰度发布设备（10%）"
product_id = "product-a"
target_version = "1.1.0"
auto_upgrade = true
devices = ["device-004", "device-005"]

[[device_groups]]
group_id = "beta"
name = "测试组"
description = "内部测试设备"
product_id = "product-a"
target_version = "1.2.0-beta"
auto_upgrade = false
devices = ["device-006"]

[[device_groups]]
group_id = "product-b-stable"
name = "产品 B 稳定组"
description = "产品 B 生产环境"
product_id = "product-b"
target_version = "2.0.0"
auto_upgrade = true
devices = ["device-101", "device-102", "device-103"]

# ============================================
# 日志配置
# ============================================
[logging]
level = "info"
format = "json"
output = "both"
log_file = "/var/log/upgrade-manager/server.log"
max_size = 100
max_backups = 30
max_age = 90
compress = true

# ============================================
# 数据库配置
# ============================================
[database]
enabled = true
type = "sqlite"
connection_string = "/var/lib/upgrade-manager/upgrade-manager.db"
max_open_conns = 50
max_idle_conns = 10
conn_max_lifetime = 600
auto_migrate = true

# ============================================
# 监控和统计配置
# ============================================
[monitoring]
enabled = true
metrics_port = 9090
health_check_path = "/health"
stats_update_interval = 60
enable_pprof = false
pprof_port = 6060

# ============================================
# 性能优化配置
# ============================================
[performance]
max_concurrent_downloads = 100
download_buffer_size = 32768
enable_gzip = true
cache_enabled = true
cache_ttl = 300
worker_pool_size = 10

# ============================================
# 通知配置
# ============================================
[notification]
enabled = true
webhook_url = "https://oapi.dingtalk.com/robot/send?access_token=YOUR_TOKEN"
notify_on_device_offline = true
notify_on_upgrade_failed = true
notify_on_version_mismatch = true
notify_on_command_failed = true
notification_interval = 300
```

---

### 示例 3：多区域部署配置

```toml
[server]
port = 8080
host = "0.0.0.0"

[storage]
data_dir = "./data"
max_rollback = 3

[security]
upload_token = "your-secret-token-change-me"

[device_management]
heartbeat_timeout = 180
default_heartbeat_interval = 60

[logging]
level = "info"
format = "json"
output = "both"
log_file = "./logs/server.log"

# 产品配置
[[products]]
id = "iot-device"
name = "IoT 设备"
version = "1.0.0"
enabled = true
auto_upgrade = true

# 华东区域 - 稳定版本
[[device_groups]]
group_id = "region-east"
name = "华东区域"
description = "华东地区设备"
product_id = "iot-device"
target_version = "1.0.0"
auto_upgrade = true
devices = [
    "device-east-001", "device-east-002", "device-east-003",
    "device-east-004", "device-east-005"
]

# 华西区域 - 稳定版本
[[device_groups]]
group_id = "region-west"
name = "华西区域"
description = "华西地区设备"
product_id = "iot-device"
target_version = "1.0.0"
auto_upgrade = true
devices = [
    "device-west-001", "device-west-002", "device-west-003"
]

# 华南区域 - 测试新版本
[[device_groups]]
group_id = "region-south"
name = "华南区域"
description = "华南地区设备（测试新版本）"
product_id = "iot-device"
target_version = "1.1.0-beta"
auto_upgrade = true
devices = [
    "device-south-001", "device-south-002"
]

# 华北区域 - 稳定版本
[[device_groups]]
group_id = "region-north"
name = "华北区域"
description = "华北地区设备"
product_id = "iot-device"
target_version = "1.0.0"
auto_upgrade = true
devices = [
    "device-north-001", "device-north-002", "device-north-003",
    "device-north-004"
]
```

---

## 配置验证

### 启动前检查清单

在启动服务器之前，请确认以下配置项：

- [ ] **修改上传令牌：** `security.upload_token` 必须修改为强随机字符串
- [ ] **检查端口冲突：** 确保 `server.port` 未被占用
- [ ] **创建数据目录：** 确保 `storage.data_dir` 目录存在且有写权限
- [ ] **配置产品信息：** 至少定义一个产品 `[[products]]`
- [ ] **配置设备分组：** 至少定义一个分组 `[[device_groups]]`
- [ ] **检查日志路径：** 确保 `logging.log_file` 目录存在且有写权限
- [ ] **HTTPS 证书：** 如果启用 HTTPS，确保证书文件存在

### 配置验证命令

```bash
# 检查配置文件语法
./upgrade-manager --config config.toml --validate

# 测试启动（不实际运行）
./upgrade-manager --config config.toml --dry-run

# 查看配置信息
./upgrade-manager --config config.toml --show-config
```

---

## 配置热更新

部分配置支持热更新（无需重启服务器）：

**支持热更新的配置：**
- 日志级别 (`logging.level`)
- 设备分组 (`[[device_groups]]`)
- 产品版本 (`products.version`)
- 通知开关 (`notification.*`)

**需要重启的配置：**
- 服务器端口 (`server.port`)
- 数据目录 (`storage.data_dir`)
- 数据库连接 (`database.*`)
- HTTPS 配置 (`security.enable_https`)

**热更新方法：**

1. 修改配置文件
2. 发送 SIGHUP 信号：
   ```bash
   kill -HUP $(pidof upgrade-manager)
   ```
3. 或使用 API：
   ```bash
   curl -X POST http://localhost:8080/api/admin/reload-config
   ```

---

## 环境变量覆盖

支持使用环境变量覆盖配置文件中的部分参数：

```bash
# 覆盖服务器端口
export UPGRADE_MANAGER_PORT=9090

# 覆盖数据目录
export UPGRADE_MANAGER_DATA_DIR=/data/upgrade-manager

# 覆盖上传令牌
export UPGRADE_MANAGER_UPLOAD_TOKEN=your-token

# 覆盖日志级别
export UPGRADE_MANAGER_LOG_LEVEL=debug

# 启动服务器
./upgrade-manager --config config.toml
```

**环境变量命名规则：**
- 前缀：`UPGRADE_MANAGER_`
- 配置路径转换：`.` → `_`，全部大写
- 示例：`server.port` → `UPGRADE_MANAGER_SERVER_PORT`

---

## 配置最佳实践

### 1. 安全性

- ✅ 使用强随机令牌（至少 32 字节）
- ✅ 生产环境启用 HTTPS
- ✅ 限制访问 IP 白名单
- ✅ 定期轮换上传令牌
- ❌ 不要在配置文件中使用默认令牌
- ❌ 不要将配置文件提交到公共代码仓库

### 2. 性能优化

- ✅ 根据设备数量调整并发下载数
- ✅ 启用 gzip 压缩减少带宽
- ✅ 使用数据库持久化（> 100 设备）
- ✅ 合理设置心跳间隔
- ❌ 不要设置过小的心跳超时时间
- ❌ 不要在低配服务器上设置过大的并发数

### 3. 可靠性

- ✅ 启用日志记录
- ✅ 配置文件备份
- ✅ 启用自动清理过期文件
- ✅ 设置合理的文件保留期限
- ✅ 启用监控和告警
- ❌ 不要禁用健康检查
- ❌ 不要设置过短的文件保留期限

### 4. 灰度发布

- ✅ 先在小范围测试组验证
- ✅ 逐步扩大升级范围
- ✅ 监控升级成功率
- ✅ 保留回滚能力
- ❌ 不要一次性升级所有设备
- ❌ 不要在业务高峰期升级

### 5. 运维管理

- ✅ 使用版本控制管理配置文件
- ✅ 记录配置变更历史
- ✅ 定期审查设备分组
- ✅ 定期清理离线设备
- ✅ 监控磁盘空间使用
- ❌ 不要频繁修改配置
- ❌ 不要在生产环境直接测试

---

## 故障排查

### 常见配置问题

**问题 1：服务器启动失败**

```
Error: failed to bind port 8080: address already in use
```

解决方法：
- 检查端口是否被占用：`netstat -tlnp | grep 8080`
- 修改配置文件中的端口号
- 或停止占用端口的进程

**问题 2：设备无法连接**

```
Error: connection refused
```

解决方法：
- 检查 `server.host` 是否为 `0.0.0.0`
- 检查防火墙规则
- 检查 `security.allowed_ips` 是否包含设备 IP

**问题 3：文件上传失败**

```
Error: invalid upload token
```

解决方法：
- 检查客户端使用的令牌是否与 `security.upload_token` 一致
- 确认令牌没有包含空格或特殊字符

**问题 4：数据库连接失败**

```
Error: unable to open database file
```

解决方法：
- 检查数据库文件路径是否正确
- 检查目录权限
- 检查磁盘空间

**问题 5：日志文件无法创建**

```
Error: failed to create log file: permission denied
```

解决方法：
- 检查日志目录是否存在
- 检查目录权限：`chmod 755 /var/log/upgrade-manager`
- 检查磁盘空间

---

## 配置模板生成

使用以下命令生成配置模板：

```bash
# 生成最小配置模板
./upgrade-manager --generate-config minimal > config.toml

# 生成完整配置模板
./upgrade-manager --generate-config full > config.toml

# 生成生产环境配置模板
./upgrade-manager --generate-config production > config.toml
```

---

## 相关文档

- [系统架构文档](./ARCHITECTURE.md) - 了解系统整体架构
- [API 文档](./API.md) - 查看 API 接口说明
- [部署文档](./DEPLOYMENT.md) - 了解部署流程
- [客户端配置文档](./CLIENT.md) - 配置客户端

---

## 更新日志

### v1.0.0 (2026-03-27)
- 初始版本
- 支持多产品配置
- 支持设备分组
- 支持命令队列
- 支持文件管理
- 支持监控告警

---

**文档版本：** 1.0.0  
**最后更新：** 2026-03-27  
**维护者：** 升级管理系统团队
