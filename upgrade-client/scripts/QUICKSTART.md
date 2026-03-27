# 快速开始测试指南

## 第一步：准备环境

### 1. 启动服务器

```bash
# 在新终端窗口中
cd upgrade-server
make run
```

等待服务器启动，看到类似输出：
```
服务器启动在 http://0.0.0.0:8080
```

### 2. 编译客户端

```bash
# 在另一个终端窗口中
cd upgrade-client
make build
```

确认编译成功，生成 `upgrade-client` 可执行文件。

### 3. 验证环境

```bash
# 检查服务器是否运行
curl http://localhost:8080/api/version?product_id=product-a

# 检查客户端是否编译
ls -lh upgrade-client
```

---

## 第二步：运行测试

### 方式 1: 运行所有测试（推荐）

```bash
cd upgrade-client/scripts
./run-all-tests.sh
```

这将按顺序运行所有 11 个测试脚本。

### 方式 2: 逐个运行测试

```bash
cd upgrade-client/scripts

# 基础功能测试
./test-01-config-load.sh          # 配置加载
./test-02-device-register.sh      # 设备注册
./test-03-heartbeat.sh             # 心跳功能
./test-04-version-check.sh         # 版本检查

# 升级功能测试
./test-05-file-download.sh         # 文件下载
./test-06-file-checksum.sh         # 文件校验
./test-07-partition-management.sh  # 分区管理

# 命令与配置测试
./test-08-command-execution.sh     # 命令执行
./test-09-config-management.sh     # 配置管理

# 异常处理测试
./test-10-network-error.sh         # 网络异常

# 集成测试
./test-11-upgrade-flow.sh          # 完整升级流程
```

---

## 第三步：查看测试结果

### 测试输出说明

每个测试会显示：

```
==========================================
测试 01: 配置加载测试
==========================================

[测试] 1.1 读取正常配置文件
[通过] 正常配置文件加载成功

[测试] 1.2 测试缺少必填字段（server_url）
[通过] 正确检测到缺少必填字段

==========================================
测试结果统计
==========================================
通过: 5
失败: 0
总计: 5

✓ 所有测试通过
```

### 测试状态

- 🟢 **[通过]** - 测试成功
- 🔴 **[失败]** - 测试失败，需要检查
- 🟡 **[测试]** - 正在执行

---

## 第四步：处理测试失败

### 常见问题

#### 1. 服务器未运行

**错误信息：**
```
[失败] 服务器未运行
```

**解决方案：**
```bash
cd upgrade-server
make run
```

#### 2. 客户端未编译

**错误信息：**
```
[失败] 找不到 upgrade-client 可执行文件
```

**解决方案：**
```bash
cd upgrade-client
make build
```

#### 3. 端口被占用

**错误信息：**
```
bind: address already in use
```

**解决方案：**
```bash
# 查找占用端口的进程
lsof -i :8080

# 杀死进程
kill -9 <PID>
```

#### 4. 权限问题

**错误信息：**
```
Permission denied
```

**解决方案：**
```bash
chmod +x upgrade-client/scripts/*.sh
```

---

## 第五步：查看详细日志

如果测试失败，可以查看详细日志：

```bash
# 测试会生成临时日志文件
ls -lh upgrade-client/*.log

# 查看日志内容
cat upgrade-client/test_*.log
```

---

## 测试示例

### 示例 1: 测试配置加载

```bash
cd upgrade-client/scripts
./test-01-config-load.sh
```

**预期输出：**
```
==========================================
测试 01: 配置加载测试
==========================================

[测试] 1.1 读取正常配置文件
[通过] 正常配置文件加载成功

[测试] 1.2 测试缺少必填字段（server_url）
[通过] 正确检测到缺少必填字段

[测试] 1.3 测试配置文件不存在
[通过] 正确处理配置文件不存在的情况

[测试] 1.4 测试无效的 TOML 格式
[通过] 正确检测到无效的 TOML 格式

[测试] 1.5 测试使用默认值
[通过] 使用默认值的配置加载成功

==========================================
测试结果统计
==========================================
通过: 5
失败: 0
总计: 5

✓ 所有测试通过
```

### 示例 2: 测试心跳功能

```bash
./test-03-heartbeat.sh
```

这个测试会：
1. 启动客户端
2. 等待 25 秒
3. 检查是否发送了 2-3 次心跳
4. 验证服务器是否记录了心跳

---

## 测试数据清理

测试完成后，清理临时数据：

```bash
cd upgrade-client

# 清理测试数据
rm -rf data
rm -f test_*.log
rm -f test_*.toml

# 重新创建数据目录
mkdir -p data/partition_a data/partition_b
```

---

## 下一步

### 1. 查看测试清单

```bash
cat upgrade-client/scripts/TEST_CHECKLIST.md
```

使用清单跟踪测试进度。

### 2. 查看详细文档

```bash
cat upgrade-client/scripts/README.md
```

了解每个测试的详细说明。

### 3. 自定义测试

参考现有测试脚本，创建自己的测试：

```bash
cp upgrade-client/scripts/test-01-config-load.sh \
   upgrade-client/scripts/test-12-my-test.sh
```

---

## 快速命令参考

```bash
# 启动服务器
cd upgrade-server && make run

# 编译客户端
cd upgrade-client && make build

# 运行所有测试
cd upgrade-client/scripts && ./run-all-tests.sh

# 运行单个测试
cd upgrade-client/scripts && ./test-01-config-load.sh

# 清理测试数据
cd upgrade-client && rm -rf data test_*.log test_*.toml

# 查看服务器日志
cd upgrade-server && tail -f logs/server.log

# 查看客户端日志
cd upgrade-client && tail -f logs/client.log
```

---

## 获取帮助

- 查看 README: `cat upgrade-client/scripts/README.md`
- 查看架构文档: `cat docs/ARCHITECTURE.md`
- 查看 API 文档: `cat docs/SERVER_API.md`

---

## 测试完成检查清单

- [ ] 服务器已启动
- [ ] 客户端已编译
- [ ] 所有测试通过
- [ ] 测试数据已清理
- [ ] 测试结果已记录

祝测试顺利！🎉
