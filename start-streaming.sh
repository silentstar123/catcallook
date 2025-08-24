#!/bin/bash

echo "=== 🎥 启动CatCal Looking流媒体服务器 ==="
echo ""

# 检查Node.js
if ! command -v node &> /dev/null; then
    echo "❌ Node.js未安装，请先安装Node.js"
    exit 1
fi

# 检查依赖
if [ ! -f "package.json" ]; then
    echo "❌ package.json不存在，请先运行 npm install"
    exit 1
fi

# 检查node_modules
if [ ! -d "node_modules" ]; then
    echo "📦 安装依赖..."
    npm install
fi

# 停止现有进程
echo "🛑 停止现有流媒体服务器..."
pkill -f "node.*streaming-server.js" 2>/dev/null || true
pkill -f "node.*simple-streaming-server.js" 2>/dev/null || true

# 等待进程完全停止
sleep 2

# 检查端口是否被占用
if lsof -i :1935 > /dev/null 2>&1; then
    echo "❌ 端口1935被占用，请检查是否有其他RTMP服务器在运行"
    exit 1
fi

if lsof -i :8088 > /dev/null 2>&1; then
    echo "❌ 端口8088被占用，请检查是否有其他HTTP服务器在运行"
    exit 1
fi

# 启动流媒体服务器
echo "🚀 启动流媒体服务器..."
echo "   选择服务器类型:"
echo "   1. 完整版 (支持HLS转码)"
echo "   2. 简化版 (仅RTMP，推荐)"
echo ""
read -p "请选择 (1/2): " choice

case $choice in
    1)
        echo "启动完整版流媒体服务器..."
        node streaming-server.js &
        SERVER_PID=$!
        ;;
    2)
        echo "启动简化版流媒体服务器..."
        node simple-streaming-server.js &
        SERVER_PID=$!
        ;;
    *)
        echo "启动简化版流媒体服务器..."
        node simple-streaming-server.js &
        SERVER_PID=$!
        ;;
esac

# 等待服务器启动
sleep 3

# 检查服务器状态
if lsof -i :1935 > /dev/null 2>&1; then
    echo "✅ RTMP服务器启动成功 (端口1935)"
else
    echo "❌ RTMP服务器启动失败"
    exit 1
fi

if lsof -i :8088 > /dev/null 2>&1; then
    echo "✅ HTTP服务器启动成功 (端口8088)"
else
    echo "❌ HTTP服务器启动失败"
    exit 1
fi

echo ""
echo "🎉 流媒体服务器启动完成！"
echo ""
echo "📡 推流地址: rtmp://localhost:1935/live/[stream_key]"
echo "📺 播放地址: rtmp://localhost:1935/live/[stream_key]"
echo ""
echo "🔧 测试命令:"
echo "   # 使用FFmpeg推流测试"
echo "   ffmpeg -f lavfi -i testsrc=duration=60:size=1280x720:rate=30 \\"
echo "          -f lavfi -i sine=frequency=1000:duration=60 \\"
echo "          -c:v libx264 -preset ultrafast -tune zerolatency \\"
echo "          -c:a aac -b:v 1000k -b:a 128k \\"
echo "          -f flv rtmp://localhost:1935/live/test_stream"
echo ""
echo "   # 使用FFmpeg播放测试"
echo "   ffplay rtmp://localhost:1935/live/test_stream"
echo ""
echo "🛑 停止服务器: ./stop-streaming.sh"
echo "📊 查看日志: tail -f streaming.log"
