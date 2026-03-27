# 升级管理系统

基于 A/B 双分区策略的应用升级管理系统，专为 ARM32 平台和 Buildroot 系统设计。

## 项目结构

```
.
├── docs/                        # 文档
│   ├── ARCHITECTURE.md          # 系统架构文档
│   ├── CONFIG.md                # 配置文档
│   ├── GIT_COMMIT_CONVENTION.md # Git 提交规范
│   └── SERVER_API.md            # 服务器 API 文档
├── upgrade-server/              # 服务器端
│   ├── cmd/                     # 命令行入口
│   ├── internal/                # 内部模块
│   ├── data/                    # 数据目录
│   ├── scripts/                 # 脚本工具
│   ├── config.toml              # 配置文件
│   ├── Makefile                 # 构建脚本
│   ├── README.md                # 服务器说明
│   ├── QUICKSTART.md            # 快速入门
│   └── IMPLEMENTATION.md        # 实现说明
└── upgrade-client/              # 客户端
    ├── cmd/                     # 命令行入口
    ├── internal/                # 内部模块
    ├── data/                    # 数据目录
    ├── client_config.toml       # 客户端配置
    ├── Makefile                 # 构建脚本
    └── README.md                # 客户端说明
```

## 快速开始

### 服务器端

```bash
cd upgrade-server

# 初始化
make init
make deps

# 创建示例产品
./scripts/create-product.sh product-a 1.0.0

# 运行服务器
make run
```

详细说明请参考 [upgrade-server/QUICKSTART.md](upgrade-server/QUICKSTART.md)

### 客户端

```bash
cd upgrade-client

# 编译
make build

# 运行
./bin/upgrade-client -config client_config.toml
```

详细说明请参考 [upgrade-client/README.md](upgrade-client/README.md)

## 核心功能

### 服务器端
- ✅ 多产品版本管理
- ✅ 设备分组和灰度发布
- ✅ 心跳监控和在线状态
- ✅ 命令队列和远程控制
- ✅ 配置文件双向同步
- ✅ 设备文件上传管理
- ✅ RESTful API 接口

### 客户端
- ✅ A/B 双分区管理
- ✅ 自动版本检查和升级
- ✅ 文件完整性校验（SHA256）
- ✅ 自动回滚机制
- ✅ 心跳保持在线状态
- ✅ 远程命令执行
- ✅ 配置文件管理

## 系统架构

系统采用客户端-服务器架构：

```
┌─────────────────────────────────────┐
│         升级管理服务器               │
│  - 版本管理                          │
│  - 设备管理                          │
│  - 命令队列                          │
│  - 配置管理                          │
└─────────────────────────────────────┘
                 │
                 │ HTTP API
                 ▼
┌─────────────────────────────────────┐
│         升级客户端                   │
│  ┌──────────┐      ┌──────────┐   │
│  │ 分区 A   │      │ 分区 B   │   │
│  │ (活动)   │      │ (就绪)   │   │
│  └──────────┘      └──────────┘   │
└─────────────────────────────────────┘
```

详细架构说明请参考 [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)

## 文档

- [系统架构文档](docs/ARCHITECTURE.md) - 了解系统整体设计
- [配置文档](docs/CONFIG.md) - 服务器配置说明
- [API 文档](docs/SERVER_API.md) - API 接口说明
- [Git 提交规范](docs/GIT_COMMIT_CONVENTION.md) - 代码提交规范
- [服务器快速入门](upgrade-server/QUICKSTART.md) - 服务器快速开始
- [服务器实现说明](upgrade-server/IMPLEMENTATION.md) - 实现细节
- [客户端说明](upgrade-client/README.md) - 客户端使用说明

## 技术栈

### 服务器端
- Go 1.21+
- Gin Web 框架
- TOML 配置解析

### 客户端
- Go 1.21+
- HTTP 客户端
- SHA256 文件校验

## 系统要求

### 服务器端
- 任意架构（x86_64, ARM32, ARM64 等）
- Linux 内核 3.x+
- 磁盘空间 > 100MB
- 内存 > 64MB

### 客户端
- ARM32 架构（ARMv7）
- Linux 内核 3.x+
- 磁盘空间 > 100MB
- 内存 > 32MB

## 开发状态

### 已完成
- ✅ 服务器端核心功能
- ✅ API 接口实现
- ✅ 设备管理
- ✅ 命令队列
- ✅ 配置管理
- ✅ 文件上传下载
- ✅ 客户端基础框架

### 进行中
- 🔄 客户端完整实现
- 🔄 单元测试
- 🔄 集成测试

### 计划中
- ⏳ 数据库持久化
- ⏳ HTTPS 支持
- ⏳ Web 管理界面
- ⏳ 监控告警
- ⏳ Docker 部署

## 贡献

欢迎提交 Issue 和 Pull Request！

提交代码前请阅读 [Git 提交规范](docs/GIT_COMMIT_CONVENTION.md)

## 许可证

MIT License

## 联系方式

如有问题或建议，请提交 Issue。
