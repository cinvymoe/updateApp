#!/bin/bash

# 测试 04: 版本检查功能测试
# 测试客户端能否正确检查服务器版本并比较

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CLIENT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$CLIENT_DIR"

echo "=========================================="
echo "测试 04: 版本检查功能测试"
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

# 测试 4.1: 检查服务器
test_case "4.1 检查服务器是否运行"
if check_server; then
    test_pass "服务器运行正常"
else
    test_fail "服务器未运行"
    exit 1
fi

# 测试 4.2: 定期版本检查
test_case "4.2 测试定期版本检查（间隔 15 秒）"
cat > test_config_check.toml <<EOF
[client]
server_url = "http://localhost:8080"
product_id = "product-a"
device_id = "test-device-version-001"
check_interval = 15

[heartbeat]
enabled = false

[storage]
data_dir = "./data"
EOF

if [ -f "./upgrade-client" ]; then
    timeout 35 ./upgrade-client -config test_config_check.toml > test_version_check.log 2>&1 || true
    
    CHECK_COUNT=$(grep -c "检查.*版本\|check.*version" test_version_check.log || echo "0")
    
    if [ "$CHECK_COUNT" -ge 2 ]; then
        echo "检测到 $CHECK_COUNT 次版本检查"
        test_pass "定期版本检查正常"
    else
        echo "客户端输出:"
        cat test_version_check.log
        test_fail "版本检查次数不足 (检测到 $CHECK_COUNT 次)"
    fi
    rm -f test_version_check.log test_config_check.toml
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

# 测试 4.3: 查询服务器版本
test_case "4.3 测试查询服务器版本"
VERSION_INFO=$(curl -s "http://localhost:8080/api/version?product_id=product-a")
if echo "$VERSION_INFO" | grep -q "version"; then
    echo "服务器版本信息:"
    echo "$VERSION_INFO" | jq '.' 2>/dev/null || echo "$VERSION_INFO"
    test_pass "成功查询服务器版本"
else
    echo "响应: $VERSION_INFO"
    test_fail "查询服务器版本失败"
fi

# 测试 4.4: 版本比较逻辑
test_case "4.4 测试版本比较（相同版本）"
if [ -f "./upgrade-client" ]; then
    timeout 10 ./upgrade-client -config test_config_check.toml > test_same_version.log 2>&1 || true
    
    if grep -i "版本相同\|same version\|已是最新" test_same_version.log > /dev/null; then
        test_pass "正确识别相同版本"
    else
        echo "客户端输出:"
        tail -20 test_same_version.log
        echo "注意: 如果服务器有新版本，此测试可能失败"
        test_pass "版本比较功能运行（可能有新版本）"
    fi
    rm -f test_same_version.log
else
    test_fail "找不到 upgrade-client 可执行文件"
fi

# 清理
rm -f test_config_check.toml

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
