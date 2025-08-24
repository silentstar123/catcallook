# 🎥 CatCal Looking 流媒体系统

## 📖 概述

CatCal Looking 是一个完整的直播流媒体系统，支持 RTMP 推流、HLS 播放、实时聊天和观众互动。系统集成了 NGINX-RTMP 模块和 FFmpeg 进行视频流处理，提供低延迟、高质量的直播体验。

## ✨ 核心功能

### 🎬 流媒体功能
- **RTMP 推流**: 支持 OBS Studio、FFmpeg 等工具推流
- **HLS 播放**: 自适应码率，支持各种设备和浏览器
- **实时转码**: 自动转换为多种分辨率和码率
- **低延迟**: 优化的编码参数，最小化播放延迟

### 💬 实时互动
- **WebSocket 聊天**: 实时消息传递
- **观众统计**: 实时观看人数统计
- **房间管理**: 支持多个直播房间
- **权限控制**: 主播和观众不同权限

### 🔐 用户系统
- **主服务器集成**: 使用主服务器的用户认证系统
- **JWT 认证**: 安全的身份验证
- **角色管理**: 支持主播和观众角色

## 🏗️ 系统架构

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   推流工具      │    │   NGINX-RTMP    │    │   FFmpeg        │
│ (OBS/FFmpeg)    │───▶│   服务器        │───▶│   转码服务      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │                       │
                                ▼                       ▼
                       ┌─────────────────┐    ┌─────────────────┐
                       │   HLS 服务器    │    │   存储系统      │
                       │   (端口8088)    │    │   (本地/S3)     │
                       └─────────────────┘    └─────────────────┘
                                │
                                ▼
                       ┌─────────────────┐    ┌─────────────────┐
                       │   播放器        │    │   WebSocket     │
                       │   (HLS.js)      │    │   聊天服务      │
                       └─────────────────┘    └─────────────────┘
```

## 🚀 快速开始

### 1. 安装依赖

```bash
# 运行自动安装脚本
chmod +x install_dependencies.sh
./install_dependencies.sh
```

### 2. 启动服务

```bash
# 启动 NGINX 流媒体服务器
sudo nginx -c $(pwd)/nginx-streaming.conf

# 启动 Go 应用服务器
go build -o catcal-looking main.go
./catcal-looking
```

### 3. 测试功能

```bash
# 运行完整测试
chmod +x test_streaming_complete.sh
./test_streaming_complete.sh
```

## 📋 端口配置

| 服务 | 端口 | 说明 |
|------|------|------|
| Go 应用 | 8085 | 主应用服务器 |
| RTMP | 1935 | 推流接收端口 |
| HLS | 8088 | 视频播放端口 |
| NGINX | 80 | 反向代理端口 |

## 🎯 使用方法

### 主播端

#### 1. 创建直播流
```bash
curl -X POST "http://localhost:8085/api/v1/live/streams" \
  -H "Authorization: YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "我的直播",
    "description": "直播描述",
    "category": "娱乐"
  }'
```

#### 2. 开始直播
```bash
curl -X POST "http://localhost:8085/api/v1/live/streams/STREAM_ID/start" \
  -H "Authorization: YOUR_TOKEN"
```

#### 3. 推流到服务器
使用 OBS Studio 或其他推流工具：
- 推流地址: `rtmp://localhost:1935/live`
- 流密钥: 从创建直播流响应中获取

#### 4. 结束直播
```bash
curl -X POST "http://localhost:8085/api/v1/live/streams/STREAM_ID/end" \
  -H "Authorization: YOUR_TOKEN"
```

### 观众端

#### 1. 观看直播
- 直接播放: `http://localhost:8088/live/STREAM_KEY/playlist.m3u8`
- 播放器页面: `http://localhost:8085/static/player.html`

#### 2. 实时聊天
连接 WebSocket:
```
ws://localhost:8085/ws?stream_id=STREAM_ID&account=USER_ACCOUNT&username=USERNAME&is_host=false
```

#### 3. 加入/离开直播
```bash
# 加入直播
curl -X POST "http://localhost:8085/api/v1/live/streams/STREAM_ID/join" \
  -H "Authorization: YOUR_TOKEN"

# 离开直播
curl -X POST "http://localhost:8085/api/v1/live/streams/STREAM_ID/leave" \
  -H "Authorization: YOUR_TOKEN"
```

## 🔧 配置说明

### NGINX 配置
配置文件: `nginx-streaming.conf`

主要配置项:
- RTMP 端口: 1935
- HLS 端口: 8088
- 视频编码: H.264
- 音频编码: AAC
- 分段时间: 2秒
- 播放列表大小: 6个片段

### 应用配置
配置文件: `config.yaml`

