# 服务端实现说明

## 概述

本文档说明升级管理服务器的实现细节和设计决策。

## 已实现功能

### 1. 核心模块

#### 配置管理 (internal/config)
- ✅ TOML 配置文件解析
- ✅ 多产品配置支持
- ✅ 设备分组配置
- ✅ 配置验证和默认值

#### 设备管理 (internal/device)
- ✅ 设备注册
- ✅ 心跳处理
- ✅ 在线状态监控
- ✅ 设备信息存储（内存）
- ✅ 心跳超时检测

#### 命令队列 (internal/command)
- ✅ 命令创建和管理
- ✅ 优先级队列
- ✅ 命令状态管理
- ✅ 单次消费机制
- ✅ 命令过期清理

#### 存储管理 (internal/storage)
- ✅ 文件路径管理
- ✅ 配置文件备份
- ✅ 文件上传保存
- ✅ 文件列表查询
- ✅ 历史版本管理

#### API 处理 (internal/api)
- ✅ RESTful API 接口
- ✅ 请求验证
- ✅ 错误处理
- ✅ 文件下载
- ✅ 文件上传

### 2. API 接口

#### 设备管理
- ✅ POST /api/device/register - 设备注册
- ✅ POST /api/heartbeat - 心跳上报
- ✅ GET /api/device/:device_id - 获取设备信息
- ✅ GET /api/devices - 列出所有设备

#### 版本管理
- ✅ GET /api/version - 获取版本信息
- ✅ GET /api/products - 获取产品列表
- ✅ GET /api/download/bin - 下载应用程序
- ✅ GET /api/download/db - 下载数据库
- ✅ GET /api/download/config - 下载配置文件

#### 配置管理
- ✅ POST /api/device/config - 更新设备配置
- ✅ POST /api/device/config/request - 请求获取设备配置
- ✅ POST /api/device/config/upload - 设备上传配置
- ✅ GET /api/device/config/history - 查看配置历史

#### 文件上传
- ✅ POST /api/device/uploads/logs - 上传日志
- ✅ POST /api/device/uploads/db - 上传数据库
- ✅ GET /api/device/uploads - 列出上传文件
- ✅ GET /api/device/uploads/:type/:filename - 下载上传文件
- ✅ DELETE /api/device/uploads/:type/:filename - 删除上传文件
- ✅ POST /api/device/logs/request - 请求设备上传日志
- ✅ POST /api/device/db/request - 请求设备上传数据库

#### 命令管理
- ✅ POST /api/command/ack - 命令执行确认
- ✅ GET /api/device/commands - 查看设备命令队列
- ✅ DELETE /api/command/:command_id - 取消命令

### 3. 核心特性

- ✅ 多产品支持
- ✅ 设备分组和灰度发布
- ✅ 心跳监控和在线状态
- ✅ 命令队列和远程控制
- ✅ 配置文件双向同步
- ✅ 设备文件上传管理
- ✅ 自动版本检测
- ✅ 命令优先级管理
- ✅ 文件历史版本管理

## 技术实现

### 1. 并发控制

使用 `sync.RWMutex` 保护共享数据：

```go
type Manager struct {
    devices map[string]*DeviceInfo
    mu      sync.RWMutex
}
```

- 读操作使用 `RLock()`
- 写操作使用 `Lock()`
- 确保线程安全

### 2. 命令队列机制

**单次消费设计：**
- 命令状态：pending → sent → success/failed
- 心跳时获取 pending 命令
- 立即标记为 sent
- 下次心跳不再返回

**优先级排序：**
- 按 priority 降序
- 同优先级按创建时间升序

### 3. 文件管理

**目录结构：**
```
data/
├── products/          # 产品文件（共享）
│   └── {product_id}/
│       └── {version}/
│           ├── app.bin
│           └── app.db
└── devices/           # 设备文件（独立）
    └── {device_id}/
        ├── app_config.toml
        ├── client_config.toml
        ├── history/
        └── uploads/
            ├── logs/
            └── database/
```

