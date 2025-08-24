# CatCal-Looking 直播服务器架构重构方案

## 当前问题分析

1. **架构混乱**：catcal-looking 目录下存在两个独立的服务器
   - `main.go` - 主要的直播流服务器
   - `adlooking/main.go` - 另一个独立的服务器
2. **端口冲突**：多个服务使用不同端口，管理复杂
3. **功能分散**：直播功能分散在多个服务中
4. **配置重复**：多个配置文件，维护困难

## 新架构设计 - 分离式架构

### 1. 分离式服务器架构
```
catcal-looking/ (直播服务集群)
├── api-server/              # API服务器 (端口: 8087)
│   ├── main.go             # API服务入口
│   ├── config.yaml         # API服务配置
│   ├── app/
│   │   ├── controller/     # 控制器
│   │   ├── services/       # 业务服务
│   │   ├── models/         # 数据模型
│   │   ├── middleware/     # 中间件
│   │   ├── database/       # 数据库
│   │   └── routes/         # 路由
│   └── static/             # 静态文件
│
├── hls-server/              # HLS服务器 (端口: 8080)
│   ├── main.go             # HLS服务入口
│   ├── config.yaml         # HLS服务配置
│   ├── app/
│   │   ├── hls/            # HLS处理
│   │   ├── rtmp/           # RTMP接收
│   │   └── ffmpeg/         # 转码服务
│   └── storage/
│       ├── live/           # 直播文件
│       └── temp/           # 临时文件
│
├── websocket-server/        # WebSocket服务器 (端口: 8088)
│   ├── main.go             # WebSocket服务入口
│   ├── config.yaml         # WebSocket服务配置
│   └── app/
│       ├── websocket/      # WebSocket处理
│       └── hub/            # 连接管理
│
├── shared/                  # 共享组件
│   ├── models/             # 共享数据模型
│   ├── config/             # 共享配置
│   └── utils/              # 共享工具
│
├── docker-compose.yml       # 容器编排
├── start_all.sh            # 启动所有服务
└── stop_all.sh             # 停止所有服务
```

### 2. 服务职责划分

#### 2.1 API服务器 (8087)
- **职责**：业务逻辑处理、用户管理、直播管理
- **功能**：
  - 用户认证和授权
  - 直播间管理（创建、删除、修改）
  - 直播状态管理
  - 管理员功能（封禁、解封）
  - 数据统计和报表
  - 静态文件服务

#### 2.2 HLS服务器 (8080)
- **职责**：视频流处理和分发
- **功能**：
  - RTMP流接收
  - FFmpeg转码（RTMP → HLS）
  - HLS文件生成和管理
  - 视频文件存储
  - 流媒体分发

#### 2.3 WebSocket服务器 (8088)
- **职责**：实时通信
- **功能**：
  - 直播聊天
  - 实时状态推送
  - 在线用户管理
  - 消息广播

### 3. 端口分配
```
API服务器: 8087
├── HTTP API: 8087
├── 静态文件: 8087/static
└── 管理界面: 8087/admin

HLS服务器: 8080
├── RTMP推流: 1935
├── HLS播放: 8080
└── 视频文件: 8080/live

WebSocket服务器: 8088
├── WebSocket: 8088/ws
└── WebRTC: 8088/webrtc
```

### 4. 服务间通信

#### 4.1 内部通信
- **API ↔ HLS**: HTTP API调用
- **API ↔ WebSocket**: HTTP API调用
- **HLS ↔ WebSocket**: 事件通知

#### 4.2 数据共享
- **数据库**: PostgreSQL（共享）
- **缓存**: Redis（共享）
- **文件存储**: 共享存储目录

### 5. 优势分析

#### 5.1 架构优势
- **职责分离**：每个服务专注单一职责
- **独立部署**：可以独立部署和扩展
- **故障隔离**：单个服务故障不影响整体
- **技术栈灵活**：可以为不同服务选择最适合的技术

#### 5.2 运维优势
- **监控简单**：每个服务独立监控
- **日志清晰**：服务间日志分离
- **扩展容易**：可以单独扩展某个服务
- **回滚安全**：可以单独回滚某个服务

### 6. 部署方案

#### 6.1 开发环境
```bash
# 启动所有服务
./start_all.sh

# 或者单独启动
cd api-server && go run main.go
cd hls-server && go run main.go
cd websocket-server && go run main.go
```

#### 6.2 生产环境
```bash
# 使用 Docker Compose
docker-compose up -d

# 或者使用 Kubernetes
kubectl apply -f k8s/
```

### 7. 迁移计划

#### 7.1 第一阶段：服务分离
1. 创建分离的服务目录结构
2. 将现有功能按职责分配到不同服务
3. 建立服务间通信机制

#### 7.2 第二阶段：功能完善
1. 完善HLS服务器的转码功能
2. 优化WebSocket服务器的实时通信
3. 增强API服务器的业务功能

#### 7.3 第三阶段：性能优化
1. 添加负载均衡
2. 实现服务发现
3. 优化缓存策略

### 8. 监控和日志

#### 8.1 监控
- **API服务器**: 响应时间、错误率、QPS
- **HLS服务器**: 转码性能、存储使用、带宽
- **WebSocket服务器**: 连接数、消息吞吐量

#### 8.2 日志
- **结构化日志**: 每个服务独立日志
- **日志聚合**: 使用ELK或类似工具
- **告警机制**: 基于日志的告警

这个分离式架构将大大提高系统的可维护性和可扩展性，同时保持功能的完整性。 