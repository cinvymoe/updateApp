#!/bin/bash

# 设备升级管理系统 - 停止脚本
# 停止后端服务器和前端开发服务器

set -e

echo "=========================================="
echo "设备升级管理系统 - 停止脚本"
echo "=========================================="
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 停止后端服务器
if [ -f "logs/server.pid" ]; then
    SERVER_PID=$(cat logs/server.pid)
    if kill -0 $SERVER_PID 2>/dev/null; then
        echo -e "${YELLOW}停止后端服务器 (PID: $SERVER_PID)...${NC}"
        kill $SERVER_PID
        echo -e "${GREEN}后端服务器已停止${NC}"
    else
        echo -e "${YELLOW}后端服务器未运行${NC}"
    fi
    rm -f logs/server.pid
else
    echo -e "${YELLOW}未找到后端服务器 PID 文件${NC}"
fi

echo ""

# 停止前端开发服务器
if [ -f "logs/web.pid" ]; then
    WEB_PID=$(cat logs/web.pid)
    if kill -0 $WEB_PID 2>/dev/null; then
        echo -e "${YELLOW}停止前端开发服务器 (PID: $WEB_PID)...${NC}"
        kill $WEB_PID
        # 同时杀死 Vite 子进程
        pkill -P $WEB_PID 2>/dev/null || true
        echo -e "${GREEN}前端开发服务器已停止${NC}"
    else
        echo -e "${YELLOW}前端开发服务器未运行${NC}"
    fi
    rm -f logs/web.pid
else
    echo -e "${YELLOW}未找到前端开发服务器 PID 文件${NC}"
fi

echo ""
echo "=========================================="
echo -e "${GREEN}所有服务已停止${NC}"
echo "=========================================="
echo ""
