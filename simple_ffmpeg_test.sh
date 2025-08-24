#!/bin/bash

# 简单的FFmpeg推流到文件测试
echo "🎯 简单FFmpeg推流到文件测试"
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

echo "📊 检查前置条件..."
test_step "检查FFmpeg" "ffmpeg -version > /dev/null 2>&1"

echo ""
echo "🎥 测试FFmpeg推流到文件..."
echo "----------------------------------------"

# 创建测试视频文件
if [ ! -f "test_video.mp4" ]; then
    echo "📹 创建测试视频文件..."
    ffmpeg -f lavfi -i testsrc=duration=10:size=320x240:rate=1 -f lavfi -i sine=frequency=1000:duration=10 -c:v libx264 -c:a aac test_video.mp4 > /dev/null 2>&1
fi

# 生成流密钥
STREAM_KEY="simple_$(date +%s)"
echo "🔑 使用流密钥: $STREAM_KEY"

# 创建目录
mkdir -p "storage/live/$STREAM_KEY"

# 方法1：直接输出到FLV文件
echo "📹 方法1：直接输出到FLV文件"
ffmpeg -re -stream_loop -1 -i test_video.mp4 \
       -c:v libx264 -preset ultrafast -tune zerolatency \
       -c:a aac -b:v 1000k -b:a 128k \
       -f flv "storage/live/$STREAM_KEY/input.flv" > /dev/null 2>&1 &
FFMPEG_PID1=$!
echo "FFmpeg推流进程ID: $FFMPEG_PID1"

# 等待FLV文件生成
sleep 5

# 检查FLV文件
test_step "检查FLV文件" "[ -f 'storage/live/$STREAM_KEY/input.flv' ]"
test_step "检查FLV文件大小" "[ -s 'storage/live/$STREAM_KEY/input.flv' ]"

# 方法2：从FLV文件转码到HLS
echo "🎬 方法2：从FLV文件转码到HLS"
ffmpeg -re -i "storage/live/$STREAM_KEY/input.flv" \
       -c:v libx264 -preset ultrafast -tune zerolatency \
       -c:a aac -b:v 1000k -b:a 128k \
       -f hls -hls_time 2 -hls_list_size 6 \
       -hls_flags delete_segments \
       -hls_segment_filename "storage/live/$STREAM_KEY/segment_%03d.ts" \
       "storage/live/$STREAM_KEY/index.m3u8" > /dev/null 2>&1 &
FFMPEG_PID2=$!
echo "FFmpeg转码进程ID: $FFMPEG_PID2"

# 等待HLS转码
sleep 10

# 检查HLS文件
test_step "检查HLS播放列表" "[ -f 'storage/live/$STREAM_KEY/index.m3u8' ]"
test_step "检查HLS片段文件" "ls storage/live/$STREAM_KEY/*.ts > /dev/null 2>&1"

# 测试HLS播放
echo "📺 测试HLS播放..."
test_step "检查播放列表内容" "grep -q '\.ts' storage/live/$STREAM_KEY/index.m3u8"

# 停止进程
echo "🛑 停止测试..."
kill $FFMPEG_PID1 $FFMPEG_PID2 2>/dev/null || true
sleep 2

# 检查进程结束
test_step "检查进程结束" "! ps -p $FFMPEG_PID1 > /dev/null 2>&1 && ! ps -p $FFMPEG_PID2 > /dev/null 2>&1"

echo ""
echo "📊 测试结果总结:"
echo "----------------------------------------"
echo "✅ 简单FFmpeg推流到文件测试完成"
echo "📁 FLV文件路径: storage/live/$STREAM_KEY/input.flv"
echo "📺 HLS播放列表: storage/live/$STREAM_KEY/index.m3u8"
echo "🎬 转码方式: 视频文件 → FLV文件 → HLS片段"
