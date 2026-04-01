# ARM32 设备部署指南

通过 ADB 在 ARM32 设备上部署和运行升级客户端。

## 前置要求

1. 安装 adb 工具
   ```bash
   # Ubuntu/Debian
   sudo apt-get install adb
   
   # macOS
   brew install android-platform-tools
   ```

2. 设备准备
   - 启用 USB 调试模式
   - 通过 USB 连接设备到电脑
   - 确认设备连接：`adb devices`

## 快速部署

### 一键部署并启动

```bash
cd upgrade-client/scripts
./deploy-arm32.sh
```

此脚本会自动：
- 编译 ARM32 版本的客户端
- 推送文件到设备
- 使用 `client_config_arm32.toml` 配置启动客户端

### 设备路径

- 安装路径：`/data/local/tmp/upgrade-client`
- 配置文件：`/data/local/tmp/upgrade-client/client_config.toml`
- 日志文件：`/data/local/tmp/upgrade-client/logs/client.log`

## 管理命令

使用 `adb-manage.sh` 脚本管理设备上的客户端：

```bash
cd upgrade-client/scripts

# 查看客户端状态
./adb-manage.sh status

# 查看日志
./adb-manage.sh log

# 实时查看日志
./adb-manage.sh tail

# 停止客户端
./adb-manage.sh stop

# 重启客户端
./adb-manage.sh restart

# 清理设备文件
./adb-manage.sh clean

# 进入设备 shell
./adb-manage.sh shell

# 拉取日志到本地
./adb-manage.sh pull-log
```

## 手动操作

### 手动编译

```bash
cd upgrade-client
make build-arm
```

### 手动推送文件

```bash
# 创建目录
adb shell "mkdir -p /data/local/tmp/upgrade-client/{data,logs}"

# 推送文件
adb push upgrade-client /data/local/tmp/upgrade-client/
adb push client_config_arm32.toml /data/local/tmp/upgrade-client/client_config.toml

# 设置权限
adb shell "chmod +x /data/local/tmp/upgrade-client/upgrade-client"
```

### 手动启动

```bash
# 后台启动
adb shell "cd /data/local/tmp/upgrade-client && nohup ./upgrade-client -config client_config.toml > logs/client.log 2>&1 &"

# 查看进程
adb shell "pgrep -f upgrade-client"

# 查看日志
adb shell "tail -f /data/local/tmp/upgrade-client/logs/client.log"
```

### 手动停止

```bash
# 优雅停止
adb shell "pkill -f upgrade-client"

# 强制停止
adb shell "pkill -9 -f upgrade-client"
```

## 配置修改

如需修改配置，编辑 `client_config_arm32.toml` 后重新部署：

```bash
# 编辑配置
vim ../client_config_arm32.toml

# 重新部署
./deploy-arm32.sh
```

主要配置项：
- `server_url`: 服务器地址
- `product_id`: 产品 ID
- `device_id`: 设备 ID
- `heartbeat.interval`: 心跳间隔（秒）

## 故障排查

### 设备未连接

```bash
# 检查设备
adb devices

# 重启 adb 服务
adb kill-server
adb start-server
```

### 客户端无法启动

```bash
# 查看日志
./adb-manage.sh log

# 检查进程
./adb-manage.sh status

# 手动测试
adb shell "cd /data/local/tmp/upgrade-client && ./upgrade-client -config client_config.toml"
```

### 权限问题

```bash
# 重新设置权限
adb shell "chmod +x /data/local/tmp/upgrade-client/upgrade-client"
adb shell "chmod -R 755 /data/local/tmp/upgrade-client"
```

### 网络连接问题

```bash
# 测试服务器连接
adb shell "ping -c 3 192.168.110.78"

# 测试 HTTP 连接
adb shell "wget -O- http://192.168.110.78:8080/api/health"
```

## 开发调试

### 查看实时日志

```bash
./adb-manage.sh tail
```

### 进入设备调试

```bash
./adb-manage.sh shell

# 在设备 shell 中
cd /data/local/tmp/upgrade-client
ls -la
cat logs/client.log
ps | grep upgrade-client
```

### 拉取日志分析

```bash
./adb-manage.sh pull-log
# 日志保存在 ./logs/arm32-client-YYYYMMDD-HHMMSS.log
```

## 注意事项

1. 确保设备有足够的存储空间
2. 确保设备能访问服务器网络
3. 部署前先停止旧版本客户端
4. 定期清理日志文件避免占用过多空间
5. 生产环境建议使用更安全的部署路径

## 自动化部署

可以将部署脚本集成到 CI/CD 流程：

```bash
# 示例：Jenkins/GitLab CI
./upgrade-client/scripts/deploy-arm32.sh
./upgrade-client/scripts/adb-manage.sh status
```
