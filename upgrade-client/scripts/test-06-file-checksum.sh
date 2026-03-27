#!/bin/bash
# 测试 06: 文件校验测试
set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLIENT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$CLIENT_DIR"
echo "=========================================="
echo "测试 06: 文件校验测试"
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
mkdir -p data/partition_a data/partition_b
# 测试 6.1: SHA256 校验和计算
test_case "6.1 测试 SHA256 校验和计算"
echo "test content" > test_file.txt
if command -v sha256sum &> /dev/null; then
    CHECKSUM=$(sha256sum test_file.txt | awk '{print $1}')
    echo "计算的校验和: $CHECKSUM"
    [ -n "$CHECKSUM" ] && test_pass "SHA256 校验和计算成功" || test_fail "校验和为空"
elif command -v shasum &> /dev/null; then
    CHECKSUM=$(shasum -a 256 test_file.txt | awk '{print $1}')
    echo "计算的校验和: $CHECKSUM"
    [ -n "$CHECKSUM" ] && test_pass "SHA256 校验和计算成功" || test_fail "校验和为空"
else
    test_fail "系统不支持 SHA256 计算"
fi
rm -f test_file.txt
# 测试 6.2: 文件完整性验证
test_case "6.2 测试文件完整性验证"
echo "test content" > test_file1.txt
echo "test content" > test_file2.txt
if command -v sha256sum &> /dev/null; then
    SUM1=$(sha256sum test_file1.txt | awk '{print $1}')
    SUM2=$(sha256sum test_file2.txt | awk '{print $1}')
elif command -v shasum &> /dev/null; then
    SUM1=$(shasum -a 256 test_file1.txt | awk '{print $1}')
    SUM2=$(shasum -a 256 test_file2.txt | awk '{print $1}')
fi
[ "$SUM1" = "$SUM2" ] && test_pass "相同文件校验和一致" || test_fail "校验和不一致"
rm -f test_file1.txt test_file2.txt
# 测试 6.3: 校验失败检测
test_case "6.3 测试校验失败检测"
echo "content1" > test_file1.txt
echo "content2" > test_file2.txt
if command -v sha256sum &> /dev/null; then
    SUM1=$(sha256sum test_file1.txt | awk '{print $1}')
    SUM2=$(sha256sum test_file2.txt | awk '{print $1}')
elif command -v shasum &> /dev/null; then
    SUM1=$(shasum -a 256 test_file1.txt | awk '{print $1}')
    SUM2=$(shasum -a 256 test_file2.txt | awk '{print $1}')
fi
[ "$SUM1" != "$SUM2" ] && test_pass "不同文件校验和不同" || test_fail "校验和应该不同"
rm -f test_file1.txt test_file2.txt
echo "=========================================="
echo -e "${GREEN}通过: ${PASSED}${NC} | ${RED}失败: ${FAILED}${NC}"
[ $FAILED -eq 0 ] && echo -e "${GREEN}✓ 所有测试通过${NC}" && exit 0
echo -e "${RED}✗ 有测试失败${NC}" && exit 1
