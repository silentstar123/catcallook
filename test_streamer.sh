#!/bin/bash

echo "=== 测试主播功能 ==="

# 获取商家token
echo "获取商家token..."
SHOP_LOGIN_RESPONSE=$(curl -s -X POST "http://localhost:8082/api/v1/login" \
  -H "Content-Type: application/json" \
  -d '{
    "loginType": "phone",
    "account": "08012341234",
    "password": "liuzeyi1999"
  }')

SHOP_TOKEN=$(echo "$SHOP_LOGIN_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
echo "商家Token: $SHOP_TOKEN"

# 添加主播账号
echo ""
echo "添加主播账号..."
psql -h localhost -U catcal -d catcal -c "
INSERT INTO streamers (user_id, account, title, description, category, status, created_at, updated_at) 
VALUES (1000000017, '1000000017', '猫乐の宿1', '欢迎来到猫乐の宿直播间', '宠物', 1, NOW(), NOW())
ON CONFLICT (user_id) DO UPDATE SET 
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  category = EXCLUDED.category,
  status = EXCLUDED.status,
  updated_at = NOW();
"

# 测试创建直播流
echo ""
echo "测试创建直播流..."
curl -s -X POST "http://localhost:8085/api/v1/live/streams" \
  -H "Authorization: $SHOP_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "猫咪日常直播",
    "description": "今天和大家一起看看可爱的小猫咪",
    "category": "宠物"
  }'

echo ""
echo "=== 测试完成 ==="
