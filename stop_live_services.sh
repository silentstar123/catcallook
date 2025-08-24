#!/bin/bash

# 直播服务停止脚本
echo "🛑 停止直播服务..."

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 停止 AdLooking 服务
if [ -f logs/adlooking.pid ]; then
    ADLOOKING_PID=$(cat logs/adlooking.pid)
    if ps -p $ADLOOKING_PID > /dev/null; then
        echo -e "${BLUE}🛑 停止 AdLooking 服务 (PID: $ADLOOKING_PID)...${NC}"
        kill $ADLOOKING_PID
        sleep 2
        if ps -p $ADLOOKING_PID > /dev/null; then
            echo -e "${YELLOW}⚠️  强制停止 AdLooking 服务...${NC}"
            kill -9 $ADLOOKING_PID
        fi
        echo -e "${GREEN}✅ AdLooking 服务已停止${NC}"
    else
        echo -e "${YELLOW}⚠️  AdLooking 服务未运行${NC}"
    fi
    rm -f logs/adlooking.pid
else
    echo -e "${YELLOW}⚠️  未找到 AdLooking PID 文件${NC}"
fi

# 停止 CatCal Looking 服务
if [ -f logs/catcal-looking.pid ]; then
    CATCAL_LOOKING_PID=$(cat logs/catcal-looking.pid)
    if ps -p $CATCAL_LOOKING_PID > /dev/null; then
        echo -e "${BLUE}🛑 停止 CatCal Looking 服务 (PID: $CATCAL_LOOKING_PID)...${NC}"
        kill $CATCAL_LOOKING_PID
        sleep 2
        if ps -p $CATCAL_LOOKING_PID > /dev/null; then
            echo -e "${YELLOW}⚠️  强制停止 CatCal Looking 服务...${NC}"
            kill -9 $CATCAL_LOOKING_PID
        fi
        echo -e "${GREEN}✅ CatCal Looking 服务已停止${NC}"
    else
        echo -e "${YELLOW}⚠️  CatCal Looking 服务未运行${NC}"
    fi
    rm -f logs/catcal-looking.pid
else
    echo -e "${YELLOW}⚠️  未找到 CatCal Looking PID 文件${NC}"
fi

# 检查端口释放
echo -e "${BLUE}🔍 检查端口释放情况...${NC}"
ports=(8086 8087 1937 8089)
for port in "${ports[@]}"; do
    if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null ; then
        echo -e "${RED}❌ 端口 $port 仍被占用${NC}"
    else
        echo -e "${GREEN}✅ 端口 $port 已释放${NC}"
    fi
done

echo ""
echo -e "${GREEN}🎉 直播服务停止完成！${NC}"
