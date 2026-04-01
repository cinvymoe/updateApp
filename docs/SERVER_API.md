# 服务器 API 文档

## 概述

本文档详细说明升级管理服务器提供的所有 RESTful API 接口。

## 基础信息

- 基础 URL: `http://server:8080/api`
- 内容类型: `application/json`
- 字符编码: `UTF-8`

## 健康检查

### 健康检查

```http
GET /health
```

**响应示例：**
```json
{
  "status": "healthy"
}
```

## 设备管理 API

### 1. 设备注册

设备开机时向服务器注册。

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
  "upgrade_history": [],
  "boot_time": "2026-03-27T08:00:00Z",
  "timestamp": "2026-03-27T08:00:05Z"
}
```

**响应示例：**
```json
{
  "success": true,
  "device_id": "device-001",
  "group_id": "stable",
  "target_version": "1.0.0",
  "registered_at": "2026-03-27T08:00:05Z",
  "heartbeat_interval": 60
}
```

### 2. 心跳上报

设备定期发送心跳保持在线状态。

```http
POST /api/heartbeat
```

**请求体：**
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

**响应示例：**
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
      "id": "cmd-001",
      "type": "upgrade",
      "params": {},
      "priority": 10,
      "created_at": "2026-03-27T09:00:00Z",
      "expires_at": "2026-03-27T10:00:00Z"
    }
  ]
}
```

### 3. 获取设备信息

```http
GET /api/device/:device_id
```

**响应示例：**
```json
{
  "device_id": "device-001",
  "product_id": "product-a",
  "group_id": "stable",
  "device_name": "测试设备 001",
  "current_version": "1.0.0",
  "current_partition": "A",
  "status": "online",
  "ip_address": "192.168.1.100",
  "last_heartbeat": "2026-03-27T10:00:00Z",
  "boot_time": "2026-03-27T08:00:00Z",
  "uptime": 3600,
  "registered_at": "2026-03-26T10:00:00Z"
}
```

### 4. 列出所有设备

```http
GET /api/devices
```

**响应示例：**
```json
{
  "total": 100,
  "devices": [
    {
      "device_id": "device-001",
      "product_id": "product-a",
      "group_id": "stable",
      "current_version": "1.0.0",
      "status": "online",
      "last_heartbeat": "2026-03-27T10:00:00Z"
    }
  ]
}
```

## 版本管理 API

### 1. 获取版本信息

```http
GET /api/version?product_id=product-a&version=1.0.0
```

**响应示例：**
```json
{
  "product_id": "product-a",
  "name": "产品 A",
  "version": "1.0.0",
  "files": {
    "app.bin": {
      "size": 1048576
    },
    "app.db": {
      "size": 524288
    }
  }
}
```

### 2. 获取产品列表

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
      "latest_version": "1.0.0",
      "enabled": true
    }
  ]
}
```

### 3. 下载应用程序

```http
GET /api/download/bin?product_id=product-a&version=1.0.0
```

返回二进制文件流。

### 4. 下载数据库

```http
GET /api/download/db?product_id=product-a&version=1.0.0
```

返回数据库文件流。

### 5. 下载配置文件

```http
GET /api/download/config?device_id=device-001&type=app_config
```

返回配置文件内容。

## 配置管理 API

### 1. 更新设备配置

```http
POST /api/device/config?device_id=device-001&type=app_config
Content-Type: text/plain

[app]
name = "my-app"
debug = false
```

**响应示例：**
```json
{
  "success": true
}
```

### 2. 请求获取设备配置

```http
POST /api/device/config/request?device_id=device-001&type=app_config
```

**响应示例：**
```json
{
  "success": true
}
```

### 3. 设备上传配置

```http
POST /api/device/config/upload?device_id=device-001&type=app_config
Content-Type: text/plain

[app]
name = "my-app"
debug = false
```

**响应示例：**
```json
{
  "success": true
}
```

### 4. 查看配置历史

```http
GET /api/device/config/history?device_id=device-001
```

**响应示例：**
```json
{
  "device_id": "device-001",
  "history": [
    {
      "name": "app_config.toml.2026-03-27-100000",
      "size": 1024,
      "modified_at": "2026-03-27T10:00:00Z"
    }
  ]
}
```

## 文件上传 API

### 1. 上传日志

```http
POST /api/device/uploads/logs?device_id=device-001
Content-Type: application/gzip

[日志文件二进制内容]
```

**响应示例：**
```json
{
  "success": true,
  "file_path": "uploads/logs/app.log.2026-03-27-100000.gz",
  "file_size": 102400,
  "saved_at": "2026-03-27T10:00:00Z"
}
```

### 2. 上传数据库

```http
POST /api/device/uploads/db?device_id=device-001
Content-Type: application/octet-stream

