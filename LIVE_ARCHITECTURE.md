# 🎥 直播系统架构重构

## 📋 问题分析

原来的架构存在以下问题：
1. **端口冲突**: RTMP服务器端口1936被占用
2. **架构混乱**: 直播流管理和直播器具功能混在一起
3. **依赖复杂**: 多个服务相互依赖，难以维护

## 🏗️ 新架构设计

### 服务拆分

#### 1. **AdLooking** - 直播流管理服务
- **端口**: 8086
- **功能**: 
  - 直播流管理 (创建、开始、结束)
  - 用户认证和权限管理
  - 直播数据统计
  - API接口服务
- **数据库**: `adlooking` (独立数据库)

#### 2. **CatCal Looking** - 直播器具服务
- **端口**: 8087
- **功能**:
  - RTMP推流接收 (端口1937)
  - HLS播放分发 (端口8089)
  - 视频转码和处理
  - 静态文件服务
- **存储**: 视频文件存储

#### 3. **CatCal** - 主服务
- **端口**: 8082
- **功能**: 用户认证、基础业务逻辑

## 🔧 端口分配

| 服务 | 端口 | 用途 |
|------|------|------|
| CatCal | 8082 | 主服务API |
| AdLooking | 8086 | 直播流管理API |
| CatCal Looking | 8087 | 直播器具API |
| RTMP | 1937 | 推流接收 |
| HLS | 8089 | 播放分发 |

## 🚀 启动方式

### 方式一：使用启动脚本 (推荐)
```bash
cd catcal-looking
./start_live_services.sh
```

### 方式二：手动启动
```bash
# 1. 启动 CatCal 主服务
cd ../catcal
./dev.sh

# 2. 启动 CatCal Looking 直播器具服务
cd ../catcal-looking
go run main.go

# 3. 启动 AdLooking 直播流管理服务 (可选)
cd adlooking
go run main.go
```

## 📡 推流流程

1. **创建直播流**
   ```
   用户 → AdLooking (8086) → 创建直播记录
   ```

2. **开始推流**
   ```
   OBS → RTMP (1937) → CatCal Looking → HLS (8089)
   ```

3. **观看直播**
   ```
   浏览器 → HLS (8089) → 播放视频
   ```

## 🔗 API接口

### AdLooking API (8086)
- `POST /api/v1/live/streams` - 创建直播流
- `POST /api/v1/live/streams/:id/start` - 开始直播
- `POST /api/v1/live/streams/:id/end` - 结束直播
- `GET /api/v1/live/streams` - 获取直播列表

### CatCal Looking API (8087)
- `GET /api/v1/live/streams` - 获取直播流信息
- `GET /live/:stream_key/index.m3u8` - HLS播放列表
- `GET /live/:stream_key/segment_*.ts` - HLS视频片段

## 🎯 使用示例

### 1. 推流设置 (OBS)
```
服务: 自定义
服务器: rtmp://localhost:1937/live
串流密钥: [stream_key]
```

### 2. 播放地址
```
HLS: http://localhost:8089/live/[stream_key]/index.m3u8
```

### 3. 管理页面
```
推流页面: http://localhost:8087/static/live-broadcaster.html
观看页面: http://localhost:8087/static/live-viewer.html
测试页面: http://localhost:8087/static/live-test.html
```

## 🛠️ 故障排除

### 端口冲突
```bash
# 检查端口占用
lsof -i :8086
lsof -i :8087
lsof -i :1937
lsof -i :8089

# 停止占用进程
kill -9 [PID]
```

### 服务启动失败
```bash
# 查看日志
tail -f logs/catcal-looking.log
tail -f logs/adlooking.log

# 检查数据库连接
psql -h localhost -U catcal -d catcal
psql -h localhost -U catcal -d adlooking
```

### 推流失败
1. 检查RTMP服务器是否启动
2. 验证推流地址和密钥
3. 查看FFmpeg日志

### 播放失败
1. 检查HLS服务器是否启动
2. 验证流是否正在推流
3. 查看浏览器控制台错误

## 📊 监控和日志

### 日志文件
- `logs/catcal-looking.log` - CatCal Looking服务日志
- `logs/adlooking.log` - AdLooking服务日志

### 健康检查
- `http://localhost:8087/health` - CatCal Looking健康检查
- `http://localhost:8086/health` - AdLooking健康检查

## 🔄 服务管理

### 启动服务
```bash
./start_live_services.sh
```

### 停止服务
```bash
./stop_live_services.sh
```

### 重启服务
```bash
./stop_live_services.sh
./start_live_services.sh
```

## 🎉 优势

1. **解耦合**: 各服务职责清晰，独立部署
2. **可扩展**: 可以单独扩展某个服务
3. **易维护**: 问题定位更准确
4. **高可用**: 单个服务故障不影响整体
5. **端口隔离**: 避免端口冲突问题
