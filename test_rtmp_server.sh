#!/bin/bash

# RTMP服务器测试脚本
echo "🎥 测试RTMP服务器功能"

# 检查FFmpeg是否安装
if ! command -v ffmpeg &> /dev/null; then
    echo "❌ FFmpeg未安装，请先安装FFmpeg"
    echo "macOS: brew install ffmpeg"
    echo "Ubuntu: sudo apt install ffmpeg"
    exit 1
fi

# 检查服务器是否运行
echo "🔍 检查服务器状态..."
curl -s http://localhost:8085/health || {
    echo "❌ 服务器未运行，请先启动服务器"
    echo "运行: go run main.go"
    exit 1
}

echo "✅ 服务器运行正常"

# 测试创建流
echo "📡 测试创建流..."
STREAM_ID="test_stream_$(date +%s)"
STREAM_KEY="test_key_$(date +%s)"

CREATE_RESPONSE=$(curl -s -X POST http://localhost:8085/api/v1/rtmp/streams \
  -H "Content-Type: application/json" \
  -d "{
    \"stream_id\": \"$STREAM_ID\",
    \"stream_key\": \"$STREAM_KEY\",
    \"title\": \"测试直播流\",
    \"user_id\": 1
  }")

echo "创建流响应: $CREATE_RESPONSE"

# 测试获取流信息
echo "📊 测试获取流信息..."
curl -s http://localhost:8085/api/v1/rtmp/streams/$STREAM_ID | jq '.'

# 测试获取所有流
echo "📋 测试获取所有流..."
curl -s http://localhost:8085/api/v1/rtmp/streams | jq '.'

# 测试获取活跃流
echo "🔥 测试获取活跃流..."
curl -s http://localhost:8085/api/v1/rtmp/streams/active | jq '.'

# 测试获取流URL
echo "🔗 测试获取流URL..."
curl -s http://localhost:8085/api/v1/rtmp/streams/$STREAM_ID/urls | jq '.'

# 测试开始流
echo "▶️ 测试开始流..."
curl -s -X POST http://localhost:8085/api/v1/rtmp/streams/$STREAM_ID/start | jq '.'

# 等待一下让流启动
sleep 2

# 测试更新观众数量
echo "👥 测试更新观众数量..."
curl -s -X PUT "http://localhost:8085/api/v1/rtmp/streams/$STREAM_ID/viewers?count=5" | jq '.'

# 测试获取统计信息
echo "📈 测试获取统计信息..."
curl -s http://localhost:8085/api/v1/rtmp/stats | jq '.'

# 测试停止流
echo "⏹️ 测试停止流..."
curl -s -X POST http://localhost:8085/api/v1/rtmp/streams/$STREAM_ID/stop | jq '.'

# 等待一下让流停止
sleep 2

# 测试删除流
echo "🗑️ 测试删除流..."
curl -s -X DELETE http://localhost:8085/api/v1/rtmp/streams/$STREAM_ID | jq '.'

echo "✅ RTMP服务器功能测试完成"

# 测试RTMP推流（需要OBS或其他RTMP客户端）
echo ""
echo "🎬 RTMP推流测试说明："
echo "1. 使用OBS Studio或其他RTMP客户端"
echo "2. 推流地址: rtmp://localhost:1935/live"
echo "3. 流密钥: $STREAM_KEY"
echo "4. 播放地址: http://localhost:8088/live/$STREAM_KEY/playlist.m3u8"

echo ""
echo "📱 测试播放页面："
echo "http://localhost:8085/static/player.html"

echo ""
echo "🔧 管理API："
echo "- 创建流: POST http://localhost:8085/api/v1/rtmp/streams"
echo "- 开始流: POST http://localhost:8085/api/v1/rtmp/streams/{stream_id}/start"
echo "- 停止流: POST http://localhost:8085/api/v1/rtmp/streams/{stream_id}/stop"
echo "- 获取流: GET http://localhost:8085/api/v1/rtmp/streams/{stream_id}"
echo "- 删除流: DELETE http://localhost:8085/api/v1/rtmp/streams/{stream_id}"
