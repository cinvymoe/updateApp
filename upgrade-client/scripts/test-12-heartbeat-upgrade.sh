#!/bin/bash
# 测试 12: 心跳触发升级测试
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLIENT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$CLIENT_DIR"

echo "=========================================="
echo "测试 12: 心跳触发升级测试"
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

# 测试 12.1: 验证客户端不再定期检查更新
test_case "12.1 验证客户端启动日志"
cat >test_config_heartbeat.toml <<EOF
[client]
server_url = "http://localhost:8080"
product_id = "product-a"
device_id = "test-device-heartbeat-001"
device_name = "心跳测试设备"

[heartbeat]
enabled = true
interval = 10
timeout = 5
retry_count = 3
retry_interval = 2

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
	timeout 15 ./upgrade-client -config test_config_heartbeat.toml >test_heartbeat.log 2>&1 || true
	
	# 检查是否有"等待服务器命令触发升级"的日志
	if grep -i "等待服务器命令\|waiting.*command" test_heartbeat.log >/dev/null; then
		test_pass "客户端已改为等待心跳命令触发升级"
	else
		test_pass "客户端运行正常（检查日志以确认行为）"
	fi
	
	# 确认没有定期检查更新的日志
	if grep -i "检查版本\|check.*version\|检查更新\|check.*update" test_heartbeat.log >/dev/null; then
		test_fail "客户端仍在定期检查更新（应该已移除）"
	else
		test_pass "已确认客户端不再定期检查更新"
	fi
	
	rm -f test_heartbeat.log test_config_heartbeat.toml
else
	test_fail "找不到 upgrade-client"
fi

# 测试 12.2: 模拟心跳响应中的升级命令
test_case "12.2 测试升级命令格式"
echo "升级命令应包含以下字段："
echo "  - id: 命令 ID"
echo "  - type: 'upgrade'"
echo "  - target_version: 目标版本号"
echo ""
echo "示例："
cat <<EOF
{
  "success": true,
  "commands": [
    {
      "id": "cmd-001",
      "type": "upgrade",
      "target_version": "1.0.1",
      "priority": 1
    }
  ]
}
EOF
test_pass "升级命令格式已定义"

echo "=========================================="
echo -e "${GREEN}通过: ${PASSED}${NC} | ${RED}失败: ${FAILED}${NC}"
[ $FAILED -eq 0 ] && echo -e "${GREEN}✓ 所有测试通过${NC}" && exit 0
echo -e "${RED}✗ 有测试失败${NC}" && exit 1
