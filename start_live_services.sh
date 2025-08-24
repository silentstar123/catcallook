#!/bin/bash

# 直播服务启动脚本
echo "🎥 启动直播服务..."

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 检查端口占用
check_port() {
    local port=$1
    local service=$2
    if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null ; then
        echo -e "${RED}❌ 端口 $port 已被占用，$service 无法启动${NC}"
        return 1
    else
        echo -e "${GREEN}✅ 端口 $port 可用${NC}"
        return 0
    fi
}

# 检查必要端口
echo -e "${BLUE}🔍 检查端口占用情况...${NC}"
check_port 8086 "AdLooking (直播流管理)" || exit 1
check_port 8087 "CatCal Looking (直播器具)" || exit 1
check_port 1937 "RTMP服务器" || exit 1
check_port 8089 "HLS服务器" || exit 1

# 创建日志目录
mkdir -p logs

# 启动 AdLooking (直播流管理服务)
echo -e "${BLUE}🚀 启动 AdLooking 直播流管理服务...${NC}"
cd adlooking
if [ -f simple_main.go ]; then
    nohup go run simple_main.go > ../logs/adlooking.log 2>&1 &
    ADLOOKING_PID=$!
    echo $ADLOOKING_PID > ../logs/adlooking.pid
    echo -e "${GREEN}✅ AdLooking 服务已启动 (PID: $ADLOOKING_PID)${NC}"
elif [ -f go.mod ]; then
    nohup go run main.go > ../logs/adlooking.log 2>&1 &
    ADLOOKING_PID=$!
    echo $ADLOOKING_PID > ../logs/adlooking.pid
    echo -e "${GREEN}✅ AdLooking 服务已启动 (PID: $ADLOOKING_PID)${NC}"
else
    echo -e "${YELLOW}⚠️  AdLooking 服务未初始化，跳过启动${NC}"
fi
cd ..

# 启动 CatCal Looking (直播器具服务)
echo -e "${BLUE}🚀 启动 CatCal Looking 直播器具服务...${NC}"
nohup go run main.go > logs/catcal-looking.log 2>&1 &
CATCAL_LOOKING_PID=$!
echo $CATCAL_LOOKING_PID > logs/catcal-looking.pid
echo -e "${GREEN}✅ CatCal Looking 服务已启动 (PID: $CATCAL_LOOKING_PID)${NC}"

# 等待服务启动
echo -e "${YELLOW}⏳ 等待服务启动...${NC}"
sleep 5

# 检查服务状态
echo -e "${BLUE}🔍 检查服务状态...${NC}"

# 检查 AdLooking
if curl -s http://localhost:8086/health > /dev/null 2>&1; then
    echo -e "${GREEN}✅ AdLooking 服务运行正常${NC}"
else
    echo -e "${RED}❌ AdLooking 服务启动失败${NC}"
fi

# 检查 CatCal Looking
if curl -s http://localhost:8087/api/v1/live/streams > /dev/null 2>&1; then
    echo -e "${GREEN}✅ CatCal Looking 服务运行正常${NC}"
else
    echo -e "${RED}❌ CatCal Looking 服务启动失败${NC}"
fi

# 检查 RTMP 服务器
if curl -s http://localhost:1937 > /dev/null 2>&1; then
    echo -e "${GREEN}✅ RTMP 服务器运行正常${NC}"
else
    echo -e "${YELLOW}⚠️  RTMP 服务器未响应 (这是正常的，RTMP不是HTTP服务)${NC}"
fi

echo ""
echo -e "${GREEN}🎉 直播服务启动完成！${NC}"
echo ""
echo -e "${BLUE}📋 服务信息:${NC}"
echo "  📊 AdLooking (直播流管理): http://localhost:8086"
echo "  🎥 CatCal Looking (直播器具): http://localhost:8087"
echo "  📡 RTMP 推流端口: 1937"
echo "  📺 HLS 播放端口: 8089"
echo ""
echo -e "${BLUE}🔗 访问链接:${NC}"
echo "  📊 管理面板: http://localhost:8086/admin"
echo "  📹 推流页面: http://localhost:8087/static/live-broadcaster.html"
echo "  👀 观看页面: http://localhost:8087/static/live-viewer.html"
echo "  🧪 测试页面: http://localhost:8087/static/live-test.html"
echo ""
echo -e "${YELLOW}💡 使用说明:${NC}"
echo "  1. 先启动 CatCal 主服务 (端口8082)"
echo "  2. 使用推流页面创建直播"
echo "  3. 使用 OBS 推流到 rtmp://localhost:1937/live/[stream_key]"
echo "  4. 使用观看页面观看直播"
echo ""
echo -e "${YELLOW}📝 日志文件:${NC}"
echo "  AdLooking: logs/adlooking.log"
echo "  CatCal Looking: logs/catcal-looking.log"
echo ""
echo -e "${YELLOW}🛑 停止服务:${NC}"
echo "  ./stop_live_services.sh"
