# 存储结构说明

## 设计原则

### 产品相关（Product）
- **只存储 bin 文件**（二进制可执行文件）
- 路径结构：`data/products/{product_id}/{version}/app.bin`
- 示例：`data/products/product-a/1.0.1/app.bin`

### 设备相关（Device）
- **存储配置文件和数据库文件**
- 路径结构：`data/devices/{device_id}/`
- 包含：
  - 配置文件：`app_config.toml`, `client_config.toml`
  - 数据库文件：`app.db`
  - 历史记录：`history/`
  - 上传文件：`uploads/logs/`, `uploads/database/`

## 目录结构

```
data/
├── products/              # 产品文件（只有 bin）
│   └── {product_id}/
│       └── {version}/
│           └── app.bin    # 产品二进制文件
│
└── devices/               # 设备文件（配置和数据）
    └── {device_id}/
        ├── app_config.toml      # 应用配置
        ├── client_config.toml   # 客户端配置
        ├── app.db               # 应用数据库
        ├── history/             # 配置历史
        │   ├── app_config.toml.2024-01-01-120000
        │   └── client_config.toml.2024-01-01-120000
        └── uploads/             # 设备上传的文件
            ├── logs/            # 日志文件
            │   └── app.log.2024-01-01-120000.gz
            └── database/        # 数据库备份
                └── app.db.2024-01-01-120000
```

## API 变更

### 下载 DB 文件
- **旧接口**：`GET /api/download/db?product_id=xxx&version=xxx`
- **新接口**：`GET /api/download/db?device_id=xxx`
- **说明**：数据库文件现在是设备相关的，不再从产品目录下载

### 下载配置文件
- **旧接口**：`GET /api/download/config?product_id=xxx&version=xxx` 或 `?device_id=xxx`
- **新接口**：`GET /api/download/config?device_id=xxx&type=app_config`
- **说明**：配置文件只从设备目录下载，不再支持从产品目录下载

### 版本信息
- **接口**：`GET /api/version?product_id=xxx&version=xxx`
- **变更**：返回的 `files` 字段只包含 `app.bin`，不再包含 `app.db`

## 迁移指南

如果你之前在产品目录下存储了 `app.db` 或 `app_config.toml` 文件：

1. **数据库文件**：移动到对应设备目录
   ```bash
   mv data/products/{product_id}/{version}/app.db \
      data/devices/{device_id}/app.db
   ```

2. **配置文件**：移动到对应设备目录
   ```bash
   mv data/products/{product_id}/{version}/app_config.toml \
      data/devices/{device_id}/app_config.toml
   ```

3. **清理产品目录**：确保产品目录只保留 bin 文件
   ```bash
   # 检查产品目录
   find data/products -type f ! -name "*.bin"
   ```
