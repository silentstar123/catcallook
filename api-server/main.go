package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/silentstar123/catcal-looking/api-server/app/database"
	"github.com/silentstar123/catcal-looking/api-server/app/routes"
	"github.com/silentstar123/catcal-looking/api-server/app/services"
	"github.com/silentstar123/catcal-looking/shared/config"
)

func init() {
	// 初始化配置
	if err := config.InitConfig(); err != nil {
		log.Fatalf("Failed to initialize config: %v", err)
	}
}

func startAPIServer() {
	fmt.Println("🚀 CatCal-Looking API服务器启动中...")

	// 初始化数据库连接
	if err := database.InitDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 创建服务
	userService := services.NewUserService()
	liveService := services.NewLiveService()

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
	e.File("/admin", "static/admin.html")

	// 设置路由
	routes.SetupRoutes(e, userService, liveService)

	// 启动服务器
	serverAddr := fmt.Sprintf("%s:%d", config.GlobalConfig.Server.Host, config.GlobalConfig.Server.Port)
	log.Printf("📍 API服务地址: %s", serverAddr)
	log.Printf("🔗 API文档: %s/docs", serverAddr)
	log.Printf("📊 健康检查: %s/health", serverAddr)
	log.Printf("⚙️ 管理界面: %s/admin", serverAddr)

	if err := e.Start(serverAddr); err != nil {
		log.Fatalf("Failed to start API server: %v", err)
	}
}

func main() {
	startAPIServer()
}
