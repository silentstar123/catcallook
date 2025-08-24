#!/bin/bash

echo "=== 安装流媒体系统依赖 ==="
echo ""

# 检测操作系统
OS="$(uname -s)"
case "${OS}" in
    Linux*)     MACHINE=Linux;;
    Darwin*)    MACHINE=Mac;;
    CYGWIN*)    MACHINE=Cygwin;;
    MINGW*)     MACHINE=MinGw;;
    *)          MACHINE="UNKNOWN:${OS}"
esac

echo "检测到操作系统: $MACHINE"
echo ""

# 安装FFmpeg
echo "1. 安装FFmpeg..."
if command -v ffmpeg &> /dev/null; then
    echo "   ✅ FFmpeg已安装: $(ffmpeg -version | head -n1)"
else
    echo "   📥 正在安装FFmpeg..."
    case $MACHINE in
        Mac)
            if command -v brew &> /dev/null; then
                brew install ffmpeg
            else
                echo "   ❌ 请先安装Homebrew: https://brew.sh/"
                exit 1
            fi
            ;;
        Linux)
            if command -v apt &> /dev/null; then
                sudo apt update
                sudo apt install -y ffmpeg
            elif command -v yum &> /dev/null; then
                sudo yum install -y epel-release
                sudo yum install -y ffmpeg
            elif command -v dnf &> /dev/null; then
                sudo dnf install -y ffmpeg
            else
                echo "   ❌ 不支持的Linux发行版，请手动安装FFmpeg"
                exit 1
            fi
            ;;
        *)
            echo "   ❌ 不支持的操作系统，请手动安装FFmpeg"
            exit 1
            ;;
    esac
    
    if command -v ffmpeg &> /dev/null; then
        echo "   ✅ FFmpeg安装成功: $(ffmpeg -version | head -n1)"
    else
        echo "   ❌ FFmpeg安装失败"
        exit 1
    fi
fi
echo ""

# 安装NGINX
echo "2. 安装NGINX..."
if command -v nginx &> /dev/null; then
    echo "   ✅ NGINX已安装: $(nginx -v 2>&1)"
else
    echo "   📥 正在安装NGINX..."
    case $MACHINE in
        Mac)
            if command -v brew &> /dev/null; then
                brew install nginx
            else
                echo "   ❌ 请先安装Homebrew: https://brew.sh/"
                exit 1
            fi
            ;;
        Linux)
            if command -v apt &> /dev/null; then
                sudo apt update
                sudo apt install -y nginx-full
            elif command -v yum &> /dev/null; then
                sudo yum install -y epel-release
                sudo yum install -y nginx
            elif command -v dnf &> /dev/null; then
                sudo dnf install -y nginx
            else
                echo "   ❌ 不支持的Linux发行版，请手动安装NGINX"
                exit 1
            fi
            ;;
        *)
            echo "   ❌ 不支持的操作系统，请手动安装NGINX"
            exit 1
            ;;
    esac
    
    if command -v nginx &> /dev/null; then
        echo "   ✅ NGINX安装成功: $(nginx -v 2>&1)"
    else
        echo "   ❌ NGINX安装失败"
        exit 1
    fi
fi
echo ""

# 安装Go依赖
echo "3. 安装Go依赖..."
if command -v go &> /dev/null; then
    echo "   ✅ Go已安装: $(go version)"
    echo "   📥 正在安装Go模块依赖..."
    go mod tidy
    if [ $? -eq 0 ]; then
        echo "   ✅ Go依赖安装成功"
    else
        echo "   ❌ Go依赖安装失败"
        exit 1
    fi
else
    echo "   ❌ Go未安装，请先安装Go: https://golang.org/dl/"
    exit 1
fi
echo ""

# 创建必要的目录
echo "4. 创建必要的目录..."
mkdir -p storage/live
mkdir -p storage/thumbnails
mkdir -p static
echo "   ✅ 目录创建完成"
echo ""

# 复制播放器页面
echo "5. 复制播放器页面..."
if [ -f "static/player.html" ]; then
    echo "   ✅ 播放器页面已就绪"
else
    echo "   ❌ 播放器页面未找到"
fi
echo ""

# 检查PostgreSQL
echo "6. 检查PostgreSQL..."
if command -v psql &> /dev/null; then
    echo "   ✅ PostgreSQL已安装: $(psql --version)"
else
    echo "   ⚠️  PostgreSQL未安装，请确保主服务器数据库可访问"
fi
echo ""

# 检查Redis
echo "7. 检查Redis..."
if command -v redis-cli &> /dev/null; then
    echo "   ✅ Redis已安装: $(redis-server --version | head -n1)"
else
    echo "   ⚠️  Redis未安装，某些功能可能受限"
fi
echo ""

# 设置权限
echo "8. 设置权限..."
chmod +x *.sh
chmod +x catcal-looking
echo "   ✅ 权限设置完成"
echo ""

# 验证安装
echo "9. 验证安装..."
echo "   检查FFmpeg..."
ffmpeg -version | head -n1

echo "   检查NGINX..."
nginx -v 2>&1

echo "   检查Go..."
go version

echo "   检查端口占用..."
echo "   端口8085 (Go应用): $(lsof -Pi :8085 -sTCP:LISTEN -t 2>/dev/null || echo '可用')"
echo "   端口1935 (RTMP): $(lsof -Pi :1935 -sTCP:LISTEN -t 2>/dev/null || echo '可用')"
echo "   端口8088 (HLS): $(lsof -Pi :8088 -sTCP:LISTEN -t 2>/dev/null || echo '可用')"
echo ""

echo "=== 依赖安装完成 ==="
echo ""
echo "🎯 安装状态："
echo "✅ FFmpeg: 已安装"
echo "✅ NGINX: 已安装"
echo "✅ Go依赖: 已安装"
echo "✅ 目录结构: 已创建"
echo "✅ 权限设置: 已完成"
echo ""
echo "📋 下一步操作："
echo "1. 运行测试脚本: ./test_streaming_complete.sh"
echo "2. 或者手动启动服务:"
echo "   - 启动NGINX: sudo nginx -c $(pwd)/nginx-streaming.conf"
echo "   - 启动应用: ./catcal-looking"
echo ""
echo "🚀 准备就绪！可以开始测试流媒体功能了！"
