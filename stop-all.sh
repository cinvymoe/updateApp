#!/bin/bash

# 设备升级管理系统 - 停止脚本
# 停止后端服务器和前端开发服务器

echo "=========================================="
echo "设备升级管理系统 - 停止脚本"
echo "=========================================="
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

STOPPED_COUNT=0

# 停止后端服务器
echo "检查后端服务器..."
if [ -f "logs/server.pid" ]; then
    SERVER_PID=$(cat logs/server.pid)
    if kill -0 $SERVER_PID 2>/dev/null; then
        echo -e "${YELLOW}停止后端服务器 (PID: $SERVER_PID)...${NC}"
        kill $SERVER_PID 2>/dev/null || true
        sleep 1
        # 如果进程还在运行，强制杀死
        if kill -0 $SERVER_PID 2>/dev/null; then
            echo -e "${YELLOW}强制停止后端服务器...${NC}"
            kill -9 $SERVER_PID 2>/dev/null || true
        fi
        echo -e "${GREEN}后端服务器已停止${NC}"
        STOPPED_COUNT=$((STOPPED_COUNT + 1))
    else
        echo -e "${YELLOW}后端服务器进程不存在 (PID: $SERVER_PID)${NC}"
    fi
    rm -f logs/server.pid
else
    echo -e "${YELLOW}未找到后端服务器 PID 文件 (logs/server.pid)${NC}"
    # 尝试通过进程名查找并停止
    SERVER_PIDS=$(pgrep -x "upgrade-server" || pgrep -f "bin/upgrade-server" || true)
    if [ -n "$SERVER_PIDS" ]; then
        echo -e "${YELLOW}发现运行中的后端服务器进程: $SERVER_PIDS${NC}"
        for pid in $SERVER_PIDS; do
            echo -e "${YELLOW}停止进程 $pid...${NC}"
            kill $pid 2>/dev/null || true
        done
        sleep 1
        # 检查是否还有残留进程，强制杀死
        SERVER_PIDS=$(pgrep -x "upgrade-server" || pgrep -f "bin/upgrade-server" || true)
        if [ -n "$SERVER_PIDS" ]; then
            echo -e "${YELLOW}强制停止残留进程...${NC}"
            for pid in $SERVER_PIDS; do
                kill -9 $pid 2>/dev/null || true
            done
        fi
        echo -e "${GREEN}后端服务器已停止${NC}"
        STOPPED_COUNT=$((STOPPED_COUNT + 1))
    fi
fi

echo ""

# 停止前端开发服务器
echo "检查前端开发服务器..."
if [ -f "logs/web.pid" ]; then
    WEB_PID=$(cat logs/web.pid)
    if kill -0 $WEB_PID 2>/dev/null; then
        echo -e "${YELLOW}停止前端开发服务器 (PID: $WEB_PID)...${NC}"
        kill $WEB_PID 2>/dev/null || true
        # 同时杀死 Vite 子进程
        pkill -P $WEB_PID 2>/dev/null || true
        sleep 1
        # 如果进程还在运行，强制杀死
        if kill -0 $WEB_PID 2>/dev/null; then
            echo -e "${YELLOW}强制停止前端开发服务器...${NC}"
            kill -9 $WEB_PID 2>/dev/null || true
            pkill -9 -P $WEB_PID 2>/dev/null || true
        fi
        echo -e "${GREEN}前端开发服务器已停止${NC}"
        STOPPED_COUNT=$((STOPPED_COUNT + 1))
    else
        echo -e "${YELLOW}前端开发服务器进程不存在 (PID: $WEB_PID)${NC}"
    fi
    rm -f logs/web.pid
else
    echo -e "${YELLOW}未找到前端开发服务器 PID 文件 (logs/web.pid)${NC}"
    # 尝试通过进程名查找并停止
    WEB_PIDS=$(pgrep -f "vite|npm run dev" || true)
    if [ -n "$WEB_PIDS" ]; then
        echo -e "${YELLOW}发现运行中的前端开发服务器进程，正在停止...${NC}"
        echo "$WEB_PIDS" | xargs kill 2>/dev/null || true
        sleep 1
        echo "$WEB_PIDS" | xargs kill -9 2>/dev/null || true
        echo -e "${GREEN}前端开发服务器已停止${NC}"
        STOPPED_COUNT=$((STOPPED_COUNT + 1))
    fi
fi

echo ""
echo "=========================================="
if [ $STOPPED_COUNT -gt 0 ]; then
    echo -e "${GREEN}已停止 $STOPPED_COUNT 个服务${NC}"
else
    echo -e "${YELLOW}没有发现运行中的服务${NC}"
fi
echo "=========================================="
echo ""