```yaml
streaming:
  rtmp_port: 1935
  hls_port: 8088
  storage_path: "./storage"
  ffmpeg_path: "ffmpeg"
  
  video:
    codec: "libx264"
    preset: "ultrafast"
    tune: "zerolatency"
    bitrate: "1000k"
    fps: 30
```

## 📱 前端集成

### 播放器页面
- 文件: `static/player.html`
- 功能: HLS 播放、实时聊天、控制按钮
- 依赖: HLS.js 库

### WebSocket 连接
```javascript
const ws = new WebSocket(
  `ws://localhost:8085/ws?stream_id=${streamId}&account=${account}&username=${username}&is_host=${isHost}`
);

ws.onmessage = (event) => {
  const message = JSON.parse(event.data);
  // 处理消息
};
```

## 🧪 测试工具

### 1. FFmpeg 测试推流
```bash
# 生成测试视频流
ffmpeg -f lavfi -i testsrc=duration=60:size=1280x720:rate=30 \
       -f lavfi -i sine=frequency=1000:duration=60 \
       -c:v libx264 -preset ultrafast -tune zerolatency \
       -c:a aac -b:v 1000k -b:a 128k \
       -f flv rtmp://localhost:1935/live/test_stream
```

### 2. 播放器测试
```bash
# 使用 VLC 播放
vlc http://localhost:8088/live/test_stream/playlist.m3u8

# 使用 FFplay 播放
ffplay http://localhost:8088/live/test_stream/playlist.m3u8
```

### 3. WebSocket 测试
```bash
# 使用 wscat 测试
npm install -g wscat
wscat -c "ws://localhost:8085/ws?stream_id=test&account=viewer&username=测试用户&is_host=false"
```

## 🚨 故障排除

### 常见问题

#### 1. FFmpeg 未找到
```bash
# 检查安装
which ffmpeg

# 重新安装
brew install ffmpeg  # macOS
sudo apt install ffmpeg  # Ubuntu
```

#### 2. NGINX 启动失败
```bash
# 检查配置
sudo nginx -t

# 检查端口占用
sudo lsof -i :1935
sudo lsof -i :8088
```

#### 3. 视频无法播放
```bash
# 检查 HLS 文件
ls -la storage/live/STREAM_KEY/

# 检查 NGINX 日志
sudo tail -f /var/log/nginx/error.log
```

#### 4. WebSocket 连接失败
```bash
# 检查应用状态
curl http://localhost:8085/health

# 检查端口
lsof -i :8085
```

### 日志查看
```bash
# 应用日志
tail -f catcal-looking.log

# NGINX 日志
sudo tail -f /var/log/nginx/access.log
sudo tail -f /var/log/nginx/error.log
```

## 🔒 安全考虑

### 1. 访问控制
- 推流需要有效的 stream_key
- API 接口需要 JWT 认证
- WebSocket 连接需要用户信息

### 2. 网络安全
- 生产环境建议使用 HTTPS/WSS
- 限制推流来源 IP
- 设置防火墙规则

### 3. 资源限制
- 限制单个流的带宽
- 设置最大观看人数
- 监控系统资源使用

## 📈 性能优化

### 1. 视频编码优化
- 使用 `ultrafast` 预设减少延迟
- 调整比特率平衡质量和带宽
- 启用硬件加速编码

### 2. 网络优化
- 使用 CDN 分发 HLS 文件
- 启用 Gzip 压缩
- 设置合适的缓存策略

### 3. 系统优化
- 调整 NGINX worker 进程数
- 优化文件系统 I/O
- 监控内存和 CPU 使用

## 🔄 扩展功能

### 1. 多码率支持
```yaml
streaming:
  video:
    qualities:
      - name: "1080p"
        bitrate: "2000k"
        resolution: "1920x1080"
      - name: "720p"
        bitrate: "1000k"
        resolution: "1280x720"
      - name: "480p"
        bitrate: "500k"
        resolution: "854x480"
```

### 2. 录制功能
```yaml
streaming:
  recording:
    enabled: true
    format: "mp4"
    path: "./recordings"
    retention_days: 30
```

### 3. 统计分析
```yaml
streaming:
  analytics:
    enabled: true
    metrics:
      - viewer_count
      - bandwidth_usage
      - stream_duration
      - error_rate
```

## 📚 参考资料

- [NGINX RTMP Module](https://github.com/arut/nginx-rtmp-module)
- [FFmpeg Documentation](https://ffmpeg.org/documentation.html)
- [HLS.js Documentation](https://github.com/video-dev/hls.js)
- [WebSocket API](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket)

## 🤝 贡献

欢迎提交 Issue 和 Pull Request 来改进这个项目！

## 📄 许可证

本项目采用 MIT 许可证。
