# 客户端测试脚本索引

## 📋 文档列表

| 文档 | 说明 |
|------|------|
| [README.md](README.md) | 测试脚本详细说明文档 |
| [QUICKSTART.md](QUICKSTART.md) | 快速开始指南 |
| [TEST_CHECKLIST.md](TEST_CHECKLIST.md) | 测试清单和进度跟踪 |
| [TEST_REPORT_TEMPLATE.md](TEST_REPORT_TEMPLATE.md) | 测试报告模板 |
| [INDEX.md](INDEX.md) | 本文档 - 索引导航 |

---

## 🧪 测试脚本列表

### 基础功能测试

| 脚本 | 测试内容 | 测试用例数 |
|------|---------|-----------|
| [test-01-config-load.sh](test-01-config-load.sh) | 配置加载测试 | 5 |
| [test-02-device-register.sh](test-02-device-register.sh) | 设备注册测试 | 6 |
| [test-03-heartbeat.sh](test-03-heartbeat.sh) | 心跳功能测试 | 7 |
| [test-04-version-check.sh](test-04-version-check.sh) | 版本检查测试 | 4 |

### 升级功能测试

| 脚本 | 测试内容 | 测试用例数 |
|------|---------|-----------|
| [test-05-file-download.sh](test-05-file-download.sh) | 文件下载测试 | 3 |
| [test-06-file-checksum.sh](test-06-file-checksum.sh) | 文件校验测试 | 3 |
| [test-07-partition-management.sh](test-07-partition-management.sh) | 分区管理测试 | 4 |

### 命令与配置测试

| 脚本 | 测试内容 | 测试用例数 |
|------|---------|-----------|
| [test-08-command-execution.sh](test-08-command-execution.sh) | 命令执行测试 | 3 |
| [test-09-config-management.sh](test-09-config-management.sh) | 配置管理测试 | 3 |

### 异常处理测试

| 脚本 | 测试内容 | 测试用例数 |
|------|---------|-----------|
| [test-10-network-error.sh](test-10-network-error.sh) | 网络异常测试 | 3 |

### 集成测试

| 脚本 | 测试内容 | 测试用例数 |
|------|---------|-----------|
| [test-11-upgrade-flow.sh](test-11-upgrade-flow.sh) | 完整升级流程测试 | 3 |

---

## 🛠️ 工具脚本

| 脚本 | 说明 |
|------|------|
| [run-all-tests.sh](run-all-tests.sh) | 运行所有测试的主脚本 |
| [test-helper.sh](test-helper.sh) | 测试辅助函数库 |
| [test-example.sh](test-example.sh) | 测试示例脚本 |
| [test-client.sh](test-client.sh) | 原始客户端测试脚本 |

---

## 📦 构建工具

| 文件 | 说明 |
|------|------|
| [Makefile](Makefile) | Make 构建文件，简化测试操作 |

---

## 🚀 快速开始

### 1. 查看帮助

```bash
# 查看 Makefile 帮助
make help

# 查看辅助函数列表
./test-helper.sh
```

### 2. 运行测试

```bash
# 运行所有测试
make test-all

# 运行基础功能测试
make test-basic

# 运行单个测试
make test-01
```

### 3. 查看文档

```bash
# 快速开始
cat QUICKSTART.md

# 详细说明
cat README.md

# 测试清单
cat TEST_CHECKLIST.md
```

---

## 📊 测试统计

| 类别 | 脚本数 | 测试用例数 | 预计时间 |
|------|--------|-----------|---------|
| 基础功能测试 | 4 | 22 | ~3 分钟 |
| 升级功能测试 | 3 | 10 | ~2 分钟 |
| 命令与配置测试 | 2 | 6 | ~1 分钟 |
| 异常处理测试 | 1 | 3 | ~1 分钟 |
| 集成测试 | 1 | 3 | ~1 分钟 |
| **总计** | **11** | **44** | **~8 分钟** |

---

## 🎯 测试覆盖范围

### 功能覆盖

- ✅ 配置加载与验证
- ✅ 设备注册与管理
- ✅ 心跳机制
- ✅ 版本检查
- ✅ 文件下载
- ✅ 文件校验（SHA256）
- ✅ 分区管理
- ✅ 命令执行
- ✅ 配置管理
- ✅ 网络异常处理
- ✅ 完整升级流程

### API 覆盖

- ✅ GET /api/version
- ✅ GET /api/device/:device_id
- ✅ POST /api/device/register
- ✅ POST /api/heartbeat
- ✅ GET /api/download/bin
- ✅ GET /api/download/db
- ✅ GET /api/download/config
- ✅ GET /api/device/commands
- ✅ POST /api/command/ack
- ✅ POST /api/device/config/upload
- ✅ GET /api/device/config/history

---

## 📝 使用场景

### 场景 1: 开发阶段

```bash
# 快速验证功能
make test-01  # 测试配置加载
make test-02  # 测试设备注册
```

### 场景 2: 提交前检查

```bash
# 运行所有测试
make test-all
```

### 场景 3: CI/CD 集成

```bash
# 在 CI 脚本中
cd upgrade-client/scripts
./run-all-tests.sh
```

### 场景 4: 问题排查

```bash
# 运行特定类别的测试
make test-basic      # 基础功能
make test-upgrade    # 升级功能
make test-error      # 异常处理
```

---

## 🔧 自定义测试

### 创建新测试

1. 复制模板：
```bash
cp test-01-config-load.sh test-12-my-test.sh
```

2. 修改测试内容

3. 添加到 Makefile：
```makefile
test-12: check prepare
	@./test-12-my-test.sh
```

4. 添加到 run-all-tests.sh：
```bash
TESTS=(
    ...
    "test-12-my-test.sh"
)
```

### 使用辅助函数

```bash
#!/bin/bash
# 加载辅助函数
source scripts/test-helper.sh

# 使用辅助函数
print_test_header "我的测试"
check_server || exit 1
create_test_config "my_config.toml" "my-device-001"
```

---

## 📚 相关文档

- [架构文档](../../docs/ARCHITECTURE.md)
- [服务器 API 文档](../../docs/SERVER_API.md)
- [配置说明](../../docs/CONFIG.md)
- [客户端 README](../README.md)

---

## 🤝 贡献指南

### 添加新测试

1. 遵循现有测试脚本的结构
2. 使用 test-helper.sh 中的辅助函数
3. 添加清晰的测试用例说明
4. 更新相关文档

### 报告问题

1. 运行测试并记录输出
2. 填写 TEST_REPORT_TEMPLATE.md
3. 提供详细的错误信息和日志

---

## 📞 获取帮助

- 查看 [QUICKSTART.md](QUICKSTART.md) 快速开始
- 查看 [README.md](README.md) 详细说明
- 运行 `make help` 查看可用命令
- 运行 `./test-helper.sh` 查看辅助函数

---

**最后更新**: 2026-03-27  
**维护者**: 开发团队  
**版本**: 1.0.0
