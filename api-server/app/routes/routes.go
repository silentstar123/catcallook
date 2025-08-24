package routes

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/silentstar123/catcal-looking/api-server/app/services"
)

// SetupRoutes 设置路由
func SetupRoutes(e *echo.Echo, userService *services.UserService, liveService *services.LiveService) {
	// 健康检查
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]interface{}{
			"status":  "ok",
			"service": "api-server",
		})
	})

	// API v1 组
	api := e.Group("/api/v1")

	// 直播相关路由
	api.GET("/live/streams", func(c echo.Context) error {
		streams, err := liveService.GetLiveStreams()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": err.Error(),
			})
		}
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": true,
			"data":    streams,
		})
	})

	api.GET("/live/streams/:id", func(c echo.Context) error {
		// 这里应该解析ID参数
		stream, err := liveService.GetStreamByID(1)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": err.Error(),
			})
		}
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": true,
			"data":    stream,
		})
	})
}
