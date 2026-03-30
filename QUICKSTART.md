# 快速启动指南

## 方式 1：后台运行（推荐）

适合长时间运行，服务在后台运行，不占用终端。

### 启动所有服务

```bash
./start-all.sh
```

启动后会显示：
- 前端地址: http://localhost:5173
- 后端地址: http://localhost:8080
- 日志文件位置

### 查看日志

```bash
# 查看后端日志
tail -f logs/server.log

# 查看前端日志
tail -f logs/web.log
```

### 停止所有服务

```bash
./stop-all.sh
```

## 方式 2：开发模式（前台运行）

适合开发调试，可以直接看到所有日志输出。

```bash
./dev.sh
```

按 `Ctrl+C` 停止所有服务。

## 方式 3：分别启动

### 启动后端

```bash
cd upgrade-server
make run
# 或者
./upgrade-server -config config.toml
```

### 启动前端

```bash
cd upgrade-web
npm install  # 首次运行需要安装依赖
npm run dev
```

## 首次运行

### 1. 编译后端

```bash
cd upgrade-server
make build
cd ..
```

### 2. 安装前端依赖

```bash
cd upgrade-web
npm install
cd ..
```

### 3. 启动服务

```bash
./start-all.sh
```

## 访问系统

启动成功后，在浏览器中访问：

```
http://localhost:5173
```

## 测试后端 API

```bash
# 健康检查
curl http://localhost:8080/health

# 获取设备列表
curl http://localhost:8080/api/devices

# 获取产品列表
curl http://localhost:8080/api/products
```

## 目录结构

```
.
├── upgrade-server/          # 后端服务器
│   ├── cmd/
│   ├── internal/
│   ├── data/
│   └── config.toml
├── upgrade-web/             # 前端项目
│   ├── src/
│   ├── public/
│   └── package.json
├── logs/                    # 日志目录（自动创建）
│   ├── server.log          # 后端日志
│   ├── web.log             # 前端日志
│   ├── server.pid          # 后端进程 ID
│   └── web.pid             # 前端进程 ID
├── start-all.sh            # 启动脚本（后台）
├── stop-all.sh             # 停止脚本
├── dev.sh                  # 开发模式启动脚本（前台）
└── QUICKSTART.md           # 本文件
```

## 常见问题

### 1. 端口被占用

如果 8080 或 5173 端口被占用：

**后端端口修改：**
编辑 `upgrade-server/config.toml`：
```toml
[server]
port = 8081  # 改为其他端口
```

**前端端口修改：**
编辑 `upgrade-web/vite.config.ts`：
```typescript
server: {
  port: 5174,  // 改为其他端口
}
```

### 2. 前端无法连接后端

检查 `upgrade-web/.env.development` 中的后端地址：
```env
VITE_API_BASE_URL=http://localhost:8080/api
```

### 3. 后端编译失败

确保已安装 Go 1.21+：
```bash
go version
```

### 4. 前端依赖安装失败

尝试清理缓存后重新安装：
```bash
cd upgrade-web
rm -rf node_modules package-lock.json
npm install
```

### 5. 查看运行状态

```bash
# 查看后端进程
ps aux | grep upgrade-server

# 查看前端进程
ps aux | grep vite

# 查看端口占用
netstat -tlnp | grep 8080
netstat -tlnp | grep 5173
```

## 开发建议

1. **使用开发模式**：开发时使用 `./dev.sh`，可以直接看到日志
2. **使用后台模式**：演示或测试时使用 `./start-all.sh`
3. **查看日志**：遇到问题时查看 `logs/` 目录下的日志文件
4. **热重载**：前端支持热重载，修改代码后自动刷新
5. **API 测试**：使用 curl 或 Postman 测试后端 API

## 生产部署

生产环境部署请参考：
- 后端：`upgrade-server/README.md`
- 前端：`upgrade-web/README.md`

## 下一步

- 查看 API 文档：`docs/SERVER_API.md`
- 查看架构文档：`docs/ARCHITECTURE.md`
- 查看前端架构：`docs/FRONTEND_ARCHITECTURE.md`
