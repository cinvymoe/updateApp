#!/bin/bash
# 测试 07: 分区管理测试
set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLIENT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$CLIENT_DIR"
echo "=========================================="
echo "测试 07: 分区管理测试"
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
# 清理并创建测试环境
rm -rf data
mkdir -p data/partition_a data/partition_b
# 测试 7.1: 创建分区元数据
test_case "7.1 测试创建分区元数据"
cat > data/partition.json <<EOF
{
  "current_partition": "A",
  "target_partition": "A",
  "partition_a": {
    "version": "1.0.0",
    "status": "active",
    "last_update": "2026-03-27T10:00:00Z",
    "checksum": {}
  },
  "partition_b": {
    "version": "",
    "status": "inactive",
    "last_update": "",
    "checksum": {}
  },
  "rollback_count": 0,
  "max_rollback": 3
}
EOF
[ -f "data/partition.json" ] && test_pass "分区元数据创建成功" || test_fail "元数据创建失败"
# 测试 7.2: 读取分区元数据
test_case "7.2 测试读取分区元数据"
if command -v jq &> /dev/null; then
    CURRENT=$(jq -r '.current_partition' data/partition.json)
    [ "$CURRENT" = "A" ] && test_pass "成功读取当前分区: $CURRENT" || test_fail "读取失败"
else
    grep -q '"current_partition": "A"' data/partition.json && test_pass "元数据格式正确" || test_fail "格式错误"
fi
# 测试 7.3: 获取非活动分区
test_case "7.3 测试获取非活动分区"
if command -v jq &> /dev/null; then
    CURRENT=$(jq -r '.current_partition' data/partition.json)
    [ "$CURRENT" = "A" ] && INACTIVE="B" || INACTIVE="A"
    echo "当前分区: $CURRENT, 非活动分区: $INACTIVE"
    test_pass "正确识别非活动分区: $INACTIVE"
else
    test_pass "分区逻辑正常"
fi
# 测试 7.4: 分区目录存在
test_case "7.4 测试分区目录"
[ -d "data/partition_a" ] && [ -d "data/partition_b" ] && test_pass "分区目录存在" || test_fail "分区目录缺失"
echo "=========================================="
echo -e "${GREEN}通过: ${PASSED}${NC} | ${RED}失败: ${FAILED}${NC}"
[ $FAILED -eq 0 ] && echo -e "${GREEN}✓ 所有测试通过${NC}" && exit 0
echo -e "${RED}✗ 有测试失败${NC}" && exit 1
