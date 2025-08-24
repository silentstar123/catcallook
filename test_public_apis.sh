#!/bin/bash

echo "=== 测试公开API（无需认证） ==="
echo ""

# 测试健康检查
echo "1. 测试健康检查..."
curl -s "http://localhost:8085/health"
echo ""
echo ""

# 测试获取直播流列表（无需认证）
echo "2. 测试获取直播流列表（无需认证）..."
curl -s "http://localhost:8085/api/v1/live/streams"
echo ""
echo ""

# 测试获取直播流详情（无需认证）
echo "3. 测试获取直播流详情（无需认证）..."
curl -s "http://localhost:8085/api/v1/live/streams/1"
echo ""
echo ""

# 测试获取直播流详情（无需认证）
echo "4. 测试获取直播流详情（无需认证）..."
curl -s "http://localhost:8085/api/v1/live/streams/2"
echo ""
echo ""

echo "=== 公开API测试完成 ==="
echo ""
echo "✅ 如果上述API都返回数据而不是认证错误，说明修复成功！"
echo "❌ 如果返回认证错误，说明还需要进一步修复"
