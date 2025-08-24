#!/bin/bash

echo "=== 🎥 直播页面快速测试 ==="
echo ""

# 检查服务器状态
echo "📡 检查服务器状态..."
if lsof -i :8085 > /dev/null 2>&1; then
    echo "✅ 直播API服务器: 运行中 (端口8085)"
else
    echo "❌ 直播API服务器: 未运行"
    exit 1
fi

if lsof -i :1936 > /dev/null 2>&1; then
    echo "✅ RTMP服务器: 运行中 (端口1936)"
else
    echo "❌ RTMP服务器: 未运行"
    exit 1
fi

if lsof -i :8088 > /dev/null 2>&1; then
    echo "✅ HLS服务器: 运行中 (端口8088)"
else
    echo "❌ HLS服务器: 未运行"
    exit 1
fi

echo ""

# 获取用户Token
echo "🔐 获取用户Token..."
TOKEN=$(curl -s -X POST http://localhost:8082/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"loginType":"phone","account":"08012341234","password":"liuzeyi1999"}' \
  | jq -r '.data.token')

if [ -z "$TOKEN" ] || [ "$TOKEN" = "null" ]; then
    echo "❌ 获取Token失败"
    exit 1
fi
echo "✅ Token获取成功"

# 创建测试流
echo ""
echo "📺 创建测试直播流..."
STREAM_RESPONSE=$(curl -s -X POST http://localhost:8085/api/v1/live/streams \
  -H "Authorization: $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "页面测试直播",
    "description": "测试直播页面功能"
  }')

STREAM_ID=$(echo "$STREAM_RESPONSE" | jq -r '.id')
STREAM_KEY=$(echo "$STREAM_RESPONSE" | jq -r '.stream_key')

if [ -z "$STREAM_ID" ] || [ "$STREAM_ID" = "null" ]; then
    echo "❌ 创建直播流失败"
    echo "$STREAM_RESPONSE"
    exit 1
fi

echo "✅ 直播流创建成功"
echo "   流ID: $STREAM_ID"
echo "   流密钥: $STREAM_KEY"

# 开始直播
echo ""
echo "🎬 开始直播..."
START_RESPONSE=$(curl -s -X POST "http://localhost:8085/api/v1/live/streams/$STREAM_ID/start" \
  -H "Authorization: $TOKEN")

if echo "$START_RESPONSE" | grep -q "success"; then
    echo "✅ 直播开始成功"
else
    echo "⚠️  直播开始响应: $START_RESPONSE"
fi

echo ""
echo "🌐 测试页面地址:"
echo ""
echo "📹 推流页面:"
echo "   http://localhost:8085/static/simple-broadcaster.html"
echo ""
echo "👀 观看页面:"
echo "   http://localhost:8085/static/simple-viewer.html"
echo ""
echo "📡 推流信息:"
echo "   RTMP推流地址: rtmp://localhost:1936/live/$STREAM_KEY"
echo "   HLS播放地址: http://localhost:8088/live/$STREAM_KEY/index.m3u8"
echo ""
echo "🎯 测试步骤:"
echo "1. 打开推流页面，开启摄像头"
echo "2. 使用OBS Studio推流到RTMP地址"
echo "3. 打开观看页面，测试HLS播放"
echo ""
echo "💡 快速测试命令:"
echo "   # 使用FFmpeg推流测试"
echo "   ffmpeg -f lavfi -i testsrc=duration=60:size=640x480:rate=30 \\"
echo "          -f lavfi -i sine=frequency=1000:duration=60 \\"
echo "          -c:v libx264 -preset ultrafast -tune zerolatency \\"
echo "          -c:a aac -b:v 500k -b:a 128k \\"
echo "          -f flv rtmp://localhost:1936/live/$STREAM_KEY"
echo ""
echo "=== 🎉 直播页面测试准备完成 ==="
