#!/bin/bash

# 设备升级管理系统 - 开发模式启动脚本
# 在前台同时运行前端和后端，方便查看日志

set -e

echo "=========================================="
echo "设备升级管理系统 - 开发模式"
echo "=========================================="
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 检查后端是否已编译
if [ ! -f "upgrade-server/bin/upgrade-server" ]; then
    echo -e "${YELLOW}后端未编译，正在编译...${NC}"
    cd upgrade-server
    make build
    cd ..
    echo -e "${GREEN}后端编译完成${NC}"
    echo ""
fi

# 检查前端依赖是否已安装
if [ ! -d "upgrade-web/node_modules" ]; then
    echo -e "${YELLOW}前端依赖未安装，正在安装...${NC}"
    cd upgrade-web
    npm install
    cd ..
    echo -e "${GREEN}前端依赖安装完成${NC}"
    echo ""
fi

echo "=========================================="
echo "启动服务（前台模式）..."
echo "=========================================="
echo ""
echo -e "${YELLOW}提示: 按 Ctrl+C 停止所有服务${NC}"
echo ""

# 清理函数
cleanup() {
    echo ""
    echo -e "${YELLOW}正在停止所有服务...${NC}"
    kill $SERVER_PID 2>/dev/null || true
    kill $WEB_PID 2>/dev/null || true
    pkill -P $WEB_PID 2>/dev/null || true
    echo -e "${GREEN}所有服务已停止${NC}"
    exit 0
}

# 捕获 Ctrl+C
trap cleanup INT TERM

# 启动后端服务器
echo -e "${BLUE}[后端] 启动中...${NC}"
cd upgrade-server
./bin/upgrade-server -config config.toml &
SERVER_PID=$!
cd ..

# 等待后端启动
sleep 2

# 启动前端开发服务器
echo -e "${BLUE}[前端] 启动中...${NC}"
cd upgrade-web
npm run dev &
WEB_PID=$!
cd ..

echo ""
echo "=========================================="
echo -e "${GREEN}服务已启动${NC}"
echo "=========================================="
echo ""
echo "访问地址:"
echo "  前端: http://localhost:5173"
echo "  后端: http://localhost:8080"
echo ""
echo -e "${YELLOW}按 Ctrl+C 停止所有服务${NC}"
echo ""

# 等待进程
wait
