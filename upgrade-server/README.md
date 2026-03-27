# 升级管理服务器

基于 A/B 双分区策略的应用升级管理服务器，专为 ARM32 平台和 Buildroot 系统设计。

## 功能特性

- 多产品版本管理
- 设备分组和灰度发布
- 心跳监控和在线状态管理
- 命令队列和远程控制
- 配置文件双向同步
- 设备文件上传管理
- RESTful API 接口

## 目录结构

```
upgrade-server/
├── cmd/
│   └── server/
│       └── main.go              # 服务入口
├── internal/
│   ├── api/                     # API 处理层
│   │   ├── handler.go           # 请求处理器
│   │   └── router.go            # 路由配置
│   ├── config/                  # 配置管理
│   │   └── config.go
│   ├── device/                  # 设备管理
│   │   ├── manager.go
│   │   └── types.go
│   ├── command/                 # 命令队列
│   │   ├── queue.go
│   │   └── types.go
│   └── storage/                 # 存储管理
│       ├── manager.go
│       └── types.go
├── data/                        # 数据目录
│   ├── products/                # 产品文件
│   └── devices/                 # 设备配置
├── config.toml                  # 服务配置
├── Makefile
├── go.mod
└── README.md
```

## 快速开始

### 1. 安装依赖

```bash
make deps
```

### 2. 初始化数据目录

```bash
make init
```

### 3. 配置服务器

编辑 `config.toml` 文件，配置服务器参数、产品和设备分组。

### 4. 创建示例产品

```bash
make example-product
```

### 5. 运行服务器

```bash
make run
```

或者编译后运行：

```bash
make build
./bin/upgrade-server -config config.toml
```

## 配置说明

详细配置说明请参考 [docs/CONFIG.md](../docs/CONFIG.md)

## API 文档

### 设备管理

- `POST /api/device/register` - 设备注册
- `POST /api/heartbeat` - 心跳上报
- `GET /api/device/:device_id` - 获取设备信息
- `GET /api/devices` - 列出所有设备

### 版本管理

- `GET /api/version` - 获取版本信息
- `GET /api/products` - 获取产品列表
- `GET /api/download/bin` - 下载应用程序
- `GET /api/download/db` - 下载数据库
- `GET /api/download/config` - 下载配置文件

### 配置管理

- `POST /api/device/config` - 更新设备配置
- `POST /api/device/config/request` - 请求获取设备配置
- `POST /api/device/config/upload` - 设备上传配置
- `GET /api/device/config/history` - 查看配置历史

### 文件上传

- `POST /api/device/uploads/logs` - 上传日志
- `POST /api/device/uploads/db` - 上传数据库
- `GET /api/device/uploads` - 列出上传文件
- `POST /api/device/logs/request` - 请求设备上传日志
- `POST /api/device/db/request` - 请求设备上传数据库

### 命令管理

- `POST /api/command/ack` - 命令执行确认
- `GET /api/device/commands` - 查看设备命令队列
- `DELETE /api/command/:command_id` - 取消命令

## 开发

### 格式化代码

```bash
make fmt
```

### 静态检查

```bash
make lint
```

### 运行测试

```bash
make test
```

### 清理

```bash
make clean
```

## 部署

### 本地编译

```bash
make build
```

### 交叉编译（ARM32）

```bash
GOOS=linux GOARCH=arm GOARM=7 go build -o bin/upgrade-server-arm cmd/server/main.go
```

### 静态编译

```bash
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/upgrade-server cmd/server/main.go
```

## 系统要求

- Go 1.21+
- Linux 内核 3.x+
- 磁盘空间 > 100MB
- 内存 > 64MB

## 许可证

MIT License
