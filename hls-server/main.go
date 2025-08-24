package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/silentstar123/catcal-looking/hls-server/app/hls"
	"github.com/silentstar123/catcal-looking/hls-server/app/rtmp"
	"github.com/silentstar123/catcal-looking/shared/config"
)

func init() {
	// 初始化配置
	if err := config.InitConfig(); err != nil {
		log.Fatalf("Failed to initialize config: %v", err)
	}
}

func startHLSServer() {
	fmt.Println("📺 CatCal-Looking HLS服务器启动中...")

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

	// 初始化RTMP服务器
	rtmpServer := rtmp.NewRTMPServer(
		config.GlobalConfig.RTMP.Port,
		config.GlobalConfig.Storage.Path,
	)

	// 启动RTMP服务器
	go func() {
		if err := rtmpServer.Start(); err != nil {
			log.Printf("Failed to start RTMP server: %v", err)
		}
	}()

	// 获取项目根目录的绝对路径（hls-server的父目录）
	currentDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Failed to get current directory: %v", err)
	}

	// 获取项目根目录（hls-server的父目录）
	projectRoot := filepath.Dir(currentDir)

	// 构建存储路径的绝对路径
	storagePath := filepath.Join(projectRoot, config.GlobalConfig.Storage.Path)
	log.Printf("Debug: Current directory: %s", currentDir)
	log.Printf("Debug: Project root: %s", projectRoot)
	log.Printf("Debug: Storage path: %s", storagePath)

	// 初始化HLS处理器
	hlsHandler := hls.NewHLSHandler(
		storagePath,
		config.GlobalConfig.FFmpeg.Path,
	)

	// 设置HLS路由
	e.GET("/live/:stream_key/index.m3u8", hlsHandler.ServePlaylist)
	e.GET("/live/:stream_key/:segment", hlsHandler.ServeSegment) // 直接匹配片段文件
	e.GET("/live/:stream_key/thumbnail.jpg", hlsHandler.ServeThumbnail)

	// 注释掉静态文件服务，避免与HLS路由冲突
	// e.Static("/live", storagePath+"/live")

	// 健康检查
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]interface{}{
			"status":  "ok",
			"service": "hls-server",
		})
	})

	// 启动服务器
	serverAddr := fmt.Sprintf("%s:%d", config.GlobalConfig.Server.Host, config.GlobalConfig.Server.Port)
	log.Printf("📍 HLS服务地址: %s", serverAddr)
	log.Printf("📺 RTMP推流端口: %d", config.GlobalConfig.RTMP.Port)
	log.Printf("📺 HLS播放端口: %d", config.GlobalConfig.Server.Port)
	log.Printf("📊 健康检查: %s/health", serverAddr)

	if err := e.Start(serverAddr); err != nil {
		log.Fatalf("Failed to start HLS server: %v", err)
	}
}

func main() {
	startHLSServer()
}
