#!/bin/bash

# CatCal-Looking 分离式架构启动脚本
# 启动所有服务：API服务器、HLS服务器、WebSocket服务器

set -e

echo "🚀 启动 CatCal-Looking 分离式直播服务集群..."

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 检查必要的目录和文件
check_prerequisites() {
    echo "🔍 检查前置条件..."
    
    # 检查目录结构
    if [ ! -d "api-server" ]; then
        echo -e "${RED}❌ api-server 目录不存在${NC}"
        exit 1
    fi
    
    if [ ! -d "hls-server" ]; then
        echo -e "${RED}❌ hls-server 目录不存在${NC}"
        exit 1
    fi
    
    if [ ! -d "websocket-server" ]; then
        echo -e "${RED}❌ websocket-server 目录不存在${NC}"
        exit 1
    fi
    
    # 检查配置文件
    if [ ! -f "api-server/config.yaml" ]; then
        echo -e "${RED}❌ api-server/config.yaml 不存在${NC}"
        exit 1
    fi
    
    if [ ! -f "hls-server/config.yaml" ]; then
        echo -e "${RED}❌ hls-server/config.yaml 不存在${NC}"
        exit 1
    fi
    
    echo -e "${GREEN}✅ 前置条件检查通过${NC}"
}

# 创建必要的目录
create_directories() {
    echo "📁 创建必要的目录..."
    
    # 创建存储目录
    mkdir -p hls-server/storage/live
    mkdir -p hls-server/storage/temp
    mkdir -p hls-server/storage/thumbnails
    
    # 创建静态文件目录
    mkdir -p api-server/static
    
    echo -e "${GREEN}✅ 目录创建完成${NC}"
}

# 检查端口占用
check_ports() {
    echo "🔍 检查端口占用..."
    
    local ports=(8087 8080 8088 1935)
    local failed=0
    
    for port in "${ports[@]}"; do
        if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null 2>&1; then
            echo -e "${YELLOW}⚠️  端口 $port 已被占用${NC}"
            ((failed++))
        else
            echo -e "${GREEN}✅ 端口 $port 可用${NC}"
        fi
    done
    
    if [ $failed -gt 0 ]; then
        echo -e "${RED}❌ 有端口被占用，请先停止相关服务${NC}"
        exit 1
    fi
}

# 启动API服务器
start_api_server() {
    echo "🚀 启动 API服务器 (端口: 8087)..."
    
    cd api-server
    
    # 检查Go环境
    if ! command -v go &> /dev/null; then
        echo -e "${RED}❌ Go 未安装${NC}"
        exit 1
    fi
    
    # 检查依赖
    if [ -f "go.mod" ]; then
        go mod tidy
    fi
    
    # 启动服务器
    nohup go run main.go > ../logs/api-server.log 2>&1 &
    echo $! > ../logs/api-server.pid
    
    cd ..
    
    # 等待服务器启动
    sleep 3
    
    # 检查服务器状态
    if curl -s http://localhost:8087/health > /dev/null; then
        echo -e "${GREEN}✅ API服务器启动成功${NC}"
    else
        echo -e "${RED}❌ API服务器启动失败${NC}"
        exit 1
    fi
}

# 启动HLS服务器
start_hls_server() {
    echo "📺 启动 HLS服务器 (端口: 8080)..."
    
    cd hls-server
    
    # 检查Go环境
    if ! command -v go &> /dev/null; then
        echo -e "${RED}❌ Go 未安装${NC}"
        exit 1
    fi
    
    # 检查FFmpeg
    if ! command -v ffmpeg &> /dev/null; then
        echo -e "${YELLOW}⚠️  FFmpeg 未安装，某些功能可能不可用${NC}"
    else
        echo -e "${GREEN}✅ FFmpeg 已安装${NC}"
    fi
    
    # 检查依赖
    if [ -f "go.mod" ]; then
        go mod tidy
    fi
    
    # 启动服务器
    nohup go run main.go > ../logs/hls-server.log 2>&1 &
    echo $! > ../logs/hls-server.pid
    
    cd ..
    
    # 等待服务器启动
    sleep 3
    
    # 检查服务器状态
    if curl -s http://localhost:8080/health > /dev/null; then
        echo -e "${GREEN}✅ HLS服务器启动成功${NC}"
    else
        echo -e "${RED}❌ HLS服务器启动失败${NC}"
        exit 1
    fi
}

# 启动WebSocket服务器
start_websocket_server() {
    echo "🔌 启动 WebSocket服务器 (端口: 8088)..."
    
    cd websocket-server
    
    # 检查Go环境
    if ! command -v go &> /dev/null; then
        echo -e "${RED}❌ Go 未安装${NC}"
        exit 1
    fi
    
    # 检查依赖
    if [ -f "go.mod" ]; then
        go mod tidy
    fi
    
    # 启动服务器
    nohup go run main.go > ../logs/websocket-server.log 2>&1 &
    echo $! > ../logs/websocket-server.pid
    
    cd ..
    
    # 等待服务器启动
    sleep 3
    
    # 检查服务器状态
    if curl -s http://localhost:8088/health > /dev/null; then
        echo -e "${GREEN}✅ WebSocket服务器启动成功${NC}"
    else
        echo -e "${RED}❌ WebSocket服务器启动失败${NC}"
        exit 1
    fi
}

# 显示服务状态
show_status() {
    echo ""
    echo "🎉 所有服务启动完成！"
    echo ""
    echo "📋 服务状态:"
    echo "  - API服务器: http://localhost:8087 ✅"
    echo "  - HLS服务器: http://localhost:8080 ✅"
    echo "  - WebSocket服务器: http://localhost:8088 ✅"
    echo ""
    echo "🔗 访问地址:"
    echo "  - 主页: http://localhost:8087"
    echo "  - 管理界面: http://localhost:8087/admin"
    echo "  - API文档: http://localhost:8087/docs"
    echo "  - 健康检查: http://localhost:8087/health"
    echo ""
    echo "📺 直播相关:"
    echo "  - RTMP推流: rtmp://localhost:1935"
    echo "  - HLS播放: http://localhost:8080/live"
    echo ""
    echo "📊 日志文件:"
    echo "  - API服务器: logs/api-server.log"
    echo "  - HLS服务器: logs/hls-server.log"
    echo "  - WebSocket服务器: logs/websocket-server.log"
    echo ""
    echo "🛑 停止服务: ./stop_all.sh"
    echo ""
}

# 主函数
main() {
    echo "🚀 CatCal-Looking 分离式架构启动脚本"
    echo "====================================="
    
    # 创建日志目录
    mkdir -p logs
    
    # 检查前置条件
    check_prerequisites
    
    # 创建目录
    create_directories
    
    # 检查端口
    check_ports
    
    # 启动服务
    start_api_server
    start_hls_server
    start_websocket_server
    
    # 显示状态
    show_status
}

# 运行主函数
main
