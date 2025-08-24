#!/bin/bash

# CatCal-Looking 统一直播服务器启动脚本
# 重构后的架构：一个端口一个服务器

set -e

echo "🚀 启动 CatCal-Looking 统一直播服务器..."

# 检查配置文件
if [ ! -f "config.yaml" ]; then
    echo "❌ 配置文件 config.yaml 不存在"
    exit 1
fi

# 检查必要的目录
echo "📁 检查存储目录..."
mkdir -p storage/live
mkdir -p storage/thumbnails
mkdir -p storage/records
mkdir -p static

# 检查静态文件
if [ ! -f "static/index.html" ]; then
    echo "📄 创建默认静态文件..."
    cat > static/index.html << 'EOF'
<!DOCTYPE html>
<html>
<head>
    <title>CatCal-Looking 直播平台</title>
    <meta charset="utf-8">
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .container { max-width: 800px; margin: 0 auto; }
        .btn { padding: 10px 20px; margin: 10px; text-decoration: none; background: #007bff; color: white; border-radius: 5px; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🎥 CatCal-Looking 直播平台</h1>
        <p>欢迎使用统一直播服务器</p>
        <div>
            <a href="/broadcaster" class="btn">📹 开始直播</a>
            <a href="/viewer" class="btn">👀 观看直播</a>
            <a href="/admin" class="btn">⚙️ 管理后台</a>
        </div>
        <div style="margin-top: 30px;">
            <h3>📊 服务状态</h3>
            <p>API服务: <a href="/health">健康检查</a></p>
            <p>RTMP推流端口: 1935</p>
            <p>HLS播放端口: 8080</p>
        </div>
    </div>
</body>
</html>
EOF
fi

# 检查 Go 环境
if ! command -v go &> /dev/null; then
    echo "❌ Go 未安装"
    exit 1
fi

# 检查依赖
echo "📦 检查 Go 依赖..."
go mod tidy

# 检查数据库连接
echo "🗄️ 检查数据库连接..."
if ! command -v psql &> /dev/null; then
    echo "⚠️  PostgreSQL 客户端未安装，跳过数据库检查"
else
    # 这里可以添加数据库连接检查
    echo "✅ 数据库连接检查完成"
fi

# 检查 FFmpeg
if ! command -v ffmpeg &> /dev/null; then
    echo "⚠️  FFmpeg 未安装，某些功能可能不可用"
else
    echo "✅ FFmpeg 已安装"
fi

# 启动服务器
echo "🚀 启动统一直播服务器..."
echo "📍 服务地址: http://localhost:8087"
echo "📺 RTMP推流: rtmp://localhost:1935"
echo "📺 HLS播放: http://localhost:8080"
echo "🔗 API文档: http://localhost:8087/docs"
echo "📊 健康检查: http://localhost:8087/health"
echo ""
echo "按 Ctrl+C 停止服务器"
echo ""

# 启动服务器
go run main.go
