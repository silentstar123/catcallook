#!/bin/bash

# CatCal-Looking 分离式架构停止脚本
# 停止所有服务：API服务器、HLS服务器、WebSocket服务器

set -e

echo "🛑 停止 CatCal-Looking 分离式直播服务集群..."

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 停止服务函数
stop_service() {
    local service_name=$1
    local pid_file=$2
    local log_file=$3
    
    echo "🛑 停止 $service_name..."
    
    if [ -f "$pid_file" ]; then
        local pid=$(cat "$pid_file")
        if ps -p "$pid" > /dev/null 2>&1; then
            echo "  正在停止进程 $pid..."
            kill "$pid"
            
            # 等待进程结束
            local count=0
            while ps -p "$pid" > /dev/null 2>&1 && [ $count -lt 10 ]; do
                sleep 1
                ((count++))
            done
            
            # 如果进程还在运行，强制杀死
            if ps -p "$pid" > /dev/null 2>&1; then
                echo "  强制停止进程 $pid..."
                kill -9 "$pid"
            fi
            
            echo -e "${GREEN}✅ $service_name 已停止${NC}"
        else
            echo -e "${YELLOW}⚠️  $service_name 进程不存在${NC}"
        fi
        
        # 删除PID文件
        rm -f "$pid_file"
    else
        echo -e "${YELLOW}⚠️  $service_name PID文件不存在${NC}"
    fi
}

# 停止API服务器
stop_api_server() {
    stop_service "API服务器" "logs/api-server.pid" "logs/api-server.log"
}

# 停止HLS服务器
stop_hls_server() {
    stop_service "HLS服务器" "logs/hls-server.pid" "logs/hls-server.log"
}

# 停止WebSocket服务器
stop_websocket_server() {
    stop_service "WebSocket服务器" "logs/websocket-server.pid" "logs/websocket-server.log"
}

# 检查端口状态
check_ports() {
    echo "🔍 检查端口状态..."
    
    local ports=(8087 8080 8088 1935)
    local running=0
    
    for port in "${ports[@]}"; do
        if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null 2>&1; then
            echo -e "${YELLOW}⚠️  端口 $port 仍在运行${NC}"
            ((running++))
        else
            echo -e "${GREEN}✅ 端口 $port 已停止${NC}"
        fi
    done
    
    if [ $running -eq 0 ]; then
        echo -e "${GREEN}✅ 所有端口已停止${NC}"
    else
        echo -e "${YELLOW}⚠️  仍有 $running 个端口在运行${NC}"
    fi
}

# 清理临时文件
cleanup() {
    echo "🧹 清理临时文件..."
    
    # 清理PID文件
    rm -f logs/*.pid
    
    # 清理临时文件
    rm -rf hls-server/storage/temp/*
    
    echo -e "${GREEN}✅ 清理完成${NC}"
}

# 显示状态
show_status() {
    echo ""
    echo "📋 服务状态:"
    echo "  - API服务器: ❌ 已停止"
    echo "  - HLS服务器: ❌ 已停止"
    echo "  - WebSocket服务器: ❌ 已停止"
    echo ""
    echo "🚀 重新启动: ./start_all.sh"
    echo ""
}

# 主函数
main() {
    echo "🛑 CatCal-Looking 分离式架构停止脚本"
    echo "===================================="
    
    # 停止服务
    stop_api_server
    stop_hls_server
    stop_websocket_server
    
    # 检查端口状态
    check_ports
    
    # 清理临时文件
    cleanup
    
    # 显示状态
    show_status
    
    echo "🎉 所有服务已停止！"
}

# 运行主函数
main
