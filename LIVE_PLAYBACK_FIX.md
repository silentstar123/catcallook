# 直播播放功能修复说明

## 🐛 问题分析

之前直播收看功能不好用的主要原因：

1. **硬编码的流密钥** - `minimal-player.html` 中写死了一个特定的流密钥
2. **HLS文件名不一致** - 有些地方用 `index.m3u8`，有些用 `playlist.m3u8`
3. **端口配置不一致** - 控制器中使用1935端口，但配置文件是1936端口
4. **缺少动态获取流信息的功能** - 播放器无法获取可用的直播流列表

## ✅ 修复内容

### 1. 修复播放器 (`minimal-player.html`)

- 添加了动态获取直播流列表的功能
- 移除了硬编码的流密钥
- 改进了UI设计，添加了状态显示
- 添加了流选择功能
- 修复了HLS URL配置

### 2. 统一HLS文件名

- 所有地方都使用 `index.m3u8` 作为HLS播放列表文件名
- 修复了 `app/rtmp/manager.go` 中的HLS URL生成

### 3. 统一端口配置

- 修复了控制器中的RTMP端口配置，统一使用1936端口
- 确保与 `config.yaml` 中的配置一致

### 4. 添加测试脚本

- 创建了 `test_live_playback.sh` 脚本来测试直播功能
- 检查服务器状态、端口、FFmpeg等依赖

## 🚀 使用方法

### 1. 启动服务器

```bash
cd catcal-looking
go run main.go
```

### 2. 开始直播

1. 打开推流页面：`http://localhost:8085/static/simple-broadcaster.html`
2. 点击"开启摄像头"
3. 点击"开始推流"
4. 使用OBS Studio或其他推流软件推流到显示的RTMP地址

### 3. 观看直播

1. 打开播放器页面：`http://localhost:8085/static/minimal-player.html`
2. 点击"刷新直播列表"获取可用的直播流
3. 选择一个直播流
4. 点击"播放"开始观看

### 4. 运行测试

```bash
cd catcal-looking
./test_live_playback.sh
```

## 🔧 配置说明

### 端口配置 (`config.yaml`)

```yaml
server:
  port: 8085  # 主服务器端口

streaming:
  rtmp_port: 1936  # RTMP推流端口
  hls_port: 8088   # HLS播放端口
```

### 访问地址

- 主服务器：`http://localhost:8085`
- 推流页面：`http://localhost:8085/static/simple-broadcaster.html`
- 播放器页面：`http://localhost:8085/static/minimal-player.html`
- RTMP推流：`rtmp://localhost:1936/live/{stream_key}`
- HLS播放：`http://localhost:8088/live/{stream_key}/index.m3u8`

## 📋 依赖要求

1. **FFmpeg** - 用于RTMP到HLS的转换
   ```bash
   # macOS
   brew install ffmpeg
   
   # Ubuntu
   sudo apt install ffmpeg
   ```

2. **Go 1.19+** - 运行后端服务

3. **PostgreSQL** - 数据库（如果使用）

## 🐛 故障排除

### 常见问题

1. **HLS无法播放**
   - 检查FFmpeg是否正常运行
   - 检查端口8088是否可访问
   - 检查存储目录中是否有HLS文件

2. **RTMP推流失败**
   - 检查端口1936是否被占用
   - 检查防火墙设置
   - 确认推流地址格式正确

3. **API调用失败**
   - 检查主服务器是否正常运行（端口8085）
   - 检查数据库连接
   - 查看服务器日志

### 调试步骤

1. 运行测试脚本：`./test_live_playback.sh`
2. 检查服务器日志输出
3. 使用浏览器开发者工具查看网络请求
4. 检查存储目录中的文件

## 📝 更新日志

- **2024-01-XX**: 修复HLS文件名不一致问题
- **2024-01-XX**: 修复端口配置不一致问题
- **2024-01-XX**: 添加动态流列表获取功能
- **2024-01-XX**: 改进播放器UI和用户体验
- **2024-01-XX**: 添加测试脚本和故障排除指南
