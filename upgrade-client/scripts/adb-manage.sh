#!/bin/bash

# ARM32 设备管理脚本
# 用于管理通过 adb 部署的升级客户端

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
DEVICE_PATH="/data/local/tmp/upgrade-client"
BINARY_NAME="upgrade-client"

# 显示帮助
show_help() {
    echo -e "${GREEN}ARM32 设备管理脚本${NC}"
    echo ""
    echo "用法: $0 <命令>"
    echo ""
    echo "命令:"
    echo "  status    - 查看客户端状态"
    echo "  log       - 查看日志"
    echo "  tail      - 实时查看日志"
    echo "  stop      - 停止客户端"
    echo "  restart   - 重启客户端"
    echo "  clean     - 清理设备上的文件"
    echo "  shell     - 进入设备 shell"
    echo "  pull-log  - 拉取日志到本地"
    echo "  help      - 显示此帮助信息"
    echo ""
}

# 检查 adb
check_adb() {
    if ! command -v adb &> /dev/null; then
        echo -e "${RED}错误: 未找到 adb 命令${NC}"
        exit 1
    fi
    
    if ! adb devices | grep -q "device$"; then
        echo -e "${RED}错误: 未检测到连接的设备${NC}"
        exit 1
    fi
}

# 查看状态
status() {
    check_adb
    echo -e "${YELLOW}查看客户端状态...${NC}"
    
    # 使用 ps 命令检测进程（Buildroot 兼容）
    PROCESS_CHECK=$(adb shell "ps w | grep '${BINARY_NAME}' | grep -v grep" 2>/dev/null)
    
    if [ -n "$PROCESS_CHECK" ]; then
        echo -e "${GREEN}客户端正在运行${NC}"
        echo ""
        echo -e "${BLUE}进程信息:${NC}"
        echo "$PROCESS_CHECK"
        echo ""
        
        # 提取 PID（第一列）
        PID=$(echo "$PROCESS_CHECK" | awk '{print $1}' | head -1 | tr -d '\r\n')
        if [ -n "$PID" ]; then
            echo -e "PID: ${PID}"
        fi
    else
        echo -e "${RED}客户端未运行${NC}"
        echo ""
        echo -e "${YELLOW}提示: 如果客户端确实在运行，请手动检查:${NC}"
        echo "  adb shell \"ps w | grep upgrade\""
    fi
}

# 查看日志
view_log() {
    check_adb
    echo -e "${YELLOW}查看日志...${NC}"
    adb shell "cat ${DEVICE_PATH}/logs/client.log 2>/dev/null || echo '日志文件不存在'"
}

# 实时查看日志
tail_log() {
    check_adb
    echo -e "${YELLOW}实时查看日志 (Ctrl+C 退出)...${NC}"
    adb shell "tail -f ${DEVICE_PATH}/logs/client.log"
}

# 停止客户端
stop() {
    check_adb
    echo -e "${YELLOW}停止客户端...${NC}"
    
    # 使用 ps + kill 组合（Buildroot 兼容）
    adb shell "ps w | grep '${BINARY_NAME}' | grep -v grep | awk '{print \$1}' | xargs kill 2>/dev/null || true"
    sleep 1
    
    # 检查是否还在运行
    PROCESS_CHECK=$(adb shell "ps w | grep '${BINARY_NAME}' | grep -v grep" 2>/dev/null || echo "")
    
    if [ -n "$PROCESS_CHECK" ]; then
        echo -e "${RED}停止失败，尝试强制终止...${NC}"
        adb shell "ps w | grep '${BINARY_NAME}' | grep -v grep | awk '{print \$1}' | xargs kill -9 2>/dev/null || true"
        sleep 1
    fi
    
    # 再次检查
    PROCESS_CHECK=$(adb shell "ps w | grep '${BINARY_NAME}' | grep -v grep" 2>/dev/null || echo "")
    
    if [ -z "$PROCESS_CHECK" ]; then
        echo -e "${GREEN}客户端已停止${NC}"
    else
        echo -e "${RED}无法停止客户端${NC}"
        exit 1
    fi
}

# 重启客户端
restart() {
    check_adb
    echo -e "${YELLOW}重启客户端...${NC}"
    
    # 停止（使用 ps + kill）
    echo -e "${YELLOW}停止旧进程...${NC}"
    adb shell "ps w | grep '${BINARY_NAME}' | grep -v grep | awk '{print \$1}' | xargs kill 2>/dev/null || true"
    sleep 1
    
    # 启动（使用后台运行方式，避免阻塞）
    echo -e "${YELLOW}启动新进程...${NC}"
    adb shell "cd ${DEVICE_PATH} && ./${BINARY_NAME} -config client_config.toml > logs/client.log 2>&1 &" &
    sleep 2
    
    # 检查是否启动成功
    PROCESS_CHECK=$(adb shell "ps w | grep '${BINARY_NAME}' | grep -v grep" 2>/dev/null)
    
    if [ -n "$PROCESS_CHECK" ]; then
        echo -e "${GREEN}客户端重启成功!${NC}"
        echo ""
        echo -e "${BLUE}进程信息:${NC}"
        echo "$PROCESS_CHECK"
        echo ""
        
        # 尝试提取 PID
        PID=$(echo "$PROCESS_CHECK" | awk '{print $1}' | head -1 | tr -d '\r\n')
        if [ -n "$PID" ]; then
            echo -e "PID: ${PID}"
        fi
    else
        echo -e "${RED}客户端重启失败${NC}"
        echo ""
        echo -e "${YELLOW}查看日志:${NC}"
        adb shell "tail -20 ${DEVICE_PATH}/logs/client.log 2>/dev/null || echo '日志文件不存在'"
        exit 1
    fi
}

# 清理文件
clean() {
    check_adb
    echo -e "${YELLOW}清理设备文件...${NC}"
    
    # 停止客户端（使用 ps + kill）
    adb shell "ps w | grep '${BINARY_NAME}' | grep -v grep | awk '{print \$1}' | xargs kill 2>/dev/null || true"
    sleep 1
    
    # 删除文件
    adb shell "rm -rf ${DEVICE_PATH}"
    
    echo -e "${GREEN}清理完成${NC}"
}

# 进入 shell
enter_shell() {
    check_adb
    echo -e "${YELLOW}进入设备 shell (工作目录: ${DEVICE_PATH})...${NC}"
    adb shell "cd ${DEVICE_PATH} && /system/bin/sh"
}

# 拉取日志
pull_log() {
    check_adb
    LOCAL_LOG="./logs/arm32-client-$(date +%Y%m%d-%H%M%S).log"
    mkdir -p ./logs
    
    echo -e "${YELLOW}拉取日志到本地...${NC}"
    adb pull "${DEVICE_PATH}/logs/client.log" "$LOCAL_LOG" 2>/dev/null || {
        echo -e "${RED}拉取失败，日志文件可能不存在${NC}"
        exit 1
    }
    
    echo -e "${GREEN}日志已保存到: ${LOCAL_LOG}${NC}"
}

# 主逻辑
case "${1:-help}" in
    status)
        status
        ;;
    log)
        view_log
        ;;
    tail)
        tail_log
        ;;
    stop)
        stop
        ;;
    restart)
        restart
        ;;
    clean)
        clean
        ;;
    shell)
        enter_shell
        ;;
    pull-log)
        pull_log
        ;;
    help|*)
        show_help
        ;;
esac
