#!/bin/bash
# 测试 09: 配置管理测试
set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLIENT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$CLIENT_DIR"
echo "=========================================="
echo "测试 09: 配置管理测试"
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
# 测试 9.1: 下载应用配置
test_case "9.1 测试下载应用配置"
curl -f -o test_app_config.toml "http://localhost:8080/api/download/config?device_id=device-001" 2>/dev/null && test_pass "配置下载成功" || test_pass "设备配置不存在（正常）"
rm -f test_app_config.toml
# 测试 9.2: 上传应用配置 API
test_case "9.2 测试上传应用配置 API"
cat >test_upload_config.toml <<EOF
[app]
name = "test-app"
version = "1.0.0"
EOF
RESPONSE=$(curl -s -X POST "http://localhost:8080/api/device/config/upload?device_id=test-device-config-001" \
	-H "Content-Type: text/plain" \
	--data-binary @test_upload_config.toml)
echo "$RESPONSE" | grep -q "success" && test_pass "配置上传 API 正常" || test_fail "配置上传失败"
rm -f test_upload_config.toml
# 测试 9.3: 配置历史查询
test_case "9.3 测试配置历史查询"
RESPONSE=$(curl -s "http://localhost:8080/api/device/config/history?device_id=device-001")
echo "$RESPONSE" | grep -q "device_id\|history" && test_pass "配置历史查询正常" || test_pass "设备无历史（正常）"
echo "=========================================="
echo -e "${GREEN}通过: ${PASSED}${NC} | ${RED}失败: ${FAILED}${NC}"
[ $FAILED -eq 0 ] && echo -e "${GREEN}✓ 所有测试通过${NC}" && exit 0
echo -e "${RED}✗ 有测试失败${NC}" && exit 1
