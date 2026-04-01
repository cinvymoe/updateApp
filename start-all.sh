#!/bin/bash

# 设备升级管理系统 - 启动脚本
# 同时启动后端服务器和前端开发服务器

set -e

echo "=========================================="
echo "设备升级管理系统 - 启动脚本"
echo "=========================================="
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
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

# 创建日志目录
mkdir -p logs

echo "=========================================="
echo "启动服务..."
echo "=========================================="
echo ""

# 启动后端服务器
echo -e "${GREEN}[1/2] 启动后端服务器...${NC}"
cd upgrade-server
./bin/upgrade-server -config config.toml > ../logs/server.log 2>&1 &
SERVER_PID=$!
cd ..
echo -e "${GREEN}后端服务器已启动 (PID: $SERVER_PID)${NC}"
echo "后端地址: http://localhost:8080"
echo "日志文件: logs/server.log"
echo ""

# 等待后端启动并检查健康状态
echo "等待后端服务器启动..."
for i in {1..10}; do
    sleep 1
    if ! kill -0 $SERVER_PID 2>/dev/null; then
        echo -e "${RED}后端服务器启动失败！${NC}"
        echo "请查看日志: logs/server.log"
        exit 1
    fi
    # 尝试访问后端健康检查接口
    if curl -s http://localhost:8080 > /dev/null 2>&1; then
        echo -e "${GREEN}后端服务器启动成功！${NC}"
        break
    fi
    if [ $i -eq 10 ]; then
        echo -e "${YELLOW}后端服务器可能还在启动中，继续启动前端...${NC}"
    fi
done
echo ""

# 启动前端开发服务器
echo -e "${GREEN}[2/2] 启动前端开发服务器...${NC}"
cd upgrade-web
npm run dev > ../logs/web.log 2>&1 &
WEB_PID=$!
cd ..
echo -e "${GREEN}前端开发服务器已启动 (PID: $WEB_PID)${NC}"
echo "前端地址: http://localhost:5173"
echo "日志文件: logs/web.log"
echo ""

# 保存 PID 到文件
echo $SERVER_PID > logs/server.pid
echo $WEB_PID > logs/web.pid

echo "=========================================="
echo -e "${GREEN}所有服务已启动！${NC}"
echo "=========================================="
echo ""
echo "访问地址:"
echo "  前端: http://localhost:5173"
echo "  后端: http://localhost:8080"
echo ""
echo "查看日志:"
echo "  后端: tail -f logs/server.log"
echo "  前端: tail -f logs/web.log"
echo ""
echo "停止服务:"
echo "  ./stop-all.sh"
echo ""
echo -e "${YELLOW}提示: 按 Ctrl+C 不会停止后台服务，请使用 ./stop-all.sh 停止${NC}"
echo ""
