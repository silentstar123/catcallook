# CatCal Looking - 直播服务器

这是一个基于 Go 和 Echo 框架构建的直播服务器，提供用户管理、直播流管理、实时互动等功能。

## 功能特性

- 🔐 用户认证与授权
- 📺 直播流管理
- 👥 主播管理
- 💬 实时评论系统
- 🎁 礼物系统
- 👀 观看者统计
- 📊 直播数据统计

## 技术栈

- **后端框架**: Echo v4
- **数据库**: PostgreSQL
- **ORM**: GORM
- **认证**: JWT
- **配置管理**: Viper
- **密码加密**: bcrypt

## 项目结构

```
catcal-looking/
├── app/
│   ├── controller/     # 控制器层
│   ├── database/       # 数据库连接
│   ├── middleware/     # 中间件
│   ├── models/         # 数据模型
│   └── routes/         # 路由配置
├── configs/            # 配置管理
├── config.yaml         # 配置文件
├── init_database.sql   # 数据库初始化脚本
├── main.go            # 主程序入口
├── go.mod             # Go 模块文件
├── dev.sh             # 开发环境启动脚本
└── README.md          # 项目说明
```

## 快速开始

### 环境要求

- Go 1.22+
- PostgreSQL 12+
- Redis (可选，用于缓存)

### 安装步骤

1. **克隆项目**
   ```bash
   git clone <repository-url>
   cd catcal-looking
   ```

2. **配置数据库**
   ```bash
   # 启动 PostgreSQL
   sudo systemctl start postgresql
   
   # 运行数据库初始化脚本
   psql -h localhost -U postgres -f init_database.sql
   ```

3. **配置环境**
   ```bash
   # 编辑配置文件
   vim config.yaml
   ```

4. **安装依赖**
   ```bash
   go mod tidy
   ```

5. **启动服务器**
   ```bash
   # 使用开发脚本
   chmod +x dev.sh
   ./dev.sh
   
   # 或直接运行
   go run main.go
   ```

### 配置说明

编辑 `config.yaml` 文件：

```yaml
auth:
  secret: your_jwt_secret_key

database:
  host: "127.0.0.1"
  port: 5432
  user: "catcal_looking"
  password: "catcal_looking_123456"
  db: "catcal_looking"

server:
  port: 8080
  host: "0.0.0.0"

live:
  rtmp_port: 1935
  hls_port: 8088
  stream_key_length: 16
  max_viewers_per_stream: 1000
  stream_timeout: 300
```

## API 接口

### 认证

直播服务器使用主服务器的认证系统，用户需要先在主服务器登录获取 JWT token。

### 直播接口

### 直播接口

- `POST /api/v1/streams` - 创建直播流
- `GET /api/v1/streams/my` - 获取我的直播流
- `GET /api/v1/streams/live` - 获取正在直播的流
- `GET /api/v1/streams/:id` - 获取指定直播流
- `POST /api/v1/streams/:id/start` - 开始直播
- `POST /api/v1/streams/:id/end` - 结束直播
- `POST /api/v1/streams/:id/join` - 加入直播
- `POST /api/v1/streams/:id/leave` - 离开直播

## 数据库设计

### 主要表结构

- **streamers** - 主播表（关联主服务器用户）
- **live_streams** - 直播流表
- **live_viewers** - 观看者表（关联主服务器用户）
- **live_comments** - 直播评论表（关联主服务器用户）
- **gifts** - 礼物表
- **follows** - 关注表（关联主服务器用户）

## 开发指南

### 添加新的控制器

1. 在 `app/controller/` 目录下创建新的控制器文件
2. 实现控制器方法
3. 在 `app/routes/routes.go` 中添加路由

### 添加新的数据模型

1. 在 `app/models/` 目录下创建新的模型文件
2. 在 `app/database/database.go` 中添加自动迁移
3. 更新 `init_database.sql` 脚本

### 添加新的中间件

1. 在 `app/middleware/` 目录下创建新的中间件文件
2. 在路由中应用中间件

## 部署

### Docker 部署

```bash
# 构建镜像
docker build -t catcal-looking .

# 运行容器
docker run -d -p 8080:8080 --name catcal-looking catcal-looking
```

### 生产环境配置

1. 修改 `config.yaml` 中的生产环境配置
2. 设置环境变量
3. 配置反向代理 (Nginx)
4. 配置 SSL 证书

## 贡献指南

1. Fork 项目
2. 创建功能分支
3. 提交更改
4. 推送到分支
5. 创建 Pull Request

## 许可证

MIT License

## 联系方式

- 项目维护者: [Your Name]
- 邮箱: [your.email@example.com]
- 项目地址: [repository-url]
