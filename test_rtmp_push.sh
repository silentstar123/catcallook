#!/bin/bash

echo "🎥 测试RTMP推流功能..."
echo "=================================="

# 检查FFmpeg是否可用
if ! command -v ffmpeg >/dev/null 2>&1; then
    echo "❌ FFmpeg不可用，请先安装FFmpeg"
    exit 1
fi

# 检查RTMP服务器
echo "1. 检查RTMP服务器..."
if nc -z localhost 1936 2>/dev/null; then
    echo "✅ RTMP服务器运行正常 (端口1936)"
else
    echo "❌ RTMP服务器未运行"
    exit 1
fi

# 获取最新的流密钥
echo "2. 获取最新的流密钥..."
LATEST_STREAM=$(find ./storage/live -type d -name "*" -exec basename {} \; | grep -v "test" | head -1)
if [ -n "$LATEST_STREAM" ]; then
    echo "使用流密钥: $LATEST_STREAM"
else
    echo "❌ 没有找到可用的流密钥"
    exit 1
fi

# 创建测试视频
echo "3. 创建测试视频..."
TEST_VIDEO="./test_video.mp4"
if [ ! -f "$TEST_VIDEO" ]; then
    echo "生成测试视频..."
    ffmpeg -f lavfi -i testsrc=duration=10:size=640x480:rate=30 -f lavfi -i sine=frequency=1000:duration=10 -c:v libx264 -c:a aac -shortest "$TEST_VIDEO" -y > /dev/null 2>&1
    if [ $? -eq 0 ]; then
        echo "✅ 测试视频生成成功"
    else
        echo "❌ 测试视频生成失败"
        exit 1
    fi
else
    echo "✅ 测试视频已存在"
fi

# 开始RTMP推流
echo "4. 开始RTMP推流..."
echo "推流地址: rtmp://localhost:1936/live/$LATEST_STREAM"
echo "按 Ctrl+C 停止推流"

# 使用循环推流测试视频
ffmpeg -re -stream_loop -1 -i "$TEST_VIDEO" -c:v libx264 -preset ultrafast -c:a aac -f flv "rtmp://localhost:1936/live/$LATEST_STREAM"

echo ""
echo "推流已停止"
