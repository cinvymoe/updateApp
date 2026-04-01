#!/bin/bash

# 升级客户端初始化脚本
# 用于生成默认配置文件和创建必要的目录

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}=== 升级客户端初始化 ===${NC}"
echo ""

# 1. 创建必要的目录
echo -e "${YELLOW}1. 创建目录结构...${NC}"
mkdir -p data/partition_a
mkdir -p data/partition_b
mkdir -p logs
mkdir -p db
echo -e "${GREEN}✓ 目录创建完成${NC}"
echo ""

# 2. 生成默认配置文件（如果不存在）
if [ -f "client_config.toml" ]; then
    echo -e "${YELLOW}2. 配置文件已存在，跳过生成${NC}"
    read -p "是否覆盖现有配置? (y/n) " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo -e "${GREEN}保留现有配置${NC}"
        echo ""
        echo -e "${GREEN}=== 初始化完成 ===${NC}"
        exit 0
    fi
fi

echo -e "${YELLOW}2. 生成默认配置文件...${NC}"

# 生成随机设备 ID
DEVICE_ID=$(cat /dev/urandom | tr -dc 'a-f0-9' | fold -w 16 | head -n 1)

cat > client_config.toml <<'EOF'
[client]
server_url = "http://localhost:8080"
product_id = "test"
device_id = "DEVICE_ID_PLACEHOLDER"
device_name = "测试设备"

[heartbeat]
enabled = true
interval = 60
timeout = 10
retry_count = 3
retry_interval = 5

[metrics]
collect_cpu = true
collect_memory = true
collect_disk = true

[storage]
data_dir = "./data"
db_dir = "./db"
max_rollback = 3
upgrade_history_limit = 10

[logging]
level = "info"
output = "stdout"
log_file = "./logs/client.log"
log_dir = "./logs"
EOF

# 替换设备 ID
sed -i "s/DEVICE_ID_PLACEHOLDER/${DEVICE_ID}/g" client_config.toml

echo -e "${GREEN}✓ 配置文件生成完成: client_config.toml${NC}"
echo -e "  设备 ID: ${DEVICE_ID}"
echo ""

# 3. 创建空日志文件
echo -e "${YELLOW}3. 创建日志文件...${NC}"
touch logs/client.log
echo -e "${GREEN}✓ 日志文件创建完成: logs/client.log${NC}"
echo ""

# 4. 创建示例数据库文件
echo -e "${YELLOW}4. 创建示例数据库文件...${NC}"
echo "# 示例数据库文件" > db/example.db
echo -e "${GREEN}✓ 示例数据库文件创建完成: db/example.db${NC}"
echo ""

# 5. 显示配置内容
echo -e "${YELLOW}5. 当前配置:${NC}"
cat client_config.toml
echo ""

echo -e "${GREEN}=== 初始化完成 ===${NC}"
echo ""
echo -e "下一步:"
echo -e "  1. 根据需要修改 client_config.toml"
echo -e "  2. 运行 ${YELLOW}make build${NC} 编译客户端"
echo -e "  3. 运行 ${YELLOW}./upgrade-client -config client_config.toml${NC} 启动客户端"
echo ""
