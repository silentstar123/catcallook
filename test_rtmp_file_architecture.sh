#!/bin/bash

# RTMP推流到文件架构测试脚本
echo "🎯 RTMP推流到文件架构测试"
echo "=================================="

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# 测试函数
test_step() {
    local test_name="$1"
    local command="$2"
    
    echo -n "🔍 测试: $test_name... "
    if eval "$command" > /dev/null 2>&1; then
        echo -e "${GREEN}✅ 通过${NC}"
        return 0
    else
        echo -e "${RED}❌ 失败${NC}"
        return 1
    fi
}

echo "📊 检查服务状态..."
test_step "检查HLS服务器" "curl -s http://localhost:8080/health | grep -q 'ok'"
test_step "检查RTMP端口" "nc -z localhost 1935"

echo ""
echo "🎥 测试RTMP推流到文件架构..."
echo "----------------------------------------"

# 创建测试视频文件
if [ ! -f "test_video.mp4" ]; then
    echo "📹 创建测试视频文件..."
    ffmpeg -f lavfi -i testsrc=duration=10:size=320x240:rate=1 -f lavfi -i sine=frequency=1000:duration=10 -c:v libx264 -c:a aac test_video.mp4 > /dev/null 2>&1
fi

# 生成流密钥
STREAM_KEY="test_file_$(date +%s)"
echo "🔑 使用流密钥: $STREAM_KEY"

# 启动FFmpeg推流
echo "🚀 启动FFmpeg推流到: rtmp://localhost:1935/live/$STREAM_KEY"
ffmpeg -re -stream_loop -1 -i test_video.mp4 \
       -c:v libx264 -preset ultrafast -tune zerolatency \
       -c:a aac -b:v 1000k -b:a 128k \
       -f flv "rtmp://localhost:1935/live/$STREAM_KEY" > /dev/null 2>&1 &
FFMPEG_PID=$!
echo "FFmpeg推流进程ID: $FFMPEG_PID"

# 等待推流开始
sleep 5

# 检查推流进程
test_step "检查推流进程" "ps -p $FFMPEG_PID > /dev/null"

# 等待FLV文件生成
echo "⏳ 等待FLV文件生成..."
for i in {1..30}; do
    if [ -f "storage/live/$STREAM_KEY/input.flv" ]; then
        echo "✅ FLV文件已生成"
        break
    fi
    sleep 1
done

# 检查FLV文件
test_step "检查FLV文件" "[ -f 'storage/live/$STREAM_KEY/input.flv' ]"
test_step "检查FLV文件大小" "[ -s 'storage/live/$STREAM_KEY/input.flv' ]"

# 等待HLS转码
echo "⏳ 等待HLS转码..."
for i in {1..60}; do
    if [ -f "storage/live/$STREAM_KEY/index.m3u8" ]; then
        echo "✅ HLS播放列表已生成"
        break
    fi
    sleep 1
done

# 检查HLS文件
test_step "检查HLS播放列表" "[ -f 'storage/live/$STREAM_KEY/index.m3u8' ]"
test_step "检查HLS片段文件" "ls storage/live/$STREAM_KEY/*.ts > /dev/null 2>&1"

# 测试HLS播放
echo "📺 测试HLS播放..."
test_step "测试HLS播放端点" "curl -s 'http://localhost:8080/live/$STREAM_KEY/index.m3u8' > /dev/null"
test_step "检查播放列表内容" "curl -s 'http://localhost:8080/live/$STREAM_KEY/index.m3u8' | grep -q '\.ts'"

# 停止推流
echo "🛑 停止推流测试..."
kill $FFMPEG_PID 2>/dev/null || true
sleep 2

# 检查流结束处理
test_step "检查流结束处理" "! ps -p $FFMPEG_PID > /dev/null 2>&1"

echo ""
echo "📊 测试结果总结:"
echo "----------------------------------------"
echo "✅ RTMP推流到文件架构测试完成"
echo "📁 FLV文件路径: storage/live/$STREAM_KEY/input.flv"
echo "📺 HLS播放列表: http://localhost:8080/live/$STREAM_KEY/index.m3u8"
echo "🎬 转码方式: FLV文件 → FFmpeg → HLS片段"
