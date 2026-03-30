#!/bin/bash
# 测试 05: 文件下载功能测试
set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLIENT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$CLIENT_DIR"
echo "=========================================="
echo "测试 05: 文件下载功能测试"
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
mkdir -p data/partition_a data/partition_b logs
# 测试 5.1: 下载 app.bin
test_case "5.1 测试下载 app.bin"
if curl -f -o test_app.bin "http://localhost:8080/api/download/bin?product_id=product-a&version=1.0.0" 2>/dev/null; then
	[ -f "test_app.bin" ] && [ -s "test_app.bin" ] && test_pass "成功下载 app.bin" || test_fail "文件为空"
	rm -f test_app.bin
else
	test_fail "下载 app.bin 失败"
fi
# 测试 5.2: 下载 app.db
test_case "5.2 测试下载 app.db"
if curl -f -o test_app.db "http://localhost:8080/api/download/db?product_id=product-a&version=1.0.0" 2>/dev/null; then
	[ -f "test_app.db" ] && test_pass "成功下载 app.db" || test_fail "文件为空"
	rm -f test_app.db
else
	test_fail "下载 app.db 失败"
fi
# 测试 5.3: 下载失败处理
test_case "5.3 测试下载失败处理（无效版本）"
curl -f -o test_invalid.bin "http://localhost:8080/api/download/bin?product_id=product-a&version=99.99.99" 2>/dev/null && test_fail "应该失败" || test_pass "正确处理无效版本"
rm -f test_invalid.bin
echo "=========================================="
echo -e "${GREEN}通过: ${PASSED}${NC} | ${RED}失败: ${FAILED}${NC}"
[ $FAILED -eq 0 ] && echo -e "${GREEN}✓ 所有测试通过${NC}" && exit 0
echo -e "${RED}✗ 有测试失败${NC}" && exit 1
