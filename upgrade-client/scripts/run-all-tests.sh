#!/bin/bash
# 运行所有客户端测试
set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"
echo "=========================================="
echo "运行所有客户端测试"
echo "=========================================="
echo ""
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m'
TOTAL_PASSED=0
TOTAL_FAILED=0
TESTS=(
    "test-01-config-load.sh"
    "test-02-device-register.sh"
    "test-03-heartbeat.sh"
    "test-04-version-check.sh"
    "test-05-file-download.sh"
    "test-06-file-checksum.sh"
    "test-07-partition-management.sh"
    "test-08-command-execution.sh"
    "test-09-config-management.sh"
    "test-10-network-error.sh"
    "test-11-upgrade-flow.sh"
)
# 检查服务器
echo -e "${BLUE}检查服务器状态...${NC}"
if curl -s http://localhost:8080/api/version?product_id=product-a > /dev/null 2>&1; then
    echo -e "${GREEN}✓ 服务器运行正常${NC}"
else
    echo -e "${RED}✗ 服务器未运行${NC}"
    echo "请先启动服务器: cd ../upgrade-server && make run"
    exit 1
fi
echo ""
# 运行每个测试
for test in "${TESTS[@]}"; do
    if [ -f "$test" ]; then
        echo -e "${BLUE}运行: $test${NC}"
        chmod +x "$test"
        if ./"$test"; then
            echo -e "${GREEN}✓ $test 通过${NC}"
            ((TOTAL_PASSED++))
        else
            echo -e "${RED}✗ $test 失败${NC}"
            ((TOTAL_FAILED++))
        fi
        echo ""
        sleep 2
    else
        echo -e "${RED}✗ 测试文件不存在: $test${NC}"
        ((TOTAL_FAILED++))
    fi
done
# 输出总结
echo "=========================================="
echo "测试总结"
echo "=========================================="
echo -e "${GREEN}通过: ${TOTAL_PASSED}${NC}"
echo -e "${RED}失败: ${TOTAL_FAILED}${NC}"
echo "总计: $((TOTAL_PASSED + TOTAL_FAILED))"
echo ""
if [ $TOTAL_FAILED -eq 0 ]; then
    echo -e "${GREEN}✓ 所有测试通过！${NC}"
    exit 0
else
    echo -e "${RED}✗ 有测试失败${NC}"
    exit 1
fi
