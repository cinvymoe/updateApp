#!/bin/bash

# 创建产品版本脚本

if [ $# -lt 2 ]; then
    echo "用法: $0 <product_id> <version>"
    echo "示例: $0 product-a 1.0.0"
    exit 1
fi

PRODUCT_ID=$1
VERSION=$2
DATA_DIR="./data/products/$PRODUCT_ID/$VERSION"

echo "创建产品: $PRODUCT_ID 版本: $VERSION"

# 创建目录
mkdir -p "$DATA_DIR"

# 创建示例文件
echo "This is app.bin for $PRODUCT_ID version $VERSION" > "$DATA_DIR/app.bin"
echo "This is app.db for $PRODUCT_ID version $VERSION" > "$DATA_DIR/app.db"

# 创建示例配置
cat > "$DATA_DIR/app_config.toml" <<EOF
[app]
name = "$PRODUCT_ID"
version = "$VERSION"
debug = false
log_level = "info"
port = 8080

[database]
path = "./app.db"
max_connections = 10
timeout = 30

[features]
enable_api = true
enable_web = true
enable_mqtt = false
EOF

echo "产品创建成功: $DATA_DIR"
ls -lh "$DATA_DIR"
