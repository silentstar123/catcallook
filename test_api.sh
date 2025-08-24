#!/bin/bash

# API 测试脚本
BASE_URL="http://localhost:8085/api/v1"
MAIN_SERVER_URL="http://localhost:8082/api/v1"

echo "=== CatCal Looking API 测试 ==="
echo "主服务器: $MAIN_SERVER_URL"
echo "直播服务器: $BASE_URL"
echo ""

# 测试用户登录获取token
echo "=== 测试用户登录 ==="

# 测试普通用户登录
echo "测试普通用户登录 (08012345678)..."
USER_LOGIN_RESPONSE=$(curl -s -X POST "$MAIN_SERVER_URL/login" \
  -H "Content-Type: application/json" \
  -d '{
    "loginType": "phone",
    "account": "08012345678",
    "password": "test123456"
  }')

echo "用户登录响应: $USER_LOGIN_RESPONSE"

# 提取用户token
USER_TOKEN=$(echo "$USER_LOGIN_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
if [ -n "$USER_TOKEN" ]; then
    echo "用户Token: $USER_TOKEN"
    export USER_TOKEN="$USER_TOKEN"
else
    echo "获取用户Token失败"
fi

# 测试商家登录
echo ""
echo "测试商家登录 (08012341234)..."
SHOP_LOGIN_RESPONSE=$(curl -s -X POST "$MAIN_SERVER_URL/login" \
  -H "Content-Type: application/json" \
  -d '{
    "loginType": "phone",
    "account": "08012341234",
    "password": "liuzeyi1999"
  }')

echo "商家登录响应: $SHOP_LOGIN_RESPONSE"

# 提取商家token
SHOP_TOKEN=$(echo "$SHOP_LOGIN_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
if [ -n "$SHOP_TOKEN" ]; then
    echo "商家Token: $SHOP_TOKEN"
    export SHOP_TOKEN="$SHOP_TOKEN"
else
    echo "获取商家Token失败"
fi

echo ""

# 测试直播服务器健康检查
echo "=== 测试直播服务器健康检查 ==="
curl -s "http://localhost:8085/health" || echo "健康检查失败"
echo ""

# 测试获取直播流列表（需要认证）
echo "=== 测试获取直播流列表 ==="
if [ -n "$USER_TOKEN" ]; then
    echo "使用用户Token测试..."
    curl -s -X GET "$BASE_URL/live/streams" \
      -H "Authorization: $USER_TOKEN" \
      -H "Content-Type: application/json" || echo "获取直播流列表失败"
else
    echo "用户Token未获取，跳过测试"
fi
echo ""

# 测试创建直播流（需要认证）
echo "=== 测试创建直播流 ==="
if [ -n "$SHOP_TOKEN" ]; then
    echo "使用商家Token测试..."
    curl -s -X POST "$BASE_URL/live/streams" \
      -H "Authorization: $SHOP_TOKEN" \
      -H "Content-Type: application/json" \
      -d '{
        "title": "测试直播",
        "description": "这是一个测试直播",
        "category": "娱乐"
      }' || echo "创建直播流失败"
else
    echo "商家Token未获取，跳过测试"
fi
echo ""

# 测试获取我的直播流
echo "=== 测试获取我的直播流 ==="
if [ -n "$SHOP_TOKEN" ]; then
    echo "使用商家Token测试..."
    curl -s -X GET "$BASE_URL/live/streams/my" \
      -H "Authorization: $SHOP_TOKEN" \
      -H "Content-Type: application/json" || echo "获取我的直播流失败"
else
    echo "商家Token未获取，跳过测试"
fi
echo ""

# 测试加入直播流
echo "=== 测试加入直播流 ==="
if [ -n "$USER_TOKEN" ]; then
    echo "使用用户Token测试..."
    curl -s -X POST "$BASE_URL/live/streams/1/join" \
      -H "Authorization: $USER_TOKEN" \
      -H "Content-Type: application/json" || echo "加入直播流失败"
else
    echo "用户Token未获取，跳过测试"
fi
echo ""

# 测试WebSocket连接
echo "=== 测试WebSocket连接 ==="
echo "WebSocket URL: ws://localhost:8085/ws"
echo "可以使用浏览器打开 test_websocket.html 进行测试"
echo ""

echo "=== 测试完成 ==="
