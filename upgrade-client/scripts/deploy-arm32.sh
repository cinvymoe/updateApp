#!/bin/bash

# ARM32 设备部署脚本
# 使用 adb 将客户端部署到 ARM32 设备并启动

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 配置
DEVICE_PATH="/data/local/tmp/upgrade-client"
CONFIG_FILE="client_config_arm32.toml"
BINARY_NAME="upgrade-client"

echo -e "${GREEN}=== ARM32 设备部署脚本 ===${NC}"

# 检查 adb 是否可用
if ! command -v adb &> /dev/null; then
    echo -e "${RED}错误: 未找到 adb 命令${NC}"
    echo "请安装 Android Debug Bridge (adb)"
    exit 1
fi

# 检查设备连接
echo -e "${YELLOW}检查设备连接...${NC}"
if ! adb devices | grep -q "device$"; then
    echo -e "${RED}错误: 未检测到连接的设备${NC}"
    echo "请确保设备已通过 USB 连接并启用了 USB 调试"
    exit 1
fi

DEVICE_INFO=$(adb shell getprop ro.product.model 2>/dev/null || echo "Unknown Device")
echo -e "${GREEN}已连接设备: ${DEVICE_INFO}${NC}"

# 编译 ARM32 版本
echo -e "${YELLOW}编译 ARM32 版本...${NC}"
cd "$(dirname "$0")/.."
make build-arm

if [ ! -f "$BINARY_NAME" ]; then
    echo -e "${RED}错误: 编译失败，未找到 ${BINARY_NAME}${NC}"
    exit 1
fi

echo -e "${GREEN}编译成功${NC}"

# 停止旧进程
echo -e "${YELLOW}停止设备上的旧进程...${NC}"
adb shell "ps w | grep '${BINARY_NAME}' | grep -v grep | awk '{print \$1}' | xargs kill 2>/dev/null || true"
sleep 1

# 创建目录结构
echo -e "${YELLOW}创建设备目录结构...${NC}"
adb shell "mkdir -p ${DEVICE_PATH}"
adb shell "mkdir -p ${DEVICE_PATH}/data"
adb shell "mkdir -p ${DEVICE_PATH}/logs"

# 推送文件
echo -e "${YELLOW}推送文件到设备...${NC}"
adb push "$BINARY_NAME" "${DEVICE_PATH}/"
adb push "$CONFIG_FILE" "${DEVICE_PATH}/client_config.toml"

# 设置执行权限
echo -e "${YELLOW}设置执行权限...${NC}"
adb shell "chmod +x ${DEVICE_PATH}/${BINARY_NAME}"

# 启动客户端
echo -e "${YELLOW}启动升级客户端...${NC}"
adb shell "cd ${DEVICE_PATH} && ./${BINARY_NAME} -config client_config.toml > logs/client.log 2>&1 &" &

sleep 2

# 检查进程
if adb shell "ps w | grep '${BINARY_NAME}' | grep -v grep" > /dev/null 2>&1; then
    PROCESS_INFO=$(adb shell "ps w | grep '${BINARY_NAME}' | grep -v grep")
    PID=$(echo "$PROCESS_INFO" | awk '{print $1}' | head -1)
    echo -e "${GREEN}客户端启动成功! PID: ${PID}${NC}"
    echo -e "${GREEN}日志位置: ${DEVICE_PATH}/logs/client.log${NC}"
    echo ""
    echo "查看日志: adb shell cat ${DEVICE_PATH}/logs/client.log"
    echo "查看实时日志: adb shell tail -f ${DEVICE_PATH}/logs/client.log"
    echo "停止客户端: ./adb-manage.sh stop"
else
    echo -e "${RED}警告: 未检测到客户端进程${NC}"
    echo "查看日志以获取详细信息:"
    adb shell "cat ${DEVICE_PATH}/logs/client.log"
    exit 1
fi

echo -e "${GREEN}=== 部署完成 ===${NC}"
