#!/bin/bash

# 测试辅助工具脚本
# 提供常用的测试辅助函数

# 颜色定义
export GREEN='\033[0;32m'
export RED='\033[0;31m'
export YELLOW='\033[1;33m'
export BLUE='\033[0;34m'
export NC='\033[0m'

# 检查服务器是否运行
check_server() {
    local url="${1:-http://localhost:8080}"
    curl -s "$url/api/version?product_id=product-a" > /dev/null 2>&1
    return $?
}

# 等待服务器启动
wait_for_server() {
    local url="${1:-http://localhost:8080}"
    local max_wait="${2:-30}"
    local count=0
    
    echo -n "等待服务器启动"
    while [ $count -lt $max_wait ]; do
        if check_server "$url"; then
            echo ""
            echo -e "${GREEN}✓ 服务器已启动${NC}"
            return 0
        fi
        echo -n "."
        sleep 1
        ((count++))
    done
    
    echo ""
    echo -e "${RED}✗ 服务器启动超时${NC}"
    return 1
}

# 检查客户端是否编译
check_client() {
    local client_path="${1:-../upgrade-client}"
    if [ -f "$client_path" ]; then
        return 0
    else
        return 1
    fi
}

# 创建测试配置文件
create_test_config() {
    local config_file="$1"
    local device_id="${2:-test-device-001}"
    local server_url="${3:-http://localhost:8080}"
    local product_id="${4:-product-a}"
    
    cat > "$config_file" <<EOF
[client]
server_url = "$server_url"
product_id = "$product_id"
device_id = "$device_id"
device_name = "测试设备"
check_interval = 300

[heartbeat]
enabled = true
interval = 60
timeout = 10
retry_count = 3

[storage]
data_dir = "./data"
max_rollback = 3

[logging]
level = "info"
output = "stdout"
EOF
}

