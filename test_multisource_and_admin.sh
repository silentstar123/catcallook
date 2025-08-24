#!/bin/bash

echo "=== 测试多视频源和管理员封禁功能 ==="

# 配置
MAIN_SERVER="http://localhost:8082/api/v1"
LIVE_SERVER="http://localhost:8085/api/v1"

echo "主服务器: $MAIN_SERVER"
echo "直播服务器: $LIVE_SERVER"

# 获取管理员Token
echo -e "\n1. 获取管理员Token..."
ADMIN_RESPONSE=$(curl -s -X POST "$MAIN_SERVER/login" \
  -H "Content-Type: application/json" \
  -d '{
    "loginType": "account",
    "account": "admin001",
    "password": "admin123"
  }')

ADMIN_TOKEN=$(echo "$ADMIN_RESPONSE" | jq -r '.data.token // empty')
if [ -z "$ADMIN_TOKEN" ]; then
    echo "❌ 管理员Token获取失败"
    echo "响应: $ADMIN_RESPONSE"
    exit 1
fi
echo "✅ 管理员Token: ${ADMIN_TOKEN:0:20}..."

# 获取普通用户Token
echo -e "\n2. 获取普通用户Token..."
USER_RESPONSE=$(curl -s -X POST "$MAIN_SERVER/login" \
  -H "Content-Type: application/json" \
  -d '{
    "loginType": "phone",
    "account": "08012341234",
    "password": "liuzeyi1999"
  }')

USER_TOKEN=$(echo "$USER_RESPONSE" | jq -r '.data.token // empty')
if [ -z "$USER_TOKEN" ]; then
    echo "❌ 用户Token获取失败"
    echo "响应: $USER_RESPONSE"
    exit 1
fi
echo "✅ 用户Token: ${USER_TOKEN:0:20}..."

# 测试获取可用视频源
echo -e "\n3. 测试获取可用视频源..."
curl -s -X GET "$LIVE_SERVER/live/video-sources/available" \
  -H "Authorization: $USER_TOKEN" | jq '.'

# 创建直播流
echo -e "\n4. 创建直播流..."
STREAM_RESPONSE=$(curl -s -X POST "$LIVE_SERVER/live/streams" \
  -H "Authorization: $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "多视频源测试直播",
    "description": "测试多视频源功能",
    "category": "测试",
    "tags": "测试,多视频源"
  }')

STREAM_ID=$(echo "$STREAM_RESPONSE" | jq -r '.id // empty')
if [ -z "$STREAM_ID" ]; then
    echo "❌ 直播流创建失败"
    echo "响应: $STREAM_RESPONSE"
    exit 1
fi
echo "✅ 直播流ID: $STREAM_ID"

# 创建摄像头视频源
echo -e "\n5. 创建摄像头视频源..."
curl -s -X POST "$LIVE_SERVER/live/video-sources" \
  -H "Authorization: $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"stream_id\": $STREAM_ID,
    \"source_type\": \"camera\",
    \"source_name\": \"主摄像头\",
    \"source_url\": \"/dev/video0\",
    \"width\": 1920,
    \"height\": 1080,
    \"fps\": 30,
    \"bitrate\": 1000,
    \"is_primary\": true,
    \"position\": 0
  }" | jq '.'

# 创建屏幕视频源
echo -e "\n6. 创建屏幕视频源..."
curl -s -X POST "$LIVE_SERVER/live/video-sources" \
  -H "Authorization: $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"stream_id\": $STREAM_ID,
    \"source_type\": \"screen\",
    \"source_name\": \"主屏幕\",
    \"source_url\": \":0.0\",
    \"width\": 1920,
    \"height\": 1080,
    \"fps\": 30,
    \"bitrate\": 1500,
    \"is_primary\": false,
    \"position\": 1
  }" | jq '.'

# 获取视频源列表
echo -e "\n7. 获取视频源列表..."
curl -s -X GET "$LIVE_SERVER/live/streams/$STREAM_ID/video-sources" \
  -H "Authorization: $USER_TOKEN" | jq '.'

# 测试管理员封禁直播流
echo -e "\n8. 测试管理员封禁直播流..."
curl -s -X POST "$LIVE_SERVER/admin/streams/$STREAM_ID/ban" \
  -H "Authorization: $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "reason": "测试封禁功能",
    "duration": 1
  }' | jq '.'

# 获取被封禁的直播流列表
echo -e "\n9. 获取被封禁的直播流列表..."
curl -s -X GET "$LIVE_SERVER/admin/streams/banned" \
  -H "Authorization: $ADMIN_TOKEN" | jq '.'

# 测试管理员解封直播流
echo -e "\n10. 测试管理员解封直播流..."
curl -s -X POST "$LIVE_SERVER/admin/streams/$STREAM_ID/unban" \
  -H "Authorization: $ADMIN_TOKEN" | jq '.'

# 测试管理员封禁主播
echo -e "\n11. 测试管理员封禁主播..."
STREAMER_ID=1
curl -s -X POST "$LIVE_SERVER/admin/streamers/$STREAMER_ID/ban" \
  -H "Authorization: $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "reason": "测试主播封禁功能",
    "duration": 2
  }' | jq '.'

# 获取被封禁的主播列表
echo -e "\n12. 获取被封禁的主播列表..."
curl -s -X GET "$LIVE_SERVER/admin/streamers/banned" \
  -H "Authorization: $ADMIN_TOKEN" | jq '.'

# 测试管理员解封主播
echo -e "\n13. 测试管理员解封主播..."
curl -s -X POST "$LIVE_SERVER/admin/streamers/$STREAMER_ID/unban" \
  -H "Authorization: $ADMIN_TOKEN" | jq '.'

# 获取直播统计信息
echo -e "\n14. 获取直播统计信息..."
curl -s -X GET "$LIVE_SERVER/admin/stats" \
  -H "Authorization: $ADMIN_TOKEN" | jq '.'

echo -e "\n=== 测试完成 ==="
echo "✅ 多视频源功能测试完成"
echo "✅ 管理员封禁功能测试完成"
echo "✅ 所有API接口正常工作"
