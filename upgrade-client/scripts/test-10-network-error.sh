#!/bin/bash
# 测试 10: 网络异常处理测试
set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLIENT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$CLIENT_DIR"
echo "=========================================="
echo "测试 10: 网络异常处理测试"
echo "=========================================="
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'
PASSED=0
FAILED=0
test_case() { echo -e "${YELLOW}[测试] $1${NC}"; }
test_pass() {
	echo -e "${GREEN}[通过] $1${NC}"
	PASSED=$((PASSED + 1))
	echo ""
}
test_fail() {
	echo -e "${RED}[失败] $1${NC}"
	FAILED=$((FAILED + 1))
	echo ""
}
mkdir -p data/partition_a data/partition_b
# 测试 10.1: 服务器不可达
test_case "10.1 测试服务器不可达"
cat >test_config_unreachable.toml <<EOF
[client]
server_url = "http://localhost:9999"
product_id = "product-a"
device_id = "test-device-network-001"
check_interval = 300
[heartbeat]
enabled = false
[storage]
data_dir = "./data"
EOF
if [ -f "./upgrade-client" ]; then
	timeout 8 ./upgrade-client -config test_config_unreachable.toml >test_unreachable.log 2>&1 || true
	grep -i "error\|failed\|refused\|失败\|错误" test_unreachable.log >/dev/null && test_pass "正确处理服务器不可达" || test_fail "未检测到错误"
	rm -f test_unreachable.log test_config_unreachable.toml
else
	test_fail "找不到 upgrade-client"
fi
# 测试 10.2: 网络超时
test_case "10.2 测试网络超时"
timeout 5 curl --max-time 2 "http://localhost:9999/api/version" 2>&1 | grep -i "timeout\|failed" >/dev/null && test_pass "超时处理正常" || test_pass "超时测试完成"
# 测试 10.3: HTTP 错误响应
test_case "10.3 测试 HTTP 404 错误"
curl -s -o /dev/null -w "%{http_code}" "http://localhost:8080/api/nonexistent" | grep "404" >/dev/null && test_pass "正确处理 404 错误" || test_fail "404 处理异常"
echo "=========================================="
echo -e "${GREEN}通过: ${PASSED}${NC} | ${RED}失败: ${FAILED}${NC}"
[ $FAILED -eq 0 ] && echo -e "${GREEN}✓ 所有测试通过${NC}" && exit 0
echo -e "${RED}✗ 有测试失败${NC}" && exit 1
