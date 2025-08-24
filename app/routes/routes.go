package routes

import (
	"fmt"

	"github.com/labstack/echo/v4"
	echo_middleware "github.com/labstack/echo/v4/middleware"
	"github.com/silentstar123/catcal-looking/app/controller"
	"github.com/silentstar123/catcal-looking/app/middleware"
	"github.com/silentstar123/catcal-looking/app/rtmp"
	"github.com/silentstar123/catcal-looking/app/services"
	"github.com/silentstar123/catcal-looking/app/websocket"
)

func SetupRoutes(e *echo.Echo, hub *websocket.Hub, webrtcHub *websocket.WebRTCHub, userService *services.UserService, streamingService *services.StreamingService, rtmpManager *rtmp.RTMPManager) {
	// CORS middleware
	e.Use(echo_middleware.CORSWithConfig(echo_middleware.CORSConfig{
		AllowOrigins: []string{
			"http://localhost:3000",
			"http://localhost:3001",
			"http://localhost:5173",
			"http://127.0.0.1:3000",
			"http://127.0.0.1:3001",
			"http://127.0.0.1:5173",
		},
		AllowHeaders:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"},
		AllowCredentials: true,
	}))

	// Logger middleware
	e.Use(echo_middleware.Logger())
	e.Use(echo_middleware.Recover())

	// Health check (public)
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]interface{}{
			"status":  "ok",
			"service": "catcal-looking",
		})
	})

	// Static files (public)
	e.Static("/static", "static")

	// HLS files (public)
	e.Static("/live", "storage/live")

	// Manual file serving for testing
	e.GET("/test-static", func(c echo.Context) error {
		return c.File("static/player.html")
	})

	e.GET("/test-hls/:stream_key/playlist.m3u8", func(c echo.Context) error {
		streamKey := c.Param("stream_key")
		filePath := fmt.Sprintf("storage/live/%s/playlist.m3u8", streamKey)
		return c.File(filePath)
	})

	// API v1 group
	api := e.Group("/api/v1")

	// Controllers
	liveController := controller.NewLiveController(rtmpManager)
	adminController := &controller.AdminController{}
	videoSourceController := &controller.VideoSourceController{}
	rtmpController := controller.NewRTMPController(rtmpManager, userService)

	// Public routes (无需认证)
	// Live streaming viewing routes
	api.GET("/live/streams", liveController.GetLiveStreams)
	api.GET("/live/streams/:id", liveController.GetStreamByID)

	// Protected routes (需要认证)
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(userService))

	// Live streaming management routes
	protected.POST("/live/streamers/register", liveController.RegisterStreamer)
	protected.POST("/live/streams", liveController.CreateStream)
	protected.GET("/live/streams/my", liveController.GetMyStreams)
	protected.POST("/live/streams/:id/start", liveController.StartStream)
	protected.POST("/live/streams/:id/end", liveController.EndStream)
	protected.POST("/live/streams/:id/join", liveController.JoinStream)
	protected.POST("/live/streams/:id/leave", liveController.LeaveStream)

	// RTMP streaming routes
	protected.POST("/rtmp/streams", rtmpController.CreateStream)
	protected.POST("/rtmp/streams/:stream_id/start", rtmpController.StartStream)
	protected.POST("/rtmp/streams/:stream_id/stop", rtmpController.StopStream)
	protected.GET("/rtmp/streams/:stream_id", rtmpController.GetStream)
	protected.GET("/rtmp/streams", rtmpController.GetAllStreams)
	protected.GET("/rtmp/streams/active", rtmpController.GetActiveStreams)
	protected.DELETE("/rtmp/streams/:stream_id", rtmpController.DeleteStream)
	protected.GET("/rtmp/stats", rtmpController.GetStreamStats)
	protected.PUT("/rtmp/streams/:stream_id/viewers", rtmpController.UpdateViewerCount)
	protected.GET("/rtmp/streams/:stream_id/urls", rtmpController.GetStreamURLs)

	// Video source management routes
	protected.POST("/live/video-sources", videoSourceController.CreateVideoSource)
	protected.GET("/live/streams/:streamId/video-sources", videoSourceController.GetVideoSources)
	protected.PUT("/live/video-sources/:id", videoSourceController.UpdateVideoSource)
	protected.DELETE("/live/video-sources/:id", videoSourceController.DeleteVideoSource)
	protected.POST("/live/video-sources/:id/primary", videoSourceController.SetPrimaryVideoSource)
	protected.GET("/live/video-sources/available", videoSourceController.GetAvailableSources)
	protected.POST("/live/video-sources/:id/start", videoSourceController.StartVideoSource)
	protected.POST("/live/video-sources/:id/stop", videoSourceController.StopVideoSource)

	// Admin routes (需要管理员权限)
	admin := api.Group("/admin")
	admin.Use(middleware.AuthMiddleware(userService))

	// Stream management
	admin.POST("/streams/:id/ban", adminController.BanStream)
	admin.POST("/streams/:id/unban", adminController.UnbanStream)
	admin.GET("/streams/banned", adminController.GetBannedStreams)

	// Streamer management
	admin.POST("/streamers/:id/ban", adminController.BanStreamer)
	admin.POST("/streamers/:id/unban", adminController.UnbanStreamer)
	admin.GET("/streamers/banned", adminController.GetBannedStreamers)

	// Statistics
	admin.GET("/stats", adminController.GetStreamStats)

	// WebSocket endpoint
	e.GET("/ws", func(c echo.Context) error {
		websocket.ServeWs(hub, c.Response().Writer, c.Request())
		return nil
	})

	// WebRTC WebSocket endpoint
	e.GET("/webrtc", func(c echo.Context) error {
		websocket.ServeWebRTC(webrtcHub, c.Response().Writer, c.Request())
		return nil
	})
}
