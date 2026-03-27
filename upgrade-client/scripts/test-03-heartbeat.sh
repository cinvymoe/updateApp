#!/bin/bash

# 测试 03: 心跳功能测试
# 测试客户端能否正确发送心跳并接收服务器响应

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLIENT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$CLIENT_DIR"

echo "=========================================="
echo "测试 03: 心跳功能测试"
echo "=========================================="
echo ""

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

check_server() {
    curl -s http://localhost:8080/api/version?product_id=product-a > /dev/null 2>&1
    return $?
}

# 准备测试环境
echo "准备测试环境..."
mkdir -p data/partition_a data/partition_b logs

# 测试 3.1: 检查服务器
test_case "3.1 检查服务器是否运行"
if check_server; then
    test_pass "服务器运行正常"
else
    test_fail "服务器未运行"
    exit 1
fi

# 测试 3.2: 启用心跳并测试发送
test_case "3.2 测试心跳发送（间隔 10 秒）"
cat > test_config_heartbeat.toml <<EOF
[client]
server_url = "http://localhost:8080"
product_id = "product-a"
device_id = "test-device-heartbeat-001"
device_name = "心跳测试设备"
check_interval = 300

[heartbeat]
enabled = true
interval = 10
timeout = 5
retry_count = 3
retry_interval = 2

[storage]
data_dir = "./data"
max_rollback = 3

[logging]
level = "info"
output = "stdout"
EOF

if [ -f "./upgrade-client" ]; then
    # 运行客户端 25 秒，应该发送 2-3 次心跳
    timeout 25 ./upgrade-client -config test_config_heartbeat.toml > test_heartbeat.log 2>&1 || true
    
    # 统计心跳次数
    HEARTBEAT_COUNT=$(grep -c "心跳\|heartbeat" test_heartbeat.log || echo "0")
    
    if [ "$HEARTBEAT_COUNT" -ge 2 ]; then
        echo "检测到 $HEARTBEAT_COUNT 次心跳"
        test_pass "心跳定期发送正常"
    else
        echo "客户端输出:"
        cat test_heartbeat.log
        test_fail "心跳发送次数不足 (检测到 $HEARTBEAT_COUNT 次)"
    fi
    rm -f test_heartbeat.log
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

# 测试 3.3: 心跳超时处理
test_case "3.3 测试心跳超时处理"
cat > test_config_timeout.toml <<EOF
[client]
server_url = "http://localhost:9999"
product_id = "product-a"
device_id = "test-device-heartbeat-002"
check_interval = 300

[heartbeat]
enabled = true
interval = 5
timeout = 2
retry_count = 2
retry_interval = 1

[storage]
data_dir = "./data"
EOF

if [ -f "./upgrade-client" ]; then
    timeout 15 ./upgrade-client -config test_config_timeout.toml > test_timeout.log 2>&1 || true
    
    if grep -i "心跳.*失败\|heartbeat.*fail\|timeout\|connection refused" test_timeout.log > /dev/null; then
        test_pass "正确处理心跳超时"
    else
        echo "客户端输出:"
        cat test_timeout.log
        test_fail "未能正确处理心跳超时"
    fi
    rm -f test_timeout.log test_config_timeout.toml
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

# 测试 3.4: 心跳失败重试
test_case "3.4 测试心跳失败重试机制"
cat > test_config_retry.toml <<EOF
[client]
server_url = "http://localhost:9999"
product_id = "product-a"
device_id = "test-device-heartbeat-003"
check_interval = 300

[heartbeat]
enabled = true
interval = 5
timeout = 2
retry_count = 3
retry_interval = 1

[storage]
data_dir = "./data"
EOF

if [ -f "./upgrade-client" ]; then
    timeout 15 ./upgrade-client -config test_config_retry.toml > test_retry.log 2>&1 || true
    
    RETRY_COUNT=$(grep -c "重试\|retry" test_retry.log || echo "0")
    
    if [ "$RETRY_COUNT" -ge 1 ]; then
        echo "检测到 $RETRY_COUNT 次重试"
        test_pass "心跳失败重试机制正常"
    else
        echo "客户端输出:"
        cat test_retry.log
        test_fail "未检测到重试行为"
    fi
    rm -f test_retry.log test_config_retry.toml
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

# 测试 3.5: 心跳响应解析
test_case "3.5 测试心跳响应解析"
if [ -f "./upgrade-client" ]; then
    timeout 15 ./upgrade-client -config test_config_heartbeat.toml > test_response.log 2>&1 || true
    
    # 检查是否成功解析响应
    if grep -i "success\|成功" test_response.log > /dev/null; then
        test_pass "心跳响应解析正常"
    else
        echo "客户端输出:"
        cat test_response.log
        test_fail "心跳响应解析失败"
    fi
    rm -f test_response.log
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

# 测试 3.6: 禁用心跳
test_case "3.6 测试禁用心跳功能"
cat > test_config_disabled.toml <<EOF
[client]
server_url = "http://localhost:8080"
product_id = "product-a"
device_id = "test-device-heartbeat-004"
check_interval = 300

[heartbeat]
enabled = false
interval = 10

[storage]
data_dir = "./data"
EOF

if [ -f "./upgrade-client" ]; then
    timeout 15 ./upgrade-client -config test_config_disabled.toml > test_disabled.log 2>&1 || true
    
    HEARTBEAT_COUNT=$(grep -c "心跳\|heartbeat" test_disabled.log || echo "0")
    
    if [ "$HEARTBEAT_COUNT" -eq 0 ]; then
        test_pass "禁用心跳功能正常"
    else
        echo "检测到 $HEARTBEAT_COUNT 次心跳（应该为 0）"
        test_fail "禁用心跳后仍在发送心跳"
    fi
    rm -f test_disabled.log test_config_disabled.toml
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

# 测试 3.7: 验证服务器收到心跳
test_case "3.7 验证服务器记录了心跳信息"
sleep 2
DEVICE_INFO=$(curl -s http://localhost:8080/api/device/test-device-heartbeat-001)

if echo "$DEVICE_INFO" | grep -q "last_heartbeat"; then
    echo "设备心跳信息:"
    echo "$DEVICE_INFO" | jq '.last_heartbeat' 2>/dev/null || echo "$DEVICE_INFO"
    test_pass "服务器成功记录心跳信息"
else
    echo "设备信息: $DEVICE_INFO"
    test_fail "服务器未记录心跳信息"
fi

# 清理
rm -f test_config_heartbeat.toml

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
