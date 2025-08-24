#!/bin/bash

# 直播播放功能测试脚本
# 测试直播推流和播放的完整流程

echo "🎥 开始测试直播播放功能..."
echo "=================================="

# 检查服务器是否运行
echo "1. 检查服务器状态..."
if curl -s http://localhost:8085/health > /dev/null; then
    echo "✅ 主服务器运行正常 (端口 8085)"
else
    echo "❌ 主服务器未运行或无法访问"
    exit 1
fi

# 检查HLS服务器
echo "2. 检查HLS服务器..."
if curl -s http://localhost:8088/ > /dev/null 2>&1; then
    echo "✅ HLS服务器运行正常 (端口 8088)"
else
    echo "⚠️  HLS服务器可能未运行 (端口 8088)"
fi

# 检查RTMP服务器
echo "3. 检查RTMP服务器..."
if nc -z localhost 1936 2>/dev/null; then
    echo "✅ RTMP服务器运行正常 (端口 1936)"
else
    echo "⚠️  RTMP服务器可能未运行 (端口 1936)"
fi

# 测试获取直播流列表
echo "4. 测试获取直播流列表..."
STREAMS_RESPONSE=$(curl -s http://localhost:8085/api/v1/live/streams)
if [ $? -eq 0 ]; then
    echo "✅ API调用成功"
    echo "响应内容: $STREAMS_RESPONSE"
else
    echo "❌ API调用失败"
fi

# 检查存储目录
echo "5. 检查存储目录..."
if [ -d "./storage/live" ]; then
    echo "✅ 存储目录存在: ./storage/live"
    echo "目录内容:"
    ls -la ./storage/live/
else
    echo "❌ 存储目录不存在: ./storage/live"
    echo "创建存储目录..."
    mkdir -p ./storage/live
fi

# 检查FFmpeg是否可用
echo "6. 检查FFmpeg..."
if command -v ffmpeg >/dev/null 2>&1; then
    echo "✅ FFmpeg可用: $(ffmpeg -version | head -n1)"
else
    echo "❌ FFmpeg不可用，请安装FFmpeg"
    echo "macOS: brew install ffmpeg"
    echo "Ubuntu: sudo apt install ffmpeg"
fi

# 测试静态文件访问
echo "7. 测试静态文件访问..."
if curl -s http://localhost:8085/static/minimal-player.html > /dev/null; then
    echo "✅ 播放器页面可访问"
else
    echo "❌ 播放器页面无法访问"
fi

# 测试HLS文件访问（如果有的话）
echo "8. 测试HLS文件访问..."
LIVE_DIRS=$(find ./storage/live -type d -name "*" 2>/dev/null | head -5)
if [ -n "$LIVE_DIRS" ]; then
    echo "找到直播目录:"
    for dir in $LIVE_DIRS; do
        if [ -f "$dir/index.m3u8" ]; then
            echo "✅ $dir/index.m3u8 存在"
            # 测试HLS文件内容
            echo "HLS文件内容预览:"
            head -5 "$dir/index.m3u8"
        else
            echo "⚠️  $dir/index.m3u8 不存在"
        fi
    done
else
    echo "⚠️  没有找到直播目录"
fi

echo ""
echo "=================================="
echo "🎯 测试完成！"
echo ""
echo "📋 使用说明:"
echo "1. 打开 http://localhost:8085/static/simple-broadcaster.html 开始推流"
echo "2. 打开 http://localhost:8085/static/minimal-player.html 观看直播"
echo "3. 确保FFmpeg已安装并可用"
echo "4. 检查防火墙设置，确保端口 1936, 8085, 8088 可访问"
echo ""
echo "🔧 故障排除:"
echo "- 如果HLS无法播放，检查FFmpeg是否正常运行"
echo "- 如果RTMP推流失败，检查端口1936是否被占用"
echo "- 如果API调用失败，检查主服务器是否正常运行"
