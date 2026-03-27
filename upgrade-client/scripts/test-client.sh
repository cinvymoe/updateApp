#!/bin/bash

# 测试升级客户端脚本

set -e

echo "=== 升级客户端测试 ==="

# 1. 创建测试目录
echo "1. 创建测试目录..."
mkdir -p data/partition_a
mkdir -p data/partition_b
mkdir -p logs

# 2. 创建测试配置
echo "2. 创建测试配置..."
cat > test_config.toml <<EOF
[client]
server_url = "http://localhost:8080"
product_id = "product-a"
device_id = "test-device-001"
device_name = "测试设备"
check_interval = 60

[heartbeat]
enabled = true
interval = 30
timeout = 10
retry_count = 3
retry_interval = 5

[metrics]
collect_cpu = true
collect_memory = true
collect_disk = true

[storage]
data_dir = "./data"
max_rollback = 3
upgrade_history_limit = 10

[logging]
level = "info"
output = "stdout"
log_file = "./logs/client.log"
EOF

# 3. 检查可执行文件
if [ ! -f "./upgrade-client" ]; then
    echo "错误: 找不到 upgrade-client 可执行文件"
    echo "请先运行: make build"
    exit 1
fi

# 4. 显示配置
echo "3. 测试配置:"
cat test_config.toml

echo ""
echo "=== 准备就绪 ==="
echo "启动客户端: ./upgrade-client -config test_config.toml"
echo "确保服务器已在 http://localhost:8080 运行"
echo ""
echo "按 Ctrl+C 停止客户端"
echo ""

# 5. 启动客户端（可选）
read -p "是否立即启动客户端? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    ./upgrade-client -config test_config.toml
fi
