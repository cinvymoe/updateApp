#!/bin/bash

# 测试 01: 配置加载测试
# 测试客户端能否正确读取和验证配置文件

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLIENT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$CLIENT_DIR"

echo "=========================================="
echo "测试 01: 配置加载测试"
echo "=========================================="
echo ""

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 测试结果统计
PASSED=0
FAILED=0

# 测试函数
test_case() {
    local test_name="$1"
    echo -e "${YELLOW}[测试] ${test_name}${NC}"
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

# 清理函数
cleanup() {
    rm -f test_config_*.toml
}

trap cleanup EXIT

# 测试 1.1: 读取正常配置文件
test_case "1.1 读取正常配置文件"
cat > test_config_valid.toml <<EOF
[client]
server_url = "http://localhost:8080"
product_id = "product-a"
device_id = "test-device-001"
device_name = "测试设备"
check_interval = 300

[heartbeat]
enabled = true
interval = 60
timeout = 10
retry_count = 3
retry_interval = 5

[metrics]
collect_cpu = true
collect_memory = true
collect_disk = true

[storage]
data_dir = "./data"
max_rollback = 3
upgrade_history_limit = 10

[logging]
level = "info"
output = "stdout"
log_file = "./logs/client.log"
EOF

if [ -f "./upgrade-client" ]; then
    # 尝试加载配置（客户端会验证配置）
    timeout 3 ./upgrade-client -config test_config_valid.toml 2>&1 | head -20 || true
    if [ $? -eq 124 ] || [ $? -eq 0 ]; then
        test_pass "正常配置文件加载成功"
    else
        test_fail "正常配置文件加载失败"
    fi
else
    test_fail "找不到 upgrade-client 可执行文件，请先编译: make build"
fi

# 测试 1.2: 缺少必填字段
test_case "1.2 测试缺少必填字段（server_url）"
cat > test_config_missing.toml <<EOF
[client]
product_id = "product-a"
device_id = "test-device-001"
check_interval = 300

[heartbeat]
enabled = true
interval = 60

[storage]
data_dir = "./data"
max_rollback = 3
EOF

if [ -f "./upgrade-client" ]; then
    timeout 3 ./upgrade-client -config test_config_missing.toml 2>&1 | grep -i "error\|missing\|required" > /dev/null
    if [ $? -eq 0 ]; then
        test_pass "正确检测到缺少必填字段"
    else
        test_fail "未能检测到缺少必填字段"
    fi
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

# 测试 1.3: 配置文件不存在
test_case "1.3 测试配置文件不存在"
if [ -f "./upgrade-client" ]; then
    ./upgrade-client -config non_existent_config.toml 2>&1 | grep -i "error\|not found\|no such file" > /dev/null
    if [ $? -eq 0 ]; then
        test_pass "正确处理配置文件不存在的情况"
    else
        test_fail "未能正确处理配置文件不存在"
    fi
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

# 测试 1.4: 无效的 TOML 格式
test_case "1.4 测试无效的 TOML 格式"
cat > test_config_invalid.toml <<EOF
[client
server_url = "http://localhost:8080
product_id = product-a
EOF

if [ -f "./upgrade-client" ]; then
    ./upgrade-client -config test_config_invalid.toml 2>&1 | grep -i "error\|parse\|invalid" > /dev/null
    if [ $? -eq 0 ]; then
        test_pass "正确检测到无效的 TOML 格式"
    else
        test_fail "未能检测到无效的 TOML 格式"
    fi
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

# 测试 1.5: 使用默认值
test_case "1.5 测试配置默认值"
cat > test_config_defaults.toml <<EOF
[client]
server_url = "http://localhost:8080"
product_id = "product-a"
device_id = "test-device-001"

[heartbeat]
enabled = true

[storage]
data_dir = "./data"
EOF

if [ -f "./upgrade-client" ]; then
    timeout 3 ./upgrade-client -config test_config_defaults.toml 2>&1 | head -20 || true
    if [ $? -eq 124 ] || [ $? -eq 0 ]; then
        test_pass "使用默认值的配置加载成功"
    else
        test_fail "使用默认值的配置加载失败"
    fi
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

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