**备份策略：**
- 配置更新前自动备份
- 文件名格式：`{type}.toml.YYYY-MM-DD-HHMMSS`
- 保留 30 天历史

### 4. 心跳机制

**超时检测：**
- 定时器每 30 秒检查一次
- 超过 180 秒无心跳标记为离线
- 自动更新设备状态

**命令下发：**
- 心跳响应中返回待执行命令
- 按优先级排序
- 自动标记为已发送

## 设计决策

### 1. 内存存储 vs 数据库

**当前实现：** 内存存储

**原因：**
- 简化部署，无需数据库
- 适合小规模场景（< 1000 设备）
- 性能更好
- 重启后数据丢失可接受（设备会重新注册）

**扩展：** 可以添加数据库持久化支持

### 2. 命令队列设计

**单次消费：**
- 避免重复执行
- 简化状态管理
- 提高可靠性

**优先级机制：**
- 紧急命令优先执行
- 灵活的命令调度

### 3. 配置文件分离

**两种配置：**
- client_config.toml - 升级客户端配置
- app_config.toml - 应用程序配置

**原因：**
- 职责分离
- 独立管理
- 灵活更新

## 性能优化

### 1. 并发处理

- 使用 Gin 框架的协程池
- 读写锁减少锁竞争
- 异步心跳检测

### 2. 文件传输

- 流式传输大文件
- 避免内存占用过高
- 支持并发下载

### 3. 内存管理

- 定期清理过期命令
- 限制设备数量
- 限制上传文件数量

## 安全考虑

### 1. 认证授权

- upload_token 验证（待实现）
- 设备 ID 验证
- IP 白名单（待实现）

### 2. 文件安全

- 路径遍历防护
- 文件大小限制
- 文件类型验证

### 3. 数据保护

- 配置文件备份
- 历史版本保留
- 错误恢复机制

## 待实现功能

### 1. 高级功能

- [ ] 数据库持久化支持
- [ ] HTTPS 支持
- [ ] 认证和授权
- [ ] 批量操作 API
- [ ] 分组管理 API
- [ ] 统计和监控
- [ ] 通知告警

### 2. 性能优化

- [ ] 响应缓存
- [ ] 连接池
- [ ] 限流控制
- [ ] 压缩传输

### 3. 运维功能

- [ ] 日志轮转
- [ ] 健康检查增强
- [ ] 指标采集
- [ ] 配置热更新

## 测试

### 单元测试

```bash
make test
```

### API 测试

```bash
./scripts/test-api.sh
```

### 手动测试

参考 [QUICKSTART.md](QUICKSTART.md)

## 部署

### 开发环境

```bash
make run
```

### 生产环境

```bash
make build
./bin/upgrade-server -config /etc/upgrade-server/config.toml
```

### Docker 部署（待实现）

```bash
docker build -t upgrade-server .
docker run -p 8080:8080 -v /data:/app/data upgrade-server
```

## 监控和日志

### 日志级别

- DEBUG: 调试信息
- INFO: 一般信息
- WARN: 警告信息
- ERROR: 错误信息

### 关键指标

- 设备在线数量
- 心跳成功率
- 命令执行成功率
- API 响应时间
- 文件上传下载速度

## 故障排查

### 常见问题

1. **设备无法注册**
   - 检查网络连接
   - 检查产品配置
   - 查看服务器日志

2. **心跳失败**
   - 检查心跳间隔配置
   - 检查设备 ID
   - 查看网络状态

3. **命令未执行**
   - 检查命令队列
   - 查看命令状态
   - 检查命令过期时间

4. **文件下载失败**
   - 检查文件是否存在
   - 检查文件权限
   - 查看磁盘空间

## 贡献指南

### 代码规范

- 遵循 Go 代码规范
- 使用 `go fmt` 格式化
- 添加必要的注释
- 编写单元测试

### 提交规范

参考 [GIT_COMMIT_CONVENTION.md](../docs/GIT_COMMIT_CONVENTION.md)

## 许可证

MIT License
