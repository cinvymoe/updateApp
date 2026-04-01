# 客户端配置指南

## 配置文件

客户端使用 TOML 格式的配置文件 `client_config.toml`。

### 完整配置示例

```toml
[client]
server_url = "http://192.168.1.100:8080"
product_id = "product-a"
device_id = "device-001"
device_name = "测试设备 001"

[heartbeat]
enabled = true
interval = 60
timeout = 10
retry_count = 3
retry_interval = 5

[metrics]
collect_cpu = true
collect_memory = true
collect_disk = true

[storage]
data_dir = "./data"
db_dir = "./data/db"
max_rollback = 3
upgrade_history_limit = 10

[upload]
database_files = [
    "/path/to/database1.db",
    "/path/to/database2.db"
]
config_files = [
    "/path/to/config1.toml",
    "/path/to/config2.toml"
]

[backup]
max_config_backups = 5
backup_dir = "./backups"

[logging]
level = "info"
output = "file"
log_file = "./logs/client.log"
```

## 配置项说明

### [client] - 客户端基本配置

| 配置项 | 类型 | 必需 | 默认值 | 说明 |
|--------|------|------|--------|------|
| server_url | string | 是 | - | 升级服务器地址 |
| product_id | string | 是 | - | 产品 ID |
| device_id | string | 是 | - | 设备唯一标识 |
| device_name | string | 否 | - | 设备名称 |

### [heartbeat] - 心跳配置

| 配置项 | 类型 | 必需 | 默认值 | 说明 |
|--------|------|------|--------|------|
| enabled | bool | 否 | true | 是否启用心跳 |
| interval | int | 否 | 60 | 心跳间隔（秒） |
| timeout | int | 否 | 10 | 心跳超时（秒） |
| retry_count | int | 否 | 3 | 失败重试次数 |
| retry_interval | int | 否 | 5 | 重试间隔（秒） |

### [storage] - 存储配置

| 配置项 | 类型 | 必需 | 默认值 | 说明 |
|--------|------|------|--------|------|
| data_dir | string | 否 | ./data | 数据存储目录 |
| db_dir | string | 否 | {data_dir} | 数据库目录（向后兼容） |
| max_rollback | int | 否 | 3 | 最大回滚次数 |
| upgrade_history_limit | int | 否 | 10 | 升级历史记录数量 |

### [upload] - 文件上传配置

此部分配置用于指定要上传的数据库和配置文件路径。

| 配置项 | 类型 | 必需 | 默认值 | 说明 |
|--------|------|------|--------|------|
| database_files | []string | 否 | [] | 数据库文件路径列表 |
| config_files | []string | 否 | [] | 配置文件路径列表 |

**注意事项：**

1. `database_files` 中的文件必须以 `.db` 扩展名结尾
2. `config_files` 中的文件必须以 `.toml` 扩展名结尾
3. 支持**绝对路径**和**相对路径**
4. 路径为空字符串会导致配置验证失败
5. 如果未配置此项，系统将尝试从 `db_dir` 读取所有 `.db` 文件（向后兼容）

**示例：**

```toml
[upload]
database_files = [
    "/var/data/app.db",
    "/var/data/logs.db"
]
config_files = [
    "/etc/app/config.toml",
    "./configs/settings.toml"
]
```

**向后兼容行为：**

- 如果 `database_files` 为空，系统将使用 `db_dir` 目录下的所有 `.db` 文件
- 如果 `config_files` 为空，配置文件上传将被跳过（opt-in 行为）

### [backup] - 备份配置

| 配置项 | 类型 | 必需 | 默认值 | 说明 |
|--------|------|------|--------|------|
| max_config_backups | int | 否 | 5 | 保留的配置文件备份数量 |
| backup_dir | string | 否 | ./backups | 备份文件存储目录 |

**备份行为：**

1. 配置文件下载替换前会自动创建备份
2. 备份文件命名格式：`{filename}.{timestamp}`
3. 当备份数量超过 `max_config_backups` 时，自动删除最旧的备份

### [logging] - 日志配置

| 配置项 | 类型 | 必需 | 默认值 | 说明 |
|--------|------|------|--------|------|
| level | string | 否 | info | 日志级别 |
| output | string | 否 | stdout | 输出方式 |
| log_file | string | 否 | - | 日志文件路径 |
| log_dir | string | 否 | - | 日志目录 |

## 文件上传功能

### 数据库文件上传

客户端支持两种数据库上传方式：

#### 1. 路径配置方式（推荐）

在配置文件中指定确切文件路径：

```toml
[upload]
database_files = [
    "/var/data/app.db",
    "/var/data/cache.db"
]
```

特点：
- 明确指定上传哪些文件
- 支持**多个文件的指定**
- 使用**multipart/form-data** 格式上传
- 不存在的文件会被跳过并记录日志

#### 2. 目录扫描方式（向后兼容）

使用旧版配置方式：

```toml
[storage]
db_dir = "/var/data"
```

特点：
- 扫描目录下所有 `.db` 文件
- 兼容旧版配置
- `database_files` 配置优先级更高

### 配置文件上传

配置文件上传使用**路径配置方式**：

```toml
[upload]
config_files = [
    "/etc/app/config.toml",
    "/etc/app/settings.toml"
]
```

特点：
- 仅支持 `.toml` 文件
- **opt-in 行为**：不配置则不上传
- 支持多个文件

### 配置文件下载与备份

客户端可以从服务器下载配置文件并进行本地替换：

#### 自动备份

每次下载配置文件前，系统会自动创建备份：

1. 备份文件位置：`backup_dir/filename.timestamp`
2. 保留备份数量：`max_config_backups`
3. 自动清理最旧备份

#### 原子替换

配置文件替换采用**原子写入策略**：

1. 先写入临时文件
2. 使用 rename 操作（POSIX 系统原子操作）
3. 失败时原文件保持不变

#### 示例配置

```toml
[backup]
max_config_backups = 5
backup_dir = "/var/backups/config"
```

## 错误处理

### 文件上传

- **文件不存在**：跳过并记录警告日志，继续上传其他文件
- **网络错误**：指数退避重试（最多 3 次）
- **部分成功**：返回成功上传的文件列表

### 配置文件下载

- **下载失败**：原文件不变，返回错误
- **备份失败**：中止下载操作，保护原文件
- **存储空间不足**：清理旧备份后重试

## 命令行参数

```bash
./upgrade-client -config client_config.toml
```

| 参数 | 说明 |
|------|------|
| -config | 配置文件路径（必需） |
| -h, --help | 显示帮助信息 |
| -v, --version | 显示版本信息 |