[数据库文件二进制内容]
```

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

### 3. 多文件上传（数据库/配置文件）

支持一次性上传多个文件，使用 `multipart/form-data` 格式。

```http
POST /api/device/uploads/database?device_id=device-001
Content-Type: multipart/form-data; boundary=----WebKitFormBoundary

------WebKitFormBoundary
Content-Disposition: form-data; name="files"; filename="app.db"
Content-Type: application/octet-stream

[数据库文件二进制内容]
------WebKitFormBoundary
Content-Disposition: form-data; name="files"; filename="cache.db"
Content-Type: application/octet-stream

[数据库文件二进制内容]
------WebKitFormBoundary--
```

**路由：**
- 数据库上传：`POST /api/device/uploads/database?device_id={id}`
- 配置上传：`POST /api/device/uploads/config?device_id={id}`

**请求参数：**
| 参数 | 类型 | 必需 | 说明 |
|------|------|------|------|
| device_id | string | 是 | 设备 ID |
| files | multipart | 是 | 文件列表（字段名：files） |

**响应示例：**
```json
{
  "success": true,
  "device_id": "device-001",
  "upload_type": "database",
  "timestamp": "2026-03-27-100000",
  "file_count": 2,
  "total_size": 3072000,
  "uploaded_files": [
    {
      "filename": "app.db",
      "size": 2048576,
      "path": "uploads/database/2026-03-27-100000/app.db"
    },
    {
      "filename": "cache.db",
      "size": 1023424,
      "path": "uploads/database/2026-03-27-100000/cache.db"
    }
  ],
  "upload_dir": "uploads/database/2026-03-27-100000",
  "saved_at": "2026-03-27T10:00:00Z"
}
```

**错误响应示例：**

文件类型不匹配：
```json
{
  "error": "invalid file type for database upload: config.toml (expected .db)"
}
```

缺少设备 ID：
```json
{
  "error": "device_id is required"
}
```

### 4. 配置文件下载

通过文件名下载指定配置文件。

```http
GET /api/download/config?device_id=device-001&filename=app_config.toml
```

**请求参数：**
| 参数 | 类型 | 必需 | 说明 |
|------|------|------|------|
| device_id | string | 是 | 设备 ID |
| filename | string | 是 | 配置文件名 |

**响应头：**
- `Content-Type: application/octet-stream`
- `Content-Disposition: attachment; filename=app_config.toml`
- `Content-Length: {file_size}`

**错误响应：**
```json
{
  "error": "config file not found: /path/to/config"
}
```

### 5. 列出上传文件

```http
GET /api/device/uploads?device_id=device-001&type=logs
```

**响应示例：**
```json
{
  "device_id": "device-001",
  "type": "logs",
  "total": 10,
  "files": [
    {
      "name": "app.log.2026-03-27-100000.gz",
      "size": 102400,
      "modified_at": "2026-03-27T10:00:00Z"
    }
  ]
}
```

### 4. 请求设备上传日志

```http
POST /api/device/logs/request?device_id=device-001
```

**响应示例：**
```json
{
  "success": true
}
```

### 5. 请求设备上传数据库

```http
POST /api/device/db/request?device_id=device-001
```

**响应示例：**
```json
{
  "success": true
}
```

## 命令管理 API

### 1. 命令执行确认

```http
POST /api/command/ack
```

**请求体：**
```json
{
  "device_id": "device-001",
  "command_id": "cmd-001",
  "status": "success",
  "message": "升级成功",
  "executed_at": "2026-03-27T10:05:00Z"
}
```

**响应示例：**
```json
{
  "success": true
}
```

### 2. 查看设备命令队列

```http
GET /api/device/commands?device_id=device-001
```

**响应示例：**
```json
{
  "device_id": "device-001",
  "commands": [
    {
      "id": "cmd-001",
      "type": "upgrade",
      "priority": 10,
      "status": "pending",
      "created_at": "2026-03-27T10:00:00Z",
      "expires_at": "2026-03-27T11:00:00Z"
    }
  ]
}
```

### 3. 取消命令

```http
DELETE /api/command/:command_id
```

**响应示例：**
```json
{
  "success": true
}
```

## 错误响应

所有 API 在发生错误时返回以下格式：

```json
{
  "error": "错误描述信息"
}
```

常见 HTTP 状态码：
- 200: 成功
- 400: 请求参数错误
- 404: 资源不存在
- 500: 服务器内部错误
