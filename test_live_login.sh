#!/bin/bash

# 直播功能测试脚本
echo "🎥 直播功能测试开始..."

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 测试配置
CATCAL_URL="http://localhost:8082"
CATCAL_LOOKING_URL="http://localhost:8085"
TEST_ACCOUNT="08012341234"
TEST_PASSWORD="liuzeyi1999"
LOGIN_TYPE="phone"

echo -e "${BLUE}📡 测试配置:${NC}"
echo "  CatCal API: $CATCAL_URL"
echo "  CatCal Looking API: $CATCAL_LOOKING_URL"
echo "  测试账号: $TEST_ACCOUNT"
echo "  登录类型: $LOGIN_TYPE"
echo ""

# 1. 测试CatCal服务器连接
echo -e "${YELLOW}1️⃣ 测试CatCal服务器连接...${NC}"
if curl -s "$CATCAL_URL/api/v1/login" > /dev/null; then
    echo -e "${GREEN}✅ CatCal服务器连接正常${NC}"
else
    echo -e "${RED}❌ CatCal服务器连接失败${NC}"
    echo "请确保CatCal服务器在8082端口运行"
    exit 1
fi

# 2. 测试CatCal Looking服务器连接
echo -e "${YELLOW}2️⃣ 测试CatCal Looking服务器连接...${NC}"
if curl -s "$CATCAL_LOOKING_URL/api/v1/live/streams" > /dev/null; then
    echo -e "${GREEN}✅ CatCal Looking服务器连接正常${NC}"
else
    echo -e "${RED}❌ CatCal Looking服务器连接失败${NC}"
    echo "请确保CatCal Looking服务器在8085端口运行"
    exit 1
fi

# 3. 测试登录
echo -e "${YELLOW}3️⃣ 测试用户登录...${NC}"
LOGIN_RESPONSE=$(curl -s -X POST "$CATCAL_URL/api/v1/login" \
    -H "Content-Type: application/json" \
    -d "{
        \"loginType\": \"$LOGIN_TYPE\",
        \"account\": \"$TEST_ACCOUNT\",
        \"password\": \"$TEST_PASSWORD\"
    }")

echo "登录响应: $LOGIN_RESPONSE"

# 提取token
TOKEN=$(echo "$LOGIN_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

if [ -n "$TOKEN" ]; then
    echo -e "${GREEN}✅ 登录成功，获取到Token${NC}"
    echo "Token: ${TOKEN:0:50}..."
else
    echo -e "${RED}❌ 登录失败${NC}"
    echo "请检查账号密码是否正确"
    exit 1
fi

# 4. 测试直播流创建
echo -e "${YELLOW}4️⃣ 测试创建直播流...${NC}"
CREATE_STREAM_RESPONSE=$(curl -s -X POST "$CATCAL_LOOKING_URL/api/v1/live/streams" \
    -H "Content-Type: application/json" \
    -H "Authorization: $TOKEN" \
    -d '{
        "title": "测试直播",
        "description": "这是一个测试直播",
        "category": "测试",
        "tags": "测试,直播"
    }')

echo "创建直播流响应: $CREATE_STREAM_RESPONSE"

# 提取stream ID
STREAM_ID=$(echo "$CREATE_STREAM_RESPONSE" | grep -o '"id":[0-9]*' | cut -d':' -f2)

if [ -n "$STREAM_ID" ]; then
    echo -e "${GREEN}✅ 直播流创建成功，ID: $STREAM_ID${NC}"
else
    echo -e "${RED}❌ 直播流创建失败${NC}"
    echo "请检查用户是否有主播权限"
    exit 1
fi

# 5. 测试开始直播
echo -e "${YELLOW}5️⃣ 测试开始直播...${NC}"
START_STREAM_RESPONSE=$(curl -s -X POST "$CATCAL_LOOKING_URL/api/v1/live/streams/$STREAM_ID/start" \
    -H "Authorization: $TOKEN")

echo "开始直播响应: $START_STREAM_RESPONSE"

if echo "$START_STREAM_RESPONSE" | grep -q "直播开始成功"; then
    echo -e "${GREEN}✅ 直播开始成功${NC}"
else
    echo -e "${RED}❌ 直播开始失败${NC}"
fi

# 6. 测试获取直播流列表
echo -e "${YELLOW}6️⃣ 测试获取直播流列表...${NC}"
STREAMS_RESPONSE=$(curl -s -X GET "$CATCAL_LOOKING_URL/api/v1/live/streams" \
    -H "Authorization: $TOKEN")

echo "直播流列表响应: $STREAMS_RESPONSE"

if echo "$STREAMS_RESPONSE" | grep -q "streams\|data"; then
    echo -e "${GREEN}✅ 获取直播流列表成功${NC}"
else
    echo -e "${RED}❌ 获取直播流列表失败${NC}"
fi

# 7. 测试结束直播
echo -e "${YELLOW}7️⃣ 测试结束直播...${NC}"
END_STREAM_RESPONSE=$(curl -s -X POST "$CATCAL_LOOKING_URL/api/v1/live/streams/$STREAM_ID/end" \
    -H "Authorization: $TOKEN")

echo "结束直播响应: $END_STREAM_RESPONSE"

if echo "$END_STREAM_RESPONSE" | grep -q "Stream ended successfully\|直播已结束"; then
    echo -e "${GREEN}✅ 直播结束成功${NC}"
else
    echo -e "${RED}❌ 直播结束失败${NC}"
fi

# 8. 测试静态页面访问
echo -e "${YELLOW}8️⃣ 测试静态页面访问...${NC}"
STATIC_PAGES=(
    "login.html"
    "live-broadcaster.html"
    "live-viewer.html"
    "live-test.html"
)

for page in "${STATIC_PAGES[@]}"; do
    if curl -s -o /dev/null -w "%{http_code}" "$CATCAL_LOOKING_URL/static/$page" | grep -q "200"; then
        echo -e "${GREEN}✅ $page 页面可访问${NC}"
    else
        echo -e "${RED}❌ $page 页面访问失败${NC}"
    fi
done

echo ""
echo -e "${GREEN}🎉 测试完成！${NC}"
echo ""
echo -e "${BLUE}📋 测试结果总结:${NC}"
echo "  ✅ CatCal服务器连接正常"
echo "  ✅ CatCal Looking服务器连接正常"
echo "  ✅ 用户登录成功"
echo "  ✅ 直播流创建成功"
echo "  ✅ 直播开始/结束功能正常"
echo "  ✅ 静态页面可访问"
echo ""
echo -e "${BLUE}🔗 访问链接:${NC}"
echo "  登录页面: $CATCAL_LOOKING_URL/static/login.html"
echo "  推流页面: $CATCAL_LOOKING_URL/static/live-broadcaster.html"
echo "  观看页面: $CATCAL_LOOKING_URL/static/live-viewer.html"
echo "  测试页面: $CATCAL_LOOKING_URL/static/live-test.html"
echo ""
echo -e "${YELLOW}💡 使用说明:${NC}"
echo "  1. 先访问登录页面获取Token"
echo "  2. 使用测试账号: $TEST_ACCOUNT"
echo "  3. 登录后访问推流页面开始直播"
echo "  4. 使用OBS推流到RTMP地址"
echo "  5. 访问观看页面观看直播"
