#!/bin/bash

# 测试 02: 设备注册测试
# 测试客户端能否正确向服务器注册设备信息

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLIENT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$CLIENT_DIR"

echo "=========================================="
echo "测试 02: 设备注册测试"
echo "=========================================="
echo ""

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

PASSED=0
FAILED=0

test_case() {
    echo -e "${YELLOW}[测试] $1${NC}"
}

test_pass() {
    echo -e "${GREEN}[通过] $1${NC}"
    ((PASSED++))
    echo ""
}

test_fail() {
    echo -e "${RED}[失败] $1${NC}"
    ((FAILED++))
    echo ""
}

# 检查服务器是否运行
check_server() {
    curl -s http://localhost:8080/api/version?product_id=product-a > /dev/null 2>&1
    return $?
}

# 准备测试环境
echo "准备测试环境..."
mkdir -p data/partition_a data/partition_b logs

# 创建测试配置
cat > test_config.toml <<EOF
[client]
server_url = "http://localhost:8080"
product_id = "product-a"
device_id = "test-device-register-001"
device_name = "注册测试设备"
check_interval = 300

[heartbeat]
enabled = false
interval = 60
timeout = 10

[storage]
data_dir = "./data"
max_rollback = 3

[logging]
level = "info"
output = "stdout"
EOF

# 测试 2.1: 检查服务器连接
test_case "2.1 检查服务器是否运行"
if check_server; then
    test_pass "服务器运行正常"
else
    test_fail "服务器未运行，请先启动服务器: cd ../upgrade-server && make run"
    echo "=========================================="
    echo -e "${RED}测试中止: 服务器未运行${NC}"
    exit 1
fi

# 测试 2.2: 首次注册
test_case "2.2 测试首次设备注册"
if [ -f "./upgrade-client" ]; then
    # 启动客户端并捕获输出
    timeout 5 ./upgrade-client -config test_config.toml > test_register.log 2>&1 || true
    
    # 检查日志中是否有注册成功的信息
    if grep -i "注册成功\|register.*success" test_register.log > /dev/null; then
        test_pass "设备首次注册成功"
    else
        echo "客户端输出:"
        cat test_register.log
        test_fail "设备首次注册失败"
    fi
    rm -f test_register.log
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

# 测试 2.3: 查询注册的设备信息
test_case "2.3 查询服务器上的设备信息"
DEVICE_INFO=$(curl -s http://localhost:8080/api/device/test-device-register-001)
if echo "$DEVICE_INFO" | grep -q "test-device-register-001"; then
    echo "设备信息:"
    echo "$DEVICE_INFO" | jq '.' 2>/dev/null || echo "$DEVICE_INFO"
    test_pass "成功查询到注册的设备信息"
else
    echo "响应: $DEVICE_INFO"
    test_fail "未能查询到设备信息"
fi

# 测试 2.4: 重复注册
test_case "2.4 测试重复注册（应该更新设备信息）"
if [ -f "./upgrade-client" ]; then
    timeout 5 ./upgrade-client -config test_config.toml > test_register2.log 2>&1 || true
    
    if grep -i "注册成功\|register.*success" test_register2.log > /dev/null; then
        test_pass "重复注册处理正常"
    else
        echo "客户端输出:"
        cat test_register2.log
        test_fail "重复注册失败"
    fi
    rm -f test_register2.log
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

# 测试 2.5: 注册信息完整性
test_case "2.5 验证注册信息完整性"
DEVICE_INFO=$(curl -s http://localhost:8080/api/device/test-device-register-001)
REQUIRED_FIELDS=("device_id" "product_id" "device_name" "current_version")
ALL_PRESENT=true

for field in "${REQUIRED_FIELDS[@]}"; do
    if ! echo "$DEVICE_INFO" | grep -q "\"$field\""; then
        echo "缺少字段: $field"
        ALL_PRESENT=false
    fi
done

if [ "$ALL_PRESENT" = true ]; then
    test_pass "注册信息包含所有必需字段"
else
    echo "设备信息: $DEVICE_INFO"
    test_fail "注册信息缺少必需字段"
fi

# 测试 2.6: 服务器不可达时的注册
test_case "2.6 测试服务器不可达时的注册处理"
cat > test_config_bad_server.toml <<EOF
[client]
server_url = "http://localhost:9999"
product_id = "product-a"
device_id = "test-device-register-002"
check_interval = 300

[heartbeat]
enabled = false
interval = 60
timeout = 5

[storage]
data_dir = "./data"
EOF

if [ -f "./upgrade-client" ]; then
    timeout 8 ./upgrade-client -config test_config_bad_server.toml > test_register_fail.log 2>&1 || true
    
    if grep -i "注册失败\|connection refused\|timeout\|error" test_register_fail.log > /dev/null; then
        test_pass "正确处理服务器不可达的情况"
    else
        echo "客户端输出:"
        cat test_register_fail.log
        test_fail "未能正确处理服务器不可达"
    fi
    rm -f test_register_fail.log test_config_bad_server.toml
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

# 清理
rm -f test_config.toml

# 输出测试结果
echo "=========================================="
echo "测试结果统计"
echo "=========================================="
echo -e "${GREEN}通过: ${PASSED}${NC}"
echo -e "${RED}失败: ${FAILED}${NC}"
echo "总计: $((PASSED + FAILED))"
echo ""

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}✓ 所有测试通过${NC}"
    exit 0
else
    echo -e "${RED}✗ 有测试失败${NC}"
    exit 1
fi
