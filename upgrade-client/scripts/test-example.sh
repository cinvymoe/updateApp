#!/bin/bash

# 测试示例脚本
# 展示如何使用 test-helper.sh 中的辅助函数

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR/.."

# 加载辅助函数
source scripts/test-helper.sh

# 打印测试标题
print_test_header "测试示例 - 使用辅助函数"

PASSED=0
FAILED=0

# 示例 1: 检查服务器
print_test_case "示例 1: 检查服务器状态"
if check_server; then
    print_test_pass "服务器运行正常"
    ((PASSED++))
else
    print_test_fail "服务器未运行"
    ((FAILED++))
fi

# 示例 2: 查询服务器版本
print_test_case "示例 2: 查询服务器版本"
VERSION_INFO=$(get_server_version "product-a")
if echo "$VERSION_INFO" | grep -q "version"; then
    echo "版本信息: $VERSION_INFO"
    print_test_pass "成功查询服务器版本"
    ((PASSED++))
else
    print_test_fail "查询版本失败"
    ((FAILED++))
fi

# 示例 3: 创建测试配置
print_test_case "示例 3: 创建测试配置文件"
create_test_config "test_example_config.toml" "example-device-001"
if [ -f "test_example_config.toml" ]; then
    echo "配置文件内容:"
    head -5 test_example_config.toml
    print_test_pass "配置文件创建成功"
    ((PASSED++))
    rm -f test_example_config.toml
else
    print_test_fail "配置文件创建失败"
    ((FAILED++))
fi

# 示例 4: 注册设备
print_test_case "示例 4: 注册测试设备"
REGISTER_RESULT=$(register_device "example-device-001" "product-a" "1.0.0")
if echo "$REGISTER_RESULT" | grep -q "success\|device_id"; then
    echo "注册结果: $REGISTER_RESULT"
    print_test_pass "设备注册成功"
    ((PASSED++))
else
    print_test_fail "设备注册失败"
    ((FAILED++))
fi

# 示例 5: 发送心跳
print_test_case "示例 5: 发送设备心跳"
HEARTBEAT_RESULT=$(send_heartbeat "example-device-001" "product-a" "1.0.0")
if echo "$HEARTBEAT_RESULT" | grep -q "success"; then
    echo "心跳结果: $HEARTBEAT_RESULT"
    print_test_pass "心跳发送成功"
    ((PASSED++))
else
    print_test_fail "心跳发送失败"
    ((FAILED++))
fi

# 示例 6: 查询设备信息
print_test_case "示例 6: 查询设备信息"
DEVICE_INFO=$(get_device_info "example-device-001")
if echo "$DEVICE_INFO" | grep -q "device_id"; then
    echo "设备信息: $DEVICE_INFO"
    print_test_pass "查询设备信息成功"
    ((PASSED++))
else
    print_test_fail "查询设备信息失败"
    ((FAILED++))
fi

# 示例 7: 创建分区元数据
print_test_case "示例 7: 创建分区元数据"
create_partition_metadata "./data" "A" "1.0.0"
if [ -f "./data/partition.json" ]; then
    echo "元数据内容:"
    cat ./data/partition.json | head -10
    print_test_pass "分区元数据创建成功"
    ((PASSED++))
else
    print_test_fail "分区元数据创建失败"
    ((FAILED++))
fi

# 示例 8: 读取分区元数据
print_test_case "示例 8: 读取分区元数据"
CURRENT_PARTITION=$(read_partition_metadata "./data" "current_partition")
if [ -n "$CURRENT_PARTITION" ]; then
    echo "当前分区: $CURRENT_PARTITION"
    print_test_pass "读取元数据成功"
    ((PASSED++))
else
    print_test_fail "读取元数据失败"
    ((FAILED++))
fi

# 示例 9: 文件 SHA256 计算
print_test_case "示例 9: 计算文件 SHA256"
echo "test content" > test_file.txt
CHECKSUM=$(calculate_sha256 "test_file.txt")
if [ -n "$CHECKSUM" ]; then
    echo "SHA256: $CHECKSUM"
    print_test_pass "SHA256 计算成功"
    ((PASSED++))
    rm -f test_file.txt
else
    print_test_fail "SHA256 计算失败"
    ((FAILED++))
fi

# 示例 10: 下载文件
print_test_case "示例 10: 下载文件"
if download_file "http://localhost:8080/api/version?product_id=product-a" "test_download.json"; then
    echo "下载的文件大小: $(wc -c < test_download.json) 字节"
    print_test_pass "文件下载成功"
    ((PASSED++))
    rm -f test_download.json
else
    print_test_fail "文件下载失败"
    ((FAILED++))
fi

# 清理测试数据
cleanup_test_data

# 打印测试结果
print_test_summary $PASSED $FAILED
