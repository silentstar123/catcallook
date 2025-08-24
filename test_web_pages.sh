#!/bin/bash

echo "=== 🌐 网页直播功能演示 ==="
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
USER_TOKEN=$(curl -s -X POST "http://localhost:8082/api/v1/login" \
  -H "Content-Type: application/json" \
  -d '{
    "loginType": "phone",
    "account": "08012341234",
    "password": "liuzeyi1999"
  }' | jq -r '.data.token // empty')

if [ -z "$USER_TOKEN" ]; then
    echo "❌ 获取用户Token失败"
    exit 1
fi
echo "✅ 用户Token获取成功"
echo ""

# 创建直播流
echo "📺 创建直播流..."
STREAM_RESPONSE=$(curl -s -X POST "http://localhost:8085/api/v1/live/streams" \
  -H "Authorization: $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "网页直播演示",
    "description": "演示网页直播功能",
    "category": "演示"
  }')

STREAM_ID=$(echo "$STREAM_RESPONSE" | jq -r '.id // empty')
STREAM_KEY=$(echo "$STREAM_RESPONSE" | jq -r '.stream_key // empty')

if [ -z "$STREAM_ID" ] || [ -z "$STREAM_KEY" ]; then
    echo "❌ 创建直播流失败"
    echo "$STREAM_RESPONSE"
    exit 1
fi

echo "✅ 直播流创建成功"
echo "   流ID: $STREAM_ID"
echo "   流密钥: $STREAM_KEY"
echo ""

# 开始直播
echo "🎬 开始直播..."
START_RESPONSE=$(curl -s -X POST "http://localhost:8085/api/v1/live/streams/$STREAM_ID/start" \
  -H "Authorization: $USER_TOKEN")

if echo "$START_RESPONSE" | jq -e '.message' > /dev/null 2>&1; then
    echo "✅ 直播开始成功！"
else
    echo "❌ 直播开始失败"
    echo "$START_RESPONSE"
    exit 1
fi

echo ""

# 显示网页地址
echo "🌐 网页直播地址:"
echo ""
echo "📹 主播推流页面:"
echo "   http://localhost:8085/static/broadcaster.html"
echo ""
echo "👀 观众观看页面:"
echo "   http://localhost:8085/static/viewer.html?stream_key=$STREAM_KEY"
echo ""

# 显示推流信息
echo "📡 推流信息:"
echo "   RTMP推流地址: rtmp://localhost:1935/live/$STREAM_KEY"
echo "   HLS播放地址: http://localhost:8088/live/$STREAM_KEY/index.m3u8"
echo ""

# 显示使用说明
echo "📖 使用说明:"
echo ""
echo "1. 主播端操作:"
echo "   - 打开主播推流页面"
echo "   - 点击'开启摄像头'或'屏幕共享'"
echo "   - 点击'开始推流'"
echo "   - 使用OBS Studio推流到上述RTMP地址"
echo ""
echo "2. 观众端操作:"
echo "   - 打开观众观看页面"
echo "   - 等待直播加载"
echo "   - 使用播放控制按钮"
echo "   - 参与实时聊天"
echo ""

# 显示功能特性
echo "✨ 功能特性:"
echo "   ✅ 摄像头和屏幕共享推流"
echo "   ✅ 实时音频传输"
echo "   ✅ HLS自适应播放"
echo "   ✅ 多画质选择"
echo "   ✅ 实时聊天功能"
echo "   ✅ 全屏播放支持"
echo "   ✅ 播放控制（播放/暂停/静音）"
echo "   ✅ 直播状态显示"
echo "   ✅ 观看人数统计"
echo "   ✅ 直播时长计时"
echo ""

# 显示技术架构
echo "🔧 技术架构:"
echo "   - 前端: HTML5 + CSS3 + JavaScript"
echo "   - 视频播放: HLS.js (支持HLS协议)"
echo "   - 推流: WebRTC (摄像头/屏幕捕获)"
echo "   - 流媒体: Node-Media-Server"
echo "   - 协议: RTMP (推流) + HLS (播放)"
echo "   - 音频: 支持麦克风和系统音频"
echo ""

# 测试FFmpeg推流
echo "🎬 测试FFmpeg推流:"
echo "   运行以下命令开始测试推流:"
echo ""
echo "ffmpeg -f lavfi -i testsrc=duration=60:size=1280x720:rate=30 \\"
echo "       -f lavfi -i sine=frequency=1000:duration=60 \\"
echo "       -c:v libx264 -preset ultrafast -tune zerolatency \\"
echo "       -c:a aac -b:v 1000k -b:a 128k \\"
echo "       -f flv rtmp://localhost:1935/live/$STREAM_KEY"
echo ""

echo "=== 🎉 网页直播功能演示准备完成 ==="
echo ""
echo "🎯 下一步操作:"
echo "1. 在浏览器中打开主播推流页面"
echo "2. 在另一个浏览器中打开观众观看页面"
echo "3. 使用FFmpeg或OBS Studio开始推流"
echo "4. 在观众页面观看直播"
echo ""
echo "💡 提示:"
echo "   - 确保浏览器允许摄像头和麦克风权限"
echo "   - 如果HLS播放失败，请检查流媒体服务器状态"
echo "   - 聊天功能目前是模拟的，实际需要WebSocket支持"
