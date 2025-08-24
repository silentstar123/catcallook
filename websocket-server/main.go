package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/silentstar123/catcal-looking/websocket-server/app/websocket"
	"github.com/silentstar123/catcal-looking/shared/config"
)

func init() {
	// 初始化配置
	if err := config.InitConfig(); err != nil {
		log.Fatalf("Failed to initialize config: %v", err)
	}
}

func startWebSocketServer() {
	fmt.Println("🔌 CatCal-Looking WebSocket服务器启动中...")

	// 创建Echo实例
	e := echo.New()

	// 设置中间件
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodHead},
		AllowHeaders: []string{"*"},
	}))

	// 创建WebSocket Hub
	hub := websocket.NewHub()
	go hub.Run()

	// 设置WebSocket路由
	e.GET("/ws", func(c echo.Context) error {
		websocket.ServeWs(hub, c.Response().Writer, c.Request())
		return nil
	})

	e.GET("/webrtc", func(c echo.Context) error {
		websocket.ServeWebRTC(hub, c.Response().Writer, c.Request())
		return nil
	})

	// 健康检查
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]interface{}{
			"status":  "ok",
			"service": "websocket-server",
			"connections": hub.GetConnectionCount(),
		})
	})

	// 启动服务器
	serverAddr := fmt.Sprintf("%s:%d", config.GlobalConfig.Server.Host, config.GlobalConfig.Server.Port)
	log.Printf("📍 WebSocket服务地址: %s", serverAddr)
	log.Printf("🔌 WebSocket端点: %s/ws", serverAddr)
	log.Printf("🔌 WebRTC端点: %s/webrtc", serverAddr)
	log.Printf("📊 健康检查: %s/health", serverAddr)

	if err := e.Start(serverAddr); err != nil {
		log.Fatalf("Failed to start WebSocket server: %v", err)
	}
}

func main() {
	startWebSocketServer()
}
