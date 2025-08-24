#!/bin/bash

echo "=== 测试主播注册功能 ==="

# 获取用户token（普通用户）
echo "获取普通用户token..."
USER_LOGIN_RESPONSE=$(curl -s -X POST "http://localhost:8082/api/v1/login" \
  -H "Content-Type: application/json" \
  -d '{
    "loginType": "phone",
    "account": "08012345678",
    "password": "test123456"
  }')

USER_TOKEN=$(echo "$USER_LOGIN_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
echo "用户Token: $USER_TOKEN"

# 测试普通用户注册主播
echo ""
echo "测试普通用户注册主播..."
curl -s -X POST "http://localhost:8085/api/v1/live/streamers/register" \
  -H "Authorization: $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "测试主播",
    "description": "这是一个测试主播账号",
    "category": "娱乐",
    "tags": "测试,娱乐"
  }'

echo ""
echo ""

# 测试普通用户创建直播流
echo "测试普通用户创建直播流..."
curl -s -X POST "http://localhost:8085/api/v1/live/streams" \
  -H "Authorization: $USER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "普通用户直播",
    "description": "这是普通用户的直播",
    "category": "娱乐"
  }'

echo ""
echo ""

# 测试获取我的直播流
echo "测试获取我的直播流..."
curl -s -X GET "http://localhost:8085/api/v1/live/streams/my" \
  -H "Authorization: $USER_TOKEN" \
  -H "Content-Type: application/json"

echo ""
echo "=== 测试完成 ==="
