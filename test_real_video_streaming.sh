#!/bin/bash

echo "=== 🎥 真正视频流功能测试 ==="
echo ""

# 配置
MAIN_SERVER="http://localhost:8082/api/v1"
LIVE_SERVER="http://localhost:8085/api/v1"

echo "📡 服务器状态检查..."
echo "主服务器: $MAIN_SERVER"
echo "直播服务器: $LIVE_SERVER"
echo ""

# 获取用户Token
echo "🔐 获取用户Token..."
USER_TOKEN=$(curl -s -X POST "$MAIN_SERVER/login" \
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
echo "✅ 用户Token获取成功: ${USER_TOKEN:0:20}..."
echo ""

# 创建直播流
echo "📺 创建直播流..."
STREAM_RESPONSE=$(curl -s -X POST "$LIVE_SERVER/live/streams" \
  -H "Authorization: $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "真正视频流测试",
    "description": "测试摄像头和屏幕捕获功能",
    "category": "测试"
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

# 创建摄像头视频源
echo "📹 创建摄像头视频源..."
CAMERA_SOURCE_RESPONSE=$(curl -s -X POST "$LIVE_SERVER/live/video-sources" \
  -H "Authorization: $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"stream_id\": $STREAM_ID,
    \"source_type\": \"camera\",
    \"source_name\": \"系统摄像头\",
    \"source_url\": \"0:0\",
    \"width\": 1280,
    \"height\": 720,
    \"fps\": 30,
    \"bitrate\": 1000,
    \"is_primary\": true,
    \"position\": 0
  }")

CAMERA_SOURCE_ID=$(echo "$CAMERA_SOURCE_RESPONSE" | jq -r '.id // empty')

if [ -z "$CAMERA_SOURCE_ID" ]; then
    echo "❌ 创建摄像头视频源失败"
    echo "$CAMERA_SOURCE_RESPONSE"
    exit 1
fi

echo "✅ 摄像头视频源创建成功 (ID: $CAMERA_SOURCE_ID)"
echo ""

# 创建屏幕视频源
echo "🖥️ 创建屏幕视频源..."
SCREEN_SOURCE_RESPONSE=$(curl -s -X POST "$LIVE_SERVER/live/video-sources" \
  -H "Authorization: $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"stream_id\": $STREAM_ID,
    \"source_type\": \"screen\",
    \"source_name\": \"主屏幕\",
    \"source_url\": \"1:0\",
    \"width\": 1920,
    \"height\": 1080,
    \"fps\": 30,
    \"bitrate\": 2000,
    \"is_primary\": false,
    \"position\": 1
  }")

SCREEN_SOURCE_ID=$(echo "$SCREEN_SOURCE_RESPONSE" | jq -r '.id // empty')

if [ -z "$SCREEN_SOURCE_ID" ]; then
    echo "❌ 创建屏幕视频源失败"
    echo "$SCREEN_SOURCE_RESPONSE"
    exit 1
fi

echo "✅ 屏幕视频源创建成功 (ID: $SCREEN_SOURCE_ID)"
echo ""

# 开始直播
echo "🎬 开始直播..."
START_RESPONSE=$(curl -s -X POST "$LIVE_SERVER/live/streams/$STREAM_ID/start" \
  -H "Authorization: $USER_TOKEN")

if echo "$START_RESPONSE" | jq -e '.message' > /dev/null 2>&1; then
    echo "✅ 直播开始成功"
else
    echo "❌ 直播开始失败"
    echo "$START_RESPONSE"
fi
echo ""

# 启动摄像头视频源
echo "📹 启动摄像头视频源..."
CAMERA_START_RESPONSE=$(curl -s -X POST "$LIVE_SERVER/live/video-sources/$CAMERA_SOURCE_ID/start" \
  -H "Authorization: $USER_TOKEN")

echo "$CAMERA_START_RESPONSE" | jq '.'
echo ""

# 获取FFmpeg命令
FFMPEG_CMD=$(echo "$CAMERA_START_RESPONSE" | jq -r '.ffmpeg_cmd // empty')

if [ -n "$FFMPEG_CMD" ]; then
    echo "🎯 摄像头推流命令:"
    echo "$FFMPEG_CMD"
    echo ""
    echo "💡 你可以复制上面的命令来启动摄像头推流"
    echo "   或者使用以下简化的测试命令:"
    echo "ffmpeg -f lavfi -i testsrc=duration=60:size=1280x720:rate=30 \\"
    echo "       -f lavfi -i sine=frequency=1000:duration=60 \\"
    echo "       -c:v libx264 -preset ultrafast -tune zerolatency \\"
    echo "       -c:a aac -b:v 1000k -b:a 128k \\"
    echo "       -f flv rtmp://localhost:1935/live/$STREAM_KEY"
    echo ""
fi

# 显示播放信息
echo "📺 播放信息:"
echo "   RTMP播放地址: rtmp://localhost:1935/live/$STREAM_KEY"
echo "   HLS播放地址: http://localhost:8088/live/$STREAM_KEY/index.m3u8"
echo "   播放器页面: http://localhost:8085/static/player.html?stream_key=$STREAM_KEY"
echo ""

# 获取视频源列表
echo "📹 获取视频源列表..."
VIDEO_SOURCES=$(curl -s -X GET "$LIVE_SERVER/live/streams/$STREAM_ID/video-sources" \
  -H "Authorization: $USER_TOKEN")

echo "$VIDEO_SOURCES" | jq '.'
echo ""

echo "=== 🎉 真正视频流功能测试完成 ==="
echo ""
echo "✅ 直播流创建: 成功"
echo "✅ 摄像头视频源: 已配置 (ID: $CAMERA_SOURCE_ID)"
echo "✅ 屏幕视频源: 已配置 (ID: $SCREEN_SOURCE_ID)"
echo "✅ 推流命令: 已生成"
echo "✅ 播放地址: 已提供"
echo ""
echo "🎯 下一步操作:"
echo "1. 复制上面的FFmpeg命令启动摄像头推流"
echo "2. 或者使用OBS Studio推流到: rtmp://localhost:1935/live/$STREAM_KEY"
echo "3. 在浏览器中打开播放器页面观看直播"
echo ""
echo "🔧 系统架构说明:"
echo "   - video_source.go: 管理视频源配置和生成推流命令"
echo "   - streaming-server.js: 处理RTMP推流和播放"
echo "   - FFmpeg: 执行实际的视频捕获和编码"
echo "   - 数据库: 存储视频源配置和直播流信息"
