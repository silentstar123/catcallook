package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/silentstar123/catcal-looking/app/database"
	"github.com/silentstar123/catcal-looking/app/routes"
	"github.com/silentstar123/catcal-looking/app/rtmp"
	"github.com/silentstar123/catcal-looking/app/services"
	"github.com/silentstar123/catcal-looking/app/websocket"
	"github.com/silentstar123/catcal-looking/configs"
)

func init() {
	// 初始化配置
	if err := configs.InitConfig(); err != nil {
		log.Fatalf("Failed to initialize config: %v", err)
	}
}

func startServer() {
	fmt.Println("🚀 CatCal-Looking 直播服务器启动中...")

	// 数据库连接在 database.InitDatabase() 中处理

	// 初始化数据库连接
	if err := database.InitDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 创建RTMP管理器
	rtmpManager := rtmp.NewRTMPManager(
		configs.GlobalConfig.Streaming.RTMPPort,
		configs.GlobalConfig.Streaming.HLSPort,
		configs.GlobalConfig.Streaming.StoragePath,
		configs.GlobalConfig.Streaming.FFmpegPath,
	)

	// 启动RTMP管理器
	if err := rtmpManager.Start(); err != nil {
		log.Fatalf("Failed to start RTMP manager: %v", err)
	}

	// 创建流媒体服务
	streamingService := services.NewStreamingService(services.StreamConfig{
		RTMPPort:    configs.GlobalConfig.Streaming.RTMPPort,
		HLSPort:     configs.GlobalConfig.Streaming.HLSPort,
		StoragePath: configs.GlobalConfig.Streaming.StoragePath,
		FFmpegPath:  configs.GlobalConfig.Streaming.FFmpegPath,
	})

	// 创建用户服务
	userService := services.NewUserService()

	// 创建WebSocket Hub
	hub := websocket.NewHub()
	go hub.Run()

	// 创建WebRTC Hub
	webrtcHub := websocket.NewWebRTCHub()
	go webrtcHub.Run()

	// 创建Echo实例
	e := echo.New()

	// 设置IP提取器
	e.IPExtractor = func(req *http.Request) string {
		if xff := req.Header.Get("X-Forwarded-For"); xff != "" {
			return xff
		}
		if xri := req.Header.Get("X-Real-IP"); xri != "" {
			return xri
		}
		return req.RemoteAddr
	}

	// 设置中间件
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPatch, http.MethodPost, http.MethodDelete},
		AllowHeaders: []string{"*"},
	}))

	// 设置静态文件服务
	e.Static("/static", "static")
	e.File("/", "static/index.html")
	e.File("/broadcaster", "static/broadcaster.html")
	e.File("/viewer", "static/viewer.html")
	e.File("/admin", "static/admin.html")

	// 设置路由
	routes.SetupRoutes(e, hub, webrtcHub, userService, streamingService, rtmpManager)

	// 启动服务器
	serverAddr := fmt.Sprintf("%s:%d", configs.GlobalConfig.Server.Host, configs.GlobalConfig.Server.Port)
	log.Printf("📍 服务地址: %s", serverAddr)
	log.Printf("🔗 API文档: %s/docs", serverAddr)
	log.Printf("📊 健康检查: %s/health", serverAddr)
	log.Printf("📺 RTMP推流端口: %d", configs.GlobalConfig.Streaming.RTMPPort)
	log.Printf("📺 HLS播放端口: %d", configs.GlobalConfig.Streaming.HLSPort)

	if err := e.Start(serverAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func main() {
	startServer()
}
