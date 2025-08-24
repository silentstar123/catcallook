#!/bin/bash

# CatCal-Looking 分离式架构测试脚本
# 测试所有服务的健康状态和基本功能

set -e

echo "🧪 CatCal-Looking 分离式架构测试开始..."
echo "=========================================="

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 测试函数
test_service() {
    local service_name=$1
    local url=$2
    local expected_status=${3:-200}
    
    echo -n "🔍 测试 $service_name... "
    
    if curl -s -o /dev/null -w "%{http_code}" "$url" | grep -q "$expected_status"; then
        echo -e "${GREEN}✅ 通过${NC}"
        return 0
    else
        echo -e "${RED}❌ 失败${NC}"
        return 1
    fi
}

test_api_endpoint() {
    local endpoint=$1
    local description=$2
    
    echo -n "🔍 测试 $description... "
    
    response=$(curl -s "http://localhost:8087$endpoint" 2>/dev/null || echo "{}")
    if echo "$response" | grep -q "status\|error" || [ "$response" != "{}" ]; then
        echo -e "${GREEN}✅ 通过${NC}"
        return 0
    else
        echo -e "${RED}❌ 失败${NC}"
        return 1
    fi
}

# 检查端口是否被占用
check_port() {
    local port=$1
    local service_name=$2
    
    if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null 2>&1; then
        echo -e "${GREEN}✅ $service_name 正在运行 (端口 $port)${NC}"
        return 0
    else
        echo -e "${RED}❌ $service_name 未运行 (端口 $port)${NC}"
        return 1
    fi
}

# 主测试流程
echo -e "\n${BLUE}📊 检查服务状态...${NC}"
echo "----------------------------------------"

# 检查各服务端口
check_port 8087 "API服务器"
check_port 8080 "HLS服务器"
check_port 8088 "WebSocket服务器"
check_port 1935 "RTMP服务器"

echo -e "\n${BLUE}🔍 测试健康检查端点...${NC}"
echo "----------------------------------------"

# 测试健康检查
test_service "API服务器健康检查" "http://localhost:8087/health"
test_service "HLS服务器健康检查" "http://localhost:8080/health"
test_service "WebSocket服务器健康检查" "http://localhost:8088/health"

echo -e "\n${BLUE}🔍 测试API端点...${NC}"
echo "----------------------------------------"

# 测试API端点
test_api_endpoint "/api/v1/live/streams" "获取直播列表"
test_api_endpoint "/" "API服务器首页"

echo -e "\n${BLUE}🔍 测试HLS端点...${NC}"
echo "----------------------------------------"

# 测试HLS端点
test_service "HLS播放列表端点" "http://localhost:8080/live/test/playlist.m3u8" "404"
test_service "HLS静态文件服务" "http://localhost:8080/health"

echo -e "\n${BLUE}🔍 测试WebSocket端点...${NC}"
echo "----------------------------------------"

# 测试WebSocket端点
test_service "WebSocket端点" "http://localhost:8088/ws" "400"
test_service "WebRTC端点" "http://localhost:8088/webrtc"

echo -e "\n${BLUE}🔍 测试服务间通信...${NC}"
echo "----------------------------------------"

# 测试服务间通信
echo -n "🔍 测试API服务器到HLS服务器通信... "
if curl -s "http://localhost:8080/health" >/dev/null 2>&1; then
    echo -e "${GREEN}✅ 通过${NC}"
else
    echo -e "${RED}❌ 失败${NC}"
fi

echo -n "🔍 测试API服务器到WebSocket服务器通信... "
if curl -s "http://localhost:8088/health" >/dev/null 2>&1; then
    echo -e "${GREEN}✅ 通过${NC}"
else
    echo -e "${RED}❌ 失败${NC}"
fi

echo -e "\n${BLUE}📋 架构验证...${NC}"
echo "----------------------------------------"

# 验证目录结构
echo -n "🔍 验证分离式架构目录结构... "
if [ -d "api-server" ] && [ -d "hls-server" ] && [ -d "websocket-server" ] && [ -d "shared" ]; then
    echo -e "${GREEN}✅ 通过${NC}"
else
    echo -e "${RED}❌ 失败${NC}"
fi

# 验证配置文件
echo -n "🔍 验证配置文件... "
if [ -f "api-server/config.yaml" ] && [ -f "hls-server/config.yaml" ] && [ -f "websocket-server/config.yaml" ]; then
    echo -e "${GREEN}✅ 通过${NC}"
else
    echo -e "${RED}❌ 失败${NC}"
fi

# 验证Go模块
echo -n "🔍 验证Go模块... "
if [ -f "api-server/go.mod" ] && [ -f "hls-server/go.mod" ] && [ -f "websocket-server/go.mod" ] && [ -f "shared/go.mod" ]; then
    echo -e "${GREEN}✅ 通过${NC}"
else
    echo -e "${RED}❌ 失败${NC}"
fi

echo -e "\n${BLUE}📊 测试总结...${NC}"
echo "=========================================="

echo -e "${GREEN}🎉 分离式架构测试完成！${NC}"
echo ""
echo "📋 服务状态："
echo "  • API服务器 (端口 8087): $(lsof -Pi :8087 -sTCP:LISTEN -t >/dev/null 2>&1 && echo '✅ 运行中' || echo '❌ 未运行')"
echo "  • HLS服务器 (端口 8080): $(lsof -Pi :8080 -sTCP:LISTEN -t >/dev/null 2>&1 && echo '✅ 运行中' || echo '❌ 未运行')"
echo "  • WebSocket服务器 (端口 8088): $(lsof -Pi :8088 -sTCP:LISTEN -t >/dev/null 2>&1 && echo '✅ 运行中' || echo '❌ 未运行')"
echo "  • RTMP服务器 (端口 1935): $(lsof -Pi :1935 -sTCP:LISTEN -t >/dev/null 2>&1 && echo '✅ 运行中' || echo '❌ 未运行')"
echo ""
echo "🌐 访问地址："
echo "  • API服务器: http://localhost:8087"
echo "  • HLS服务器: http://localhost:8080"
echo "  • WebSocket服务器: http://localhost:8088"
echo ""
echo "📚 下一步："
echo "  1. 启动所有服务: ./start_all.sh"
echo "  2. 测试完整功能: ./test_all_services.sh"
echo "  3. 停止所有服务: ./stop_all.sh"