# 清理测试数据
cleanup_test_data() {
    rm -rf ../data
    rm -f ../test_*.log
    rm -f ../test_*.toml
    rm -f ../*.bin ../*.db
    mkdir -p ../data/partition_a ../data/partition_b
}

# 运行客户端并捕获输出
run_client_with_timeout() {
    local config_file="$1"
    local timeout_sec="$2"
    local log_file="${3:-test_output.log}"
    
    timeout "$timeout_sec" ../upgrade-client -config "$config_file" > "$log_file" 2>&1 || true
}

# 检查日志中是否包含关键字
check_log_contains() {
    local log_file="$1"
    local keyword="$2"
    
    grep -i "$keyword" "$log_file" > /dev/null 2>&1
    return $?
}

# 统计日志中关键字出现次数
count_log_occurrences() {
    local log_file="$1"
    local keyword="$2"
    
    grep -c "$keyword" "$log_file" 2>/dev/null || echo "0"
}

# 查询设备信息
get_device_info() {
    local device_id="$1"
    local server_url="${2:-http://localhost:8080}"
    
    curl -s "$server_url/api/device/$device_id"
}

# 查询服务器版本
get_server_version() {
    local product_id="${1:-product-a}"
    local server_url="${2:-http://localhost:8080}"
    
    curl -s "$server_url/api/version?product_id=$product_id"
}

# 下载文件
download_file() {
    local url="$1"
    local output_file="$2"
    
    curl -f -o "$output_file" "$url" 2>/dev/null
    return $?
}

# 计算文件 SHA256
calculate_sha256() {
    local file="$1"
    
    if command -v sha256sum &> /dev/null; then
        sha256sum "$file" | awk '{print $1}'
    elif command -v shasum &> /dev/null; then
        shasum -a 256 "$file" | awk '{print $1}'
    else
        echo "error: sha256 tool not found"
        return 1
    fi
}

# 比较两个文件的 SHA256
compare_file_sha256() {
    local file1="$1"
    local file2="$2"
    
    local sum1=$(calculate_sha256 "$file1")
    local sum2=$(calculate_sha256 "$file2")
    
    [ "$sum1" = "$sum2" ]
    return $?
}

# 创建分区元数据
create_partition_metadata() {
    local data_dir="${1:-../data}"
    local current_partition="${2:-A}"
    local version="${3:-1.0.0}"
    
    mkdir -p "$data_dir"
    
    cat > "$data_dir/partition.json" <<EOF
{
  "current_partition": "$current_partition",
  "target_partition": "$current_partition",
  "partition_a": {
    "version": "$version",
    "status": "active",
    "last_update": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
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
}

# 读取分区元数据
read_partition_metadata() {
    local data_dir="${1:-../data}"
    local field="$2"
    
    if command -v jq &> /dev/null; then
        jq -r ".$field" "$data_dir/partition.json" 2>/dev/null
    else
        grep "\"$field\"" "$data_dir/partition.json" | head -1 | awk -F'"' '{print $4}'
    fi
}

# 发送心跳
send_heartbeat() {
    local device_id="$1"
    local product_id="${2:-product-a}"
    local version="${3:-1.0.0}"
    local server_url="${4:-http://localhost:8080}"
    
    curl -s -X POST "$server_url/api/heartbeat" \
        -H "Content-Type: application/json" \
        -d "{
            \"device_id\": \"$device_id\",
            \"product_id\": \"$product_id\",
            \"current_version\": \"$version\",
            \"current_partition\": \"A\",
            \"status\": \"running\",
            \"timestamp\": \"$(date -u +%Y-%m-%dT%H:%M:%SZ)\"
        }"
}

# 注册设备
register_device() {
    local device_id="$1"
    local product_id="${2:-product-a}"
    local version="${3:-1.0.0}"
    local server_url="${4:-http://localhost:8080}"
    
    curl -s -X POST "$server_url/api/device/register" \
        -H "Content-Type: application/json" \
        -d "{
            \"device_id\": \"$device_id\",
            \"product_id\": \"$product_id\",
            \"device_name\": \"测试设备\",
            \"current_version\": \"$version\",
            \"current_partition\": \"A\",
            \"boot_time\": \"$(date -u +%Y-%m-%dT%H:%M:%SZ)\",
            \"timestamp\": \"$(date -u +%Y-%m-%dT%H:%M:%SZ)\"
        }"
}

# 查询设备命令队列
get_device_commands() {
    local device_id="$1"
    local server_url="${2:-http://localhost:8080}"
    
    curl -s "$server_url/api/device/commands?device_id=$device_id"
}

# 确认命令执行
ack_command() {
    local device_id="$1"
    local command_id="$2"
    local status="${3:-success}"
    local message="${4:-命令执行成功}"
    local server_url="${5:-http://localhost:8080}"
    
    curl -s -X POST "$server_url/api/command/ack" \
        -H "Content-Type: application/json" \
        -d "{
            \"device_id\": \"$device_id\",
            \"command_id\": \"$command_id\",
            \"status\": \"$status\",
            \"message\": \"$message\",
            \"executed_at\": \"$(date -u +%Y-%m-%dT%H:%M:%SZ)\"
        }"
}

# 打印测试标题
print_test_header() {
    local title="$1"
    echo "=========================================="
    echo "$title"
    echo "=========================================="
    echo ""
}

# 打印测试用例
print_test_case() {
    local case_name="$1"
    echo -e "${YELLOW}[测试] $case_name${NC}"
}

# 打印测试通过
print_test_pass() {
    local message="$1"
    echo -e "${GREEN}[通过] $message${NC}"
    echo ""
}

# 打印测试失败
print_test_fail() {
    local message="$1"
    echo -e "${RED}[失败] $message${NC}"
    echo ""
}

# 打印测试结果统计
print_test_summary() {
    local passed="$1"
    local failed="$2"
    local total=$((passed + failed))
    
    echo "=========================================="
    echo "测试结果统计"
    echo "=========================================="
    echo -e "${GREEN}通过: ${passed}${NC}"
    echo -e "${RED}失败: ${failed}${NC}"
    echo "总计: $total"
    echo ""
    
    if [ $failed -eq 0 ]; then
        echo -e "${GREEN}✓ 所有测试通过${NC}"
        return 0
    else
        echo -e "${RED}✗ 有测试失败${NC}"
        return 1
    fi
}

# 显示帮助信息
show_helper_usage() {
    echo "测试辅助工具函数列表:"
    echo ""
    echo "环境检查:"
    echo "  check_server [url]                    - 检查服务器是否运行"
    echo "  wait_for_server [url] [max_wait]     - 等待服务器启动"
    echo "  check_client [path]                   - 检查客户端是否编译"
    echo ""
    echo "配置管理:"
    echo "  create_test_config file device_id url product_id"
    echo "  cleanup_test_data                     - 清理测试数据"
    echo ""
    echo "客户端操作:"
    echo "  run_client_with_timeout config timeout log"
    echo "  check_log_contains log keyword        - 检查日志关键字"
    echo "  count_log_occurrences log keyword     - 统计关键字次数"
    echo ""
    echo "服务器 API:"
    echo "  get_device_info device_id [url]       - 查询设备信息"
    echo "  get_server_version [product_id] [url] - 查询服务器版本"
    echo "  send_heartbeat device_id product_id version [url]"
    echo "  register_device device_id product_id version [url]"
    echo "  get_device_commands device_id [url]   - 查询命令队列"
    echo "  ack_command device_id cmd_id status msg [url]"
    echo ""
    echo "文件操作:"
    echo "  download_file url output              - 下载文件"
    echo "  calculate_sha256 file                 - 计算 SHA256"
    echo "  compare_file_sha256 file1 file2       - 比较文件"
    echo ""
    echo "分区管理:"
    echo "  create_partition_metadata [dir] [partition] [version]"
    echo "  read_partition_metadata [dir] field   - 读取元数据字段"
    echo ""
    echo "输出格式:"
    echo "  print_test_header title               - 打印测试标题"
    echo "  print_test_case name                  - 打印测试用例"
    echo "  print_test_pass message               - 打印通过信息"
    echo "  print_test_fail message               - 打印失败信息"
    echo "  print_test_summary passed failed      - 打印统计信息"
    echo ""
}

# 如果直接运行此脚本，显示帮助
if [ "${BASH_SOURCE[0]}" = "${0}" ]; then
    show_helper_usage
fi
