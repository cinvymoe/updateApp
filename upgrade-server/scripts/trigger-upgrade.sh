#!/bin/bash
# 触发设备升级

if [ $# -lt 2 ]; then
    echo "用法: $0 <device_id> <target_version>"
    echo "示例: $0 device-001 1.0.1"
    exit 1
fi

DEVICE_ID=$1
TARGET_VERSION=$2
SERVER_URL=${3:-http://localhost:8080}

echo "触发设备升级:"
echo "  设备 ID: $DEVICE_ID"
echo "  目标版本: $TARGET_VERSION"
echo "  服务器: $SERVER_URL"
echo ""

# 注意：当前服务器没有直接的升级命令 API
# 需要通过内部命令队列添加
# 这里我们先检查设备是否在线

echo "检查设备状态..."
curl -s "$SERVER_URL/api/device/$DEVICE_ID" | jq .

echo ""
echo "提示: 当前需要在服务器端代码中添加升级命令 API"
echo "或者直接修改服务器代码来添加升级命令到队列"
