#!/bin/bash

echo "🎥 测试HLS文件访问..."
echo "=================================="

# 检查HLS服务器端口
echo "1. 检查HLS服务器端口8088..."
if nc -z localhost 8088 2>/dev/null; then
    echo "✅ 端口8088可访问"
else
    echo "❌ 端口8088不可访问"
fi

# 检查存储目录中的HLS文件
echo "2. 检查HLS文件..."
LIVE_DIRS=$(find ./storage/live -type d -name "*" 2>/dev/null)
if [ -n "$LIVE_DIRS" ]; then
    echo "找到直播目录:"
    for dir in $LIVE_DIRS; do
        if [ -f "$dir/index.m3u8" ]; then
            echo "✅ $dir/index.m3u8 存在"
            # 测试文件内容
            echo "  文件内容:"
            head -3 "$dir/index.m3u8"
        elif [ -f "$dir/playlist.m3u8" ]; then
            echo "✅ $dir/playlist.m3u8 存在"
            echo "  文件内容:"
            head -3 "$dir/playlist.m3u8"
        else
            echo "⚠️  $dir 中没有m3u8文件"
        fi
    done
else
    echo "❌ 没有找到直播目录"
fi

# 测试HLS文件通过HTTP访问
echo "3. 测试HLS文件HTTP访问..."
for dir in $LIVE_DIRS; do
    if [ -f "$dir/index.m3u8" ]; then
        stream_key=$(basename "$dir")
        echo "测试流: $stream_key"
        
        # 尝试通过HTTP访问
        if curl -s "http://localhost:8088/live/$stream_key/index.m3u8" > /dev/null 2>&1; then
            echo "✅ HTTP访问成功: http://localhost:8088/live/$stream_key/index.m3u8"
            echo "   文件内容:"
            curl -s "http://localhost:8088/live/$stream_key/index.m3u8" | head -5
        else
            echo "❌ HTTP访问失败: http://localhost:8088/live/$stream_key/index.m3u8"
        fi
        echo ""
    fi
done

# 检查FFmpeg进程
echo "4. 检查FFmpeg进程..."
FFMPEG_PROCESSES=$(ps aux | grep ffmpeg | grep -v grep)
if [ -n "$FFMPEG_PROCESSES" ]; then
    echo "找到FFmpeg进程:"
    echo "$FFMPEG_PROCESSES"
else
    echo "❌ 没有找到FFmpeg进程"
fi

echo ""
echo "=================================="
echo "🎯 测试完成！"
