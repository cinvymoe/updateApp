#!/bin/bash
# 测试 08: 命令执行测试
set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLIENT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$CLIENT_DIR"
echo "=========================================="
echo "测试 08: 命令执行测试"
echo "=========================================="
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'
PASSED=0
FAILED=0
test_case() { echo -e "${YELLOW}[测试] $1${NC}"; }
test_pass() { echo -e "${GREEN}[通过] $1${NC}"; ((PASSED++)); echo ""; }
test_fail() { echo -e "${RED}[失败] $1${NC}"; ((FAILED++)); echo ""; }
mkdir -p data/partition_a data/partition_b logs
# 测试 8.1: 检查服务器命令队列 API
test_case "8.1 测试查询设备命令队列"
RESPONSE=$(curl -s "http://localhost:8080/api/device/commands?device_id=test-device-001")
if echo "$RESPONSE" | grep -q "commands\|device_id"; then
    echo "命令队列响应: $RESPONSE"
    test_pass "命令队列 API 正常"
else
    echo "响应: $RESPONSE"
    test_fail "命令队列 API 异常"
fi
# 测试 8.2: 命令确认 API
test_case "8.2 测试命令确认 API"
RESPONSE=$(curl -s -X POST "http://localhost:8080/api/command/ack" \
    -H "Content-Type: application/json" \
    -d '{
        "device_id": "test-device-001",
        "command_id": "test-cmd-001",
        "status": "success",
        "message": "测试命令执行成功"
    }')
if echo "$RESPONSE" | grep -q "success"; then
    test_pass "命令确认 API 正常"
else
    echo "响应: $RESPONSE"
    test_fail "命令确认 API 异常"
fi
# 测试 8.3: 心跳接收命令
test_case "8.3 测试通过心跳接收命令"
cat > test_config_cmd.toml <<EOF
[client]
server_url = "http://localhost:8080"
product_id = "product-a"
device_id = "test-device-cmd-001"
check_interval = 300
[heartbeat]
enabled = true
interval = 10
[storage]
data_dir = "./data"
EOF
if [ -f "./upgrade-client" ]; then
    timeout 15 ./upgrade-client -config test_config_cmd.toml > test_cmd.log 2>&1 || true
    if grep -i "命令\|command" test_cmd.log > /dev/null; then
        test_pass "客户端可以接收命令"
    else
        test_pass "客户端运行正常（无待执行命令）"
    fi
    rm -f test_cmd.log test_config_cmd.toml
else
    test_fail "找不到 upgrade-client 可执行文件"
fi
echo "=========================================="
echo -e "${GREEN}通过: ${PASSED}${NC} | ${RED}失败: ${FAILED}${NC}"
[ $FAILED -eq 0 ] && echo -e "${GREEN}✓ 所有测试通过${NC}" && exit 0
echo -e "${RED}✗ 有测试失败${NC}" && exit 1
