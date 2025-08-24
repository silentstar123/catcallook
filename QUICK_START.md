# CatCal Looking - 快速启动指南

## 前提条件

1. **主服务器运行**: 确保 `catcal/` 主服务器正在运行在 `http://localhost:8080`
2. **PostgreSQL**: 安装并运行 PostgreSQL 数据库
3. **Go**: 安装 Go 1.22+

## 快速启动

### 1. 设置数据库

```bash
# 运行数据库设置脚本
./setup_database.sh
```

### 2. 启动直播服务器

```bash
# 使用开发脚本启动
./dev.sh
```

或者手动启动：

```bash
# 安装依赖
go mod tidy

# 启动服务器
go run main.go
```

### 3. 验证服务

服务器启动后，访问以下地址验证：

- 健康检查: http://localhost:8081/health
- API 文档: http://localhost:8081/api/v1/streams/live

## 测试

### API 测试

```bash
# 运行 API 测试
./test_api.sh
```

### WebSocket 测试

1. 打开 `test_websocket.html` 文件
2. 输入用户名和直播流ID
3. 点击连接测试 WebSocket 功能

## 配置说明

### 主服务器集成

直播服务器通过以下配置与主服务器集成：

```yaml
main_server:
  api_url: "http://localhost:8080/api/v1"
  auth_secret: "xxxyyyzzz"  # 与主服务器相同的密钥
```

### 端口配置

- 主服务器: 8080
- 直播服务器: 8081
- RTMP 服务: 1935
- HLS 服务: 8088

## 使用流程

### 1. 用户认证

用户需要先在主服务器登录获取 JWT token：

```bash
# 在主服务器登录
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username": "your_username", "password": "your_password"}'
```

### 2. 使用直播功能

使用获取的 token 访问直播服务器 API：

```bash
# 设置 token
export TOKEN="your_jwt_token_here"

# 创建直播流
curl -X POST http://localhost:8081/api/v1/streams \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title": "我的直播", "description": "直播描述"}'
```

## 故障排除

### 常见问题

1. **数据库连接失败**
   - 检查 PostgreSQL 是否运行
   - 验证数据库配置

2. **主服务器连接失败**
   - 确保主服务器在 8080 端口运行
   - 检查网络连接

3. **认证失败**
   - 验证 JWT token 是否有效
   - 检查 auth_secret 是否与主服务器一致

### 日志查看

```bash
# 查看服务器日志
tail -f server.log
```

## 开发模式

### 热重载

使用 Air 进行热重载开发：

```bash
# 安装 Air
go install github.com/cosmtrek/air@latest

# 启动开发模式
air
```

### 调试

```bash
# 使用 delve 调试
dlv debug main.go
```

## 部署

### Docker 部署

```bash
# 构建镜像
docker build -t catcal-looking .

# 运行容器
docker run -d -p 8081:8081 --name catcal-looking catcal-looking
```

### Docker Compose

```bash
# 启动所有服务
docker-compose up -d
```

## 支持

如有问题，请查看：
- `README.md` - 详细文档
- `PROJECT_SUMMARY.md` - 项目总结
- 日志文件 - 错误信息
