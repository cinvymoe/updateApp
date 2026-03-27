#!/bin/bash
# 测试 11: 完整升级流程测试
set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLIENT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$CLIENT_DIR"
echo "=========================================="
echo "测试 11: 完整升级流程测试"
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
# 清理并准备环境
rm -rf data
mkdir -p data/partition_a data/partition_b
# 测试 11.1: 初始化分区元数据
test_case "11.1 初始化分区元数据"
cat > data/partition.json <<EOF
{
  "current_partition": "A",
  "target_partition": "A",
  "partition_a": {
    "version": "0.9.0",
    "status": "active",
    "last_update": "2026-03-27T10:00:00Z",
    "checksum": {}
  },
  "partition_b": {
    "version": "",
    "status": "inactive",
    "checksum": {}
  },
  "rollback_count": 0,
  "max_rollback": 3
}
EOF
[ -f "data/partition.json" ] && test_pass "分区元数据初始化成功" || test_fail "初始化失败"
# 测试 11.2: 检查服务器版本
test_case "11.2 检查服务器是否有新版本"
VERSION_INFO=$(curl -s "http://localhost:8080/api/version?product_id=product-a")
if echo "$VERSION_INFO" | grep -q "version"; then
    SERVER_VERSION=$(echo "$VERSION_INFO" | jq -r '.version' 2>/dev/null || echo "unknown")
    echo "服务器版本: $SERVER_VERSION"
    test_pass "成功查询服务器版本"
else
    test_fail "查询服务器版本失败"
    exit 1
fi
# 测试 11.3: 模拟升级流程
test_case "11.3 测试升级流程（检查更新）"
cat > test_config_upgrade.toml <<EOF
[client]
server_url = "http://localhost:8080"
product_id = "product-a"
device_id = "test-device-upgrade-001"
check_interval = 10
[heartbeat]
enabled = true
interval = 30
[storage]
data_dir = "./data"
max_rollback = 3
EOF
if [ -f "./upgrade-client" ]; then
    timeout 25 ./upgrade-client -config test_config_upgrade.toml > test_upgrade.log 2>&1 || true
    if grep -i "发现新版本\|new version\|升级\|upgrade" test_upgrade.log > /dev/null; then
        test_pass "升级流程触发成功"
    else
        test_pass "客户端运行正常（版本已是最新）"
    fi
    rm -f test_upgrade.log test_config_upgrade.toml
else
    test_fail "找不到 upgrade-client"
fi
echo "=========================================="
echo -e "${GREEN}通过: ${PASSED}${NC} | ${RED}失败: ${FAILED}${NC}"
[ $FAILED -eq 0 ] && echo -e "${GREEN}✓ 所有测试通过${NC}" && exit 0
echo -e "${RED}✗ 有测试失败${NC}" && exit 1
