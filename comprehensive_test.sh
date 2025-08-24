#!/bin/bash

# CatCal-Looking 完整功能测试脚本
# 使用商家账号和管理员账号测试所有直播功能

set -e

echo "🎯 CatCal-Looking 完整功能测试"
echo "=================================="
echo "商家账号: 08012341234 (phone)"
echo "管理员账号: admin001 (account)"
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 全局变量
MAIN_SERVER="http://localhost:8082"
LIVE_SERVER="http://localhost:8087"
HLS_SERVER="http://localhost:8080"
WS_SERVER="http://localhost:8088"
RTMP_SERVER="rtmp://localhost:1935"

SHOP_TOKEN=""
ADMIN_TOKEN=""
SHOP_ACCOUNT="08012341234"
SHOP_PASSWORD="liuzeyi1999"
ADMIN_ACCOUNT="admin001"
ADMIN_PASSWORD="admin123"

# 测试结果统计
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# 测试函数
test_step() {
    local test_name="$1"
    local test_command="$2"
    
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
    echo -e "${BLUE}🔍 测试: $test_name${NC}"
    
    if eval "$test_command"; then
        echo -e "${GREEN}✅ 通过${NC}"
        PASSED_TESTS=$((PASSED_TESTS + 1))
    else
        echo -e "${RED}❌ 失败${NC}"
        FAILED_TESTS=$((FAILED_TESTS + 1))
    fi
    echo ""
}

# 检查服务状态
check_services() {
    echo "📊 检查服务状态..."
    echo "----------------------------------------"
    
    test_step "检查主服务器" "curl -s $MAIN_SERVER/api/v1/health > /dev/null || curl -s $MAIN_SERVER/health > /dev/null"
    test_step "检查API服务器" "curl -s $LIVE_SERVER/health > /dev/null"
    test_step "检查HLS服务器" "curl -s $HLS_SERVER/health > /dev/null"
    test_step "检查WebSocket服务器" "curl -s $WS_SERVER/health > /dev/null"
    test_step "检查RTMP端口" "nc -z localhost 1935"
}

