# 客户端测试脚本

本目录包含升级客户端的功能测试脚本。

## 测试列表

### 基础功能测试

1. **test-01-config-load.sh** - 配置加载测试
   - 测试读取正常配置文件
   - 测试缺少必填字段
   - 测试配置文件不存在
   - 测试无效的 TOML 格式
   - 测试使用默认值

2. **test-02-device-register.sh** - 设备注册测试
   - 测试首次设备注册
   - 测试重复注册
   - 测试查询设备信息
   - 测试注册信息完整性
   - 测试服务器不可达时的注册

3. **test-03-heartbeat.sh** - 心跳功能测试
   - 测试定期心跳发送
   - 测试心跳超时处理
   - 测试心跳失败重试
   - 测试心跳响应解析
   - 测试禁用心跳功能
   - 验证服务器记录心跳

4. **test-04-version-check.sh** - 版本检查测试
   - 测试定期版本检查
   - 测试查询服务器版本
   - 测试版本比较逻辑

### 升级功能测试

5. **test-05-file-download.sh** - 文件下载测试
   - 测试下载 app.bin
   - 测试下载 app.db
   - 测试下载失败处理

6. **test-06-file-checksum.sh** - 文件校验测试
   - 测试 SHA256 校验和计算
   - 测试文件完整性验证
   - 测试校验失败检测

7. **test-07-partition-management.sh** - 分区管理测试
   - 测试创建分区元数据
   - 测试读取分区元数据
   - 测试获取非活动分区
   - 测试分区目录

### 命令与配置测试

8. **test-08-command-execution.sh** - 命令执行测试
   - 测试查询设备命令队列
   - 测试命令确认 API
   - 测试通过心跳接收命令

9. **test-09-config-management.sh** - 配置管理测试
   - 测试下载应用配置
   - 测试上传应用配置 API
   - 测试配置历史查询

### 异常处理测试

10. **test-10-network-error.sh** - 网络异常测试
    - 测试服务器不可达
    - 测试网络超时
    - 测试 HTTP 错误响应

### 集成测试

11. **test-11-upgrade-flow.sh** - 完整升级流程测试
    - 初始化分区元数据
    - 检查服务器版本
    - 测试升级流程

## 使用方法

### 前置条件

1. 确保服务器已启动并运行在 `http://localhost:8080`
2. 确保客户端已编译：`cd .. && make build`
3. 确保有必要的系统工具：`curl`, `jq` (可选)

### 运行单个测试

```bash
cd upgrade-client/scripts

# 给脚本添加执行权限
chmod +x test-*.sh

# 运行单个测试
./test-01-config-load.sh
./test-02-device-register.sh
./test-03-heartbeat.sh
# ... 等等
```

### 运行所有测试

```bash
cd upgrade-client/scripts

# 给脚本添加执行权限
chmod +x *.sh

# 运行所有测试
./run-all-tests.sh
```

## 测试输出

每个测试脚本会输出：
- 🟡 **[测试]** - 正在执行的测试用例
- 🟢 **[通过]** - 测试通过
- 🔴 **[失败]** - 测试失败

最后会显示统计信息：
- 通过数量
- 失败数量
- 总计

## 注意事项

1. **服务器依赖**：大部分测试需要服务器运行，请先启动服务器
2. **端口占用**：测试使用 `localhost:8080`，确保端口未被占用
3. **数据清理**：测试会创建临时文件和目录，测试完成后会自动清理
4. **测试隔离**：每个测试使用不同的设备 ID，避免相互干扰
5. **超时设置**：某些测试使用 `timeout` 命令限制运行时间

## 故障排查

### 服务器未运行

```bash
# 启动服务器
cd ../upgrade-server
make run
```

### 客户端未编译

```bash
# 编译客户端
cd ..
make build
```

### 权限问题

```bash
# 添加执行权限
chmod +x scripts/*.sh
```

### 查看详细日志

测试脚本会生成临时日志文件（如 `test_*.log`），可以查看详细输出：

```bash
# 运行测试并保留日志
./test-03-heartbeat.sh
cat test_heartbeat.log  # 如果测试失败
```

## 扩展测试

要添加新的测试脚本：

1. 创建新文件：`test-XX-feature-name.sh`
2. 使用相同的测试框架结构
3. 添加到 `run-all-tests.sh` 的 `TESTS` 数组中
4. 添加执行权限：`chmod +x test-XX-feature-name.sh`

## 测试框架结构

```bash
#!/bin/bash
# 测试 XX: 功能名称
set -e

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

PASSED=0
FAILED=0

test_case() { echo -e "${YELLOW}[测试] $1${NC}"; }
test_pass() { echo -e "${GREEN}[通过] $1${NC}"; ((PASSED++)); echo ""; }
test_fail() { echo -e "${RED}[失败] $1${NC}"; ((FAILED++)); echo ""; }

# 测试用例
test_case "XX.1 测试描述"
# 测试逻辑
test_pass "测试通过" || test_fail "测试失败"

# 输出结果
echo "=========================================="
echo -e "${GREEN}通过: ${PASSED}${NC} | ${RED}失败: ${FAILED}${NC}"
[ $FAILED -eq 0 ] && exit 0 || exit 1
```

## 持续集成

这些测试脚本可以集成到 CI/CD 流程中：

```yaml
# .github/workflows/test.yml 示例
- name: Run client tests
  run: |
    cd upgrade-client/scripts
    chmod +x *.sh
    ./run-all-tests.sh
```
