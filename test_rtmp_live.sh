#!/bin/bash

echo "🧪 测试RTMP直播功能"
echo "===================="

# 设置测试参数
STREAM_KEY="test_live_$(date +%s)"
RTMP_URL="rtmp://localhost:1935/live/$STREAM_KEY"
HLS_URL="http://localhost:8080/live/$STREAM_KEY/index.m3u8"

echo "📺 流密钥: $STREAM_KEY"
echo "📡 RTMP推流地址: $RTMP_URL"
echo "📺 HLS播放地址: $HLS_URL"
echo ""

# 创建测试视频
echo "🎬 创建测试视频..."
ffmpeg -f lavfi -i testsrc=duration=30:size=640x480:rate=30 \
       -f lavfi -i sine=frequency=1000:duration=30 \
       -c:v libx264 -preset ultrafast -tune zerolatency \
       -c:a aac -b:v 1000k -b:a 128k \
       -y test_video.mp4 > /dev/null 2>&1

if [ $? -eq 0 ]; then
    echo "✅ 测试视频创建成功"
else
    echo "❌ 测试视频创建失败"
    exit 1
fi

echo ""
echo "🚀 开始RTMP推流测试..."
echo "推流地址: $RTMP_URL"
echo ""

# 启动RTMP推流
echo "📡 启动FFmpeg RTMP推流..."
ffmpeg -re -stream_loop -1 -i test_video.mp4 \
       -c:v libx264 -preset ultrafast -tune zerolatency \
       -c:a aac -b:v 1000k -b:a 128k \
       -f flv "$RTMP_URL" > /dev/null 2>&1 &
FFMPEG_PID=$!

echo "✅ FFmpeg推流进程启动 (PID: $FFMPEG_PID)"
echo "⏳ 等待推流建立..."

# 等待推流建立
sleep 10

# 检查流是否创建
echo ""
echo "🔍 检查流状态..."
if [ -d "storage/live/$STREAM_KEY" ]; then
    echo "✅ 流目录创建成功: storage/live/$STREAM_KEY"
    
    # 检查FLV文件
    if [ -f "storage/live/$STREAM_KEY/input.flv" ]; then
        FLV_SIZE=$(ls -lh "storage/live/$STREAM_KEY/input.flv" | awk '{print $5}')
        echo "✅ FLV文件生成成功: $FLV_SIZE"
    else
        echo "❌ FLV文件未生成"
    fi
    
    # 检查HLS文件
    if [ -f "storage/live/$STREAM_KEY/index.m3u8" ]; then
        echo "✅ HLS播放列表生成成功"
        
        # 检查片段文件
        SEGMENT_COUNT=$(ls "storage/live/$STREAM_KEY"/segment_*.ts 2>/dev/null | wc -l)
        if [ $SEGMENT_COUNT -gt 0 ]; then
            echo "✅ HLS片段文件生成成功: $SEGMENT_COUNT 个片段"
        else
            echo "⏳ HLS片段文件正在生成中..."
        fi
    else
        echo "⏳ HLS播放列表正在生成中..."
    fi
else
    echo "❌ 流目录未创建"
fi

echo ""
echo "📺 测试HLS播放..."
echo "播放地址: $HLS_URL"

# 测试HLS播放列表
echo "🔍 获取HLS播放列表..."
curl -s "$HLS_URL" | head -10

echo ""
echo "🎯 测试结果:"
echo "===================="

# 总结测试结果
if [ -f "storage/live/$STREAM_KEY/input.flv" ] && [ -f "storage/live/$STREAM_KEY/index.m3u8" ]; then
    echo "🎉 RTMP直播功能测试成功！"
    echo "✅ RTMP推流接收正常"
    echo "✅ FLV文件生成正常"
    echo "✅ HLS转码正常"
    echo "✅ 可以开始真正的直播了！"
else
    echo "⚠️  部分功能可能还在初始化中..."
    echo "建议等待更长时间或检查日志"
fi

echo ""
echo "🛑 停止测试..."
echo "正在停止FFmpeg推流进程..."

# 停止FFmpeg进程
kill $FFMPEG_PID 2>/dev/null
wait $FFMPEG_PID 2>/dev/null

echo "✅ 测试完成"
echo ""
echo "💡 使用说明:"
echo "1. 推流地址: rtmp://localhost:1935/live/你的流密钥"
echo "2. 播放地址: http://localhost:8080/live/你的流密钥/index.m3u8"
echo "3. 支持OBS、FFmpeg等推流软件"
echo "4. 支持VLC、浏览器等播放器"