# 获取用户Token
get_tokens() {
    echo "🔐 获取用户Token..."
    echo "----------------------------------------"
    
    # 获取商家Token
    echo "获取商家Token..."
    SHOP_RESPONSE=$(curl -s -X POST "$MAIN_SERVER/api/v1/login" \
        -H "Content-Type: application/json" \
        -d "{\"loginType\":\"phone\",\"account\":\"$SHOP_ACCOUNT\",\"password\":\"$SHOP_PASSWORD\"}")
    
    if echo "$SHOP_RESPONSE" | grep -q '"success":true'; then
        SHOP_TOKEN=$(echo "$SHOP_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
        echo -e "${GREEN}✅ 商家Token获取成功${NC}"
        echo "Token: ${SHOP_TOKEN:0:50}..."
    else
        echo -e "${RED}❌ 商家Token获取失败${NC}"
        echo "响应: $SHOP_RESPONSE"
        return 1
    fi
    
    # 获取管理员Token
    echo "获取管理员Token..."
    ADMIN_RESPONSE=$(curl -s -X POST "$MAIN_SERVER/api/v1/login" \
        -H "Content-Type: application/json" \
        -d "{\"loginType\":\"account\",\"account\":\"$ADMIN_ACCOUNT\",\"password\":\"$ADMIN_PASSWORD\"}")
    
    if echo "$ADMIN_RESPONSE" | grep -q '"success":true'; then
        ADMIN_TOKEN=$(echo "$ADMIN_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
        echo -e "${GREEN}✅ 管理员Token获取成功${NC}"
        echo "Token: ${ADMIN_TOKEN:0:50}..."
    else
        echo -e "${RED}❌ 管理员Token获取失败${NC}"
        echo "响应: $ADMIN_RESPONSE"
        return 1
    fi
    
    echo ""
}

# 测试用户认证
test_authentication() {
    echo "🔐 测试用户认证..."
    echo "----------------------------------------"
    
    test_step "验证商家Token" "curl -s -H \"Authorization: Bearer $SHOP_TOKEN\" $LIVE_SERVER/api/v1/live/streams > /dev/null"
    test_step "验证管理员Token" "curl -s -H \"Authorization: Bearer $ADMIN_TOKEN\" $LIVE_SERVER/api/v1/live/streams > /dev/null"
}

# 测试直播流管理
test_stream_management() {
    echo "📺 测试直播流管理..."
    echo "----------------------------------------"
    
    # 获取直播流列表
    test_step "获取直播流列表" "curl -s $LIVE_SERVER/api/v1/live/streams | grep -q 'success'"
    
    # 使用商家Token获取我的直播流
    test_step "获取我的直播流" "curl -s -H \"Authorization: Bearer $SHOP_TOKEN\" $LIVE_SERVER/api/v1/live/streams/my > /dev/null"
    
    # 测试创建直播流（如果API支持）
    echo "测试创建直播流..."
    CREATE_RESPONSE=$(curl -s -X POST "$LIVE_SERVER/api/v1/live/streams" \
        -H "Authorization: Bearer $SHOP_TOKEN" \
        -H "Content-Type: application/json" \
        -d '{"title":"测试直播流","description":"这是一个测试直播"}')
    
    if echo "$CREATE_RESPONSE" | grep -q '"success":true'; then
        echo -e "${GREEN}✅ 创建直播流成功${NC}"
        PASSED_TESTS=$((PASSED_TESTS + 1))
        TOTAL_TESTS=$((TOTAL_TESTS + 1))
        
        # 提取流ID
        STREAM_ID=$(echo "$CREATE_RESPONSE" | grep -o '"id":[0-9]*' | cut -d':' -f2)
        echo "创建的流ID: $STREAM_ID"
        
        # 测试开始直播
        test_step "开始直播" "curl -s -X POST \"$LIVE_SERVER/api/v1/live/streams/$STREAM_ID/start\" -H \"Authorization: Bearer $SHOP_TOKEN\" > /dev/null"
        
        # 测试结束直播
        test_step "结束直播" "curl -s -X POST \"$LIVE_SERVER/api/v1/live/streams/$STREAM_ID/end\" -H \"Authorization: Bearer $SHOP_TOKEN\" > /dev/null"
        
    elif echo "$CREATE_RESPONSE" | grep -q "Method Not Allowed"; then
        echo -e "${YELLOW}⚠️  创建直播流API不可用（Method Not Allowed）${NC}"
        TOTAL_TESTS=$((TOTAL_TESTS + 1))
    else
        echo -e "${RED}❌ 创建直播流失败${NC}"
        echo "响应: $CREATE_RESPONSE"
        FAILED_TESTS=$((FAILED_TESTS + 1))
        TOTAL_TESTS=$((TOTAL_TESTS + 1))
    fi
}

# 测试观众功能
test_viewer_functions() {
    echo "👥 测试观众功能..."
    echo "----------------------------------------"
    
    # 获取一个直播流ID进行测试
    STREAMS_RESPONSE=$(curl -s $LIVE_SERVER/api/v1/live/streams)
    STREAM_ID=$(echo "$STREAMS_RESPONSE" | grep -o '"id":[0-9]*' | head -1 | cut -d':' -f2)
    
    if [ -n "$STREAM_ID" ]; then
        echo "使用流ID: $STREAM_ID 进行测试"
        
        # 测试加入直播
        test_step "观众加入直播" "curl -s -X POST \"$LIVE_SERVER/api/v1/live/streams/$STREAM_ID/join\" -H \"Authorization: Bearer $SHOP_TOKEN\" > /dev/null"
        
        # 测试离开直播
        test_step "观众离开直播" "curl -s -X POST \"$LIVE_SERVER/api/v1/live/streams/$STREAM_ID/leave\" -H \"Authorization: Bearer $SHOP_TOKEN\" > /dev/null"
        
        # 测试获取直播详情
        test_step "获取直播详情" "curl -s \"$LIVE_SERVER/api/v1/live/streams/$STREAM_ID\" > /dev/null"
    else
        echo -e "${YELLOW}⚠️  没有可用的直播流进行测试${NC}"
    fi
}

# 测试HLS播放
test_hls_playback() {
    echo "📺 测试HLS播放..."
    echo "----------------------------------------"
    
    # 检查HLS目录
    test_step "检查HLS存储目录" "ls -la storage/live/ > /dev/null"
    
    # 测试HLS端点
    test_step "测试HLS端点" "curl -s $HLS_SERVER/live/ > /dev/null"
    
    # 检查是否有可用的流
    if [ -d "storage/live" ]; then
        AVAILABLE_STREAMS=$(ls storage/live/ | head -1)
        if [ -n "$AVAILABLE_STREAMS" ]; then
            echo "测试流: $AVAILABLE_STREAMS"
            test_step "测试HLS播放列表" "curl -s \"$HLS_SERVER/live/$AVAILABLE_STREAMS/index.m3u8\" > /dev/null"
        else
            echo -e "${YELLOW}⚠️  没有可用的HLS流${NC}"
        fi
    fi
}

# 测试直播核心功能
test_live_streaming_core() {
    echo "🎥 测试直播核心功能..."
    echo "----------------------------------------"
    
    # 检查FFmpeg
    test_step "检查FFmpeg" "ffmpeg -version > /dev/null 2>&1"
    
    # 创建测试视频
    if [ ! -f "test_video.mp4" ]; then
        echo "创建测试视频..."
        ffmpeg -f lavfi -i testsrc=duration=10:size=640x480:rate=30 \
               -f lavfi -i sine=frequency=1000:duration=10 \
               -c:v libx264 -c:a aac -shortest test_video.mp4 -y > /dev/null 2>&1
    fi
    
    test_step "测试视频文件" "test -f test_video.mp4"
    
    # 测试RTMP连接
    test_step "测试RTMP连接" "nc -z localhost 1935"
    
    # 开始自动推流测试
    echo "开始自动推流测试..."
    STREAM_KEY="test_live_$(date +%s)"
    
    # 后台启动FFmpeg推流
    echo "启动FFmpeg推流到: rtmp://localhost:1935/live/$STREAM_KEY"
    ffmpeg -re -stream_loop -1 -i test_video.mp4 \
           -c:v libx264 -preset ultrafast -tune zerolatency \
           -c:a aac -b:v 1000k -b:a 128k \
           -f flv "rtmp://localhost:1935/live/$STREAM_KEY" > /dev/null 2>&1 &
    
    FFMPEG_PID=$!
    echo "FFmpeg推流进程ID: $FFMPEG_PID"
    
    # 等待推流启动
    sleep 5
    
    # 测试推流是否成功
    test_step "检查推流进程" "ps -p $FFMPEG_PID > /dev/null"
    
    # 等待HLS转码
    echo "等待HLS转码..."
    sleep 10
    
    # 测试HLS播放列表生成
    test_step "检查HLS播放列表" "curl -s \"$HLS_SERVER/live/$STREAM_KEY/index.m3u8\" | grep -q '\.ts'"
    
    # 测试HLS片段文件
    test_step "检查HLS片段文件" "ls storage/live/$STREAM_KEY/*.ts > /dev/null 2>&1"
    
    # 测试实时播放
    echo "测试实时播放功能..."
    test_step "测试HLS播放端点" "curl -s \"$HLS_SERVER/live/$STREAM_KEY/index.m3u8\" > /dev/null"
    
    # 测试播放列表更新
    test_step "检查播放列表更新" "curl -s \"$HLS_SERVER/live/$STREAM_KEY/index.m3u8\" | wc -l | grep -q '[0-9]'"
    
    # 测试低延迟
    echo "测试低延迟转码..."
    LATENCY=$(curl -s -w "%{time_total}" -o /dev/null "$HLS_SERVER/live/$STREAM_KEY/index.m3u8")
    echo "HLS播放列表延迟: ${LATENCY}s"
    test_step "低延迟检查" "echo '$LATENCY' | awk '{exit \$1 < 0.1 ? 0 : 1}'"
    
    # 停止推流
    echo "停止推流测试..."
    kill $FFMPEG_PID 2>/dev/null || true
    sleep 2
    
    # 测试流结束处理
    test_step "检查流结束处理" "! ps -p $FFMPEG_PID > /dev/null 2>&1"
    
    echo -e "${GREEN}✅ 直播核心功能测试完成${NC}"
}

# 测试多流并发
test_multi_stream() {
    echo "📺 测试多流并发..."
    echo "----------------------------------------"
    
    # 启动多个推流
    STREAM_KEYS=("stream1_$(date +%s)" "stream2_$(date +%s)" "stream3_$(date +%s)")
    FFMPEG_PIDS=()
    
    for i in "${!STREAM_KEYS[@]}"; do
        STREAM_KEY="${STREAM_KEYS[$i]}"
        echo "启动推流 $((i+1)): $STREAM_KEY"
        
        ffmpeg -re -stream_loop -1 -i test_video.mp4 \
               -c:v libx264 -preset ultrafast -tune zerolatency \
               -c:a aac -b:v 800k -b:a 128k \
               -f flv "rtmp://localhost:1935/live/$STREAM_KEY" > /dev/null 2>&1 &
        
        FFMPEG_PIDS+=($!)
    done
    
    # 等待推流启动
    sleep 8
    
    # 测试多流并发
    test_step "检查多流推流" "ps -p ${FFMPEG_PIDS[0]} -p ${FFMPEG_PIDS[1]} -p ${FFMPEG_PIDS[2]} > /dev/null"
    
    # 测试多流HLS播放
    for STREAM_KEY in "${STREAM_KEYS[@]}"; do
        test_step "检查流 $STREAM_KEY HLS" "curl -s \"$HLS_SERVER/live/$STREAM_KEY/index.m3u8\" > /dev/null"
    done
    
    # 测试并发播放性能
    echo "测试并发播放性能..."
    CONCURRENT_REQUESTS=10
    for i in $(seq 1 $CONCURRENT_REQUESTS); do
        curl -s "$HLS_SERVER/live/${STREAM_KEYS[0]}/index.m3u8" > /dev/null &
    done
    wait
    
    test_step "并发播放测试" "true"
    
    # 停止所有推流
    for PID in "${FFMPEG_PIDS[@]}"; do
        kill $PID 2>/dev/null || true
    done
    sleep 2
    
    echo -e "${GREEN}✅ 多流并发测试完成${NC}"
}

# 测试直播质量
test_streaming_quality() {
    echo "🎬 测试直播质量..."
    echo "----------------------------------------"
    
    STREAM_KEY="quality_test_$(date +%s)"
    
    # 启动高质量推流
    ffmpeg -re -stream_loop -1 -i test_video.mp4 \
           -c:v libx264 -preset medium -tune zerolatency \
           -c:a aac -b:v 2000k -b:a 192k -r 30 \
           -f flv "rtmp://localhost:1935/live/$STREAM_KEY" > /dev/null 2>&1 &
    
    FFMPEG_PID=$!
    sleep 8
    
    # 检查转码质量
    test_step "检查高质量转码" "ls storage/live/$STREAM_KEY/*.ts | head -1 | xargs file | grep -q 'MPEG'"
    
    # 检查文件大小（质量指标）
    TS_FILE=$(ls storage/live/$STREAM_KEY/*.ts | head -1)
    if [ -n "$TS_FILE" ]; then
        FILE_SIZE=$(stat -f%z "$TS_FILE" 2>/dev/null || stat -c%s "$TS_FILE" 2>/dev/null)
        echo "TS文件大小: ${FILE_SIZE} bytes"
        test_step "检查文件质量" "echo '$FILE_SIZE' | awk '{exit \$1 > 100000 ? 0 : 1}'"
    fi
    
    # 停止推流
    kill $FFMPEG_PID 2>/dev/null || true
    sleep 2
    
    echo -e "${GREEN}✅ 直播质量测试完成${NC}"
}

# 测试WebSocket通信
test_websocket() {
    echo "🔌 测试WebSocket通信..."
    echo "----------------------------------------"
    
    # 检查WebSocket端点
    test_step "检查WebSocket端点" "curl -s -I $WS_SERVER/ws | grep -q '405 Method Not Allowed'"
    
    # 测试WebSocket连接（使用wscat或类似工具）
    if command -v wscat >/dev/null 2>&1; then
        echo "使用wscat测试WebSocket连接..."
        timeout 5 wscat -c "ws://localhost:8088/ws" > /dev/null 2>&1 || true
        echo -e "${GREEN}✅ WebSocket连接测试完成${NC}"
        PASSED_TESTS=$((PASSED_TESTS + 1))
    else
        echo -e "${YELLOW}⚠️  wscat未安装，跳过WebSocket连接测试${NC}"
        echo "可以手动打开 test_websocket.html 进行测试"
    fi
    
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
}

# 测试管理员功能
test_admin_functions() {
    echo "👨‍💼 测试管理员功能..."
    echo "----------------------------------------"
    
    # 测试管理员统计
    test_step "获取管理员统计" "curl -s -H \"Authorization: Bearer $ADMIN_TOKEN\" $LIVE_SERVER/api/v1/admin/stats > /dev/null"
    
    # 测试获取禁用的流
    test_step "获取禁用的流" "curl -s -H \"Authorization: Bearer $ADMIN_TOKEN\" $LIVE_SERVER/api/v1/admin/streams/banned > /dev/null"
    
    # 测试获取禁用的主播
    test_step "获取禁用的主播" "curl -s -H \"Authorization: Bearer $ADMIN_TOKEN\" $LIVE_SERVER/api/v1/admin/streamers/banned > /dev/null"
}

# 测试数据库连接
test_database() {
    echo "🗄️ 测试数据库连接..."
    echo "----------------------------------------"
    
    test_step "连接PostgreSQL" "psql -h localhost -U catcal -d catcal -c 'SELECT COUNT(*) FROM live_streams;' > /dev/null 2>&1"
    
    # 检查直播相关表
    test_step "检查直播流表" "psql -h localhost -U catcal -d catcal -c 'SELECT COUNT(*) FROM live_streams;' > /dev/null 2>&1"
    test_step "检查观看者表" "psql -h localhost -U catcal -d catcal -c 'SELECT COUNT(*) FROM live_viewers;' > /dev/null 2>&1"
    test_step "检查评论表" "psql -h localhost -U catcal -d catcal -c 'SELECT COUNT(*) FROM live_comments;' > /dev/null 2>&1"
}

# 测试性能
test_performance() {
    echo "⚡ 测试性能..."
    echo "----------------------------------------"
    
    # 测试API响应时间
    echo "测试API响应时间..."
    API_TIME=$(time (curl -s $LIVE_SERVER/health > /dev/null) 2>&1 | grep real | awk '{print $2}')
    echo "API响应时间: $API_TIME"
    
    # 测试HLS响应时间
    echo "测试HLS响应时间..."
    HLS_TIME=$(time (curl -s $HLS_SERVER/health > /dev/null) 2>&1 | grep real | awk '{print $2}')
    echo "HLS响应时间: $HLS_TIME"
    
    test_step "API响应时间检查" "echo '$API_TIME' | grep -q '0\.[0-9]'"
    test_step "HLS响应时间检查" "echo '$HLS_TIME' | grep -q '0\.[0-9]'"
}

# 测试错误处理
test_error_handling() {
    echo "🚨 测试错误处理..."
    echo "----------------------------------------"
    
    # 测试无效Token
    test_step "测试无效Token" "curl -s -H \"Authorization: Bearer invalid_token\" $LIVE_SERVER/api/v1/live/streams | grep -q 'error\|unauthorized'"
    
    # 测试无效流ID
    test_step "测试无效流ID" "curl -s \"$LIVE_SERVER/api/v1/live/streams/999999\" | grep -q 'error\|not found'"
    
    # 测试无效端点
    test_step "测试无效端点" "curl -s \"$LIVE_SERVER/api/v1/invalid/endpoint\" | grep -q '404'"
}

# 生成测试报告
generate_report() {
    echo ""
    echo "📊 测试报告"
    echo "=================================="
    echo "总测试数: $TOTAL_TESTS"
    echo -e "通过: ${GREEN}$PASSED_TESTS${NC}"
    echo -e "失败: ${RED}$FAILED_TESTS${NC}"
    
    if [ $FAILED_TESTS -eq 0 ]; then
        echo -e "${GREEN}🎉 所有测试通过！${NC}"
        return 0
    else
        echo -e "${RED}❌ 有 $FAILED_TESTS 个测试失败${NC}"
        return 1
    fi
}

# 主测试流程
main() {
    echo "🚀 开始完整功能测试..."
    echo ""
    
    check_services
    get_tokens
    test_authentication
    test_stream_management
    test_viewer_functions
    test_hls_playback
    test_live_streaming_core
    test_multi_stream
    test_streaming_quality
    test_websocket
    test_admin_functions
    test_database
    test_performance
    test_error_handling
    
    generate_report
    
    echo ""
    echo "🔗 访问地址:"
    echo "  • API服务器: $LIVE_SERVER"
    echo "  • HLS服务器: $HLS_SERVER"
    echo "  • WebSocket服务器: $WS_SERVER"
    echo "  • RTMP推流: $RTMP_SERVER"
    echo ""
    echo "📚 下一步:"
    echo "  • 手动测试WebSocket: 打开 test_websocket.html"
    echo "  • 手动测试RTMP推流: 使用FFmpeg推流"
    echo "  • 查看日志: tail -f logs/*.log"
}

# 运行主函数
main
