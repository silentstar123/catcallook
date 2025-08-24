package controller

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/silentstar123/catcal-looking/app/rtmp"
	"github.com/silentstar123/catcal-looking/app/services"
)

// RTMPController RTMP控制器
type RTMPController struct {
	rtmpManager *rtmp.RTMPManager
	userService *services.UserService
}

// NewRTMPController 创建新的RTMP控制器
func NewRTMPController(rtmpManager *rtmp.RTMPManager, userService *services.UserService) *RTMPController {
	return &RTMPController{
		rtmpManager: rtmpManager,
		userService: userService,
	}
}

// CreateStream 创建流
func (c *RTMPController) CreateStream(ctx echo.Context) error {
	var req struct {
		StreamID  string `json:"stream_id"`
		StreamKey string `json:"stream_key"`
		Title     string `json:"title"`
		UserID    int    `json:"user_id"`
	}

	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Invalid request data",
			"error":   err.Error(),
		})
	}

	// 验证用户权限
	if req.UserID <= 0 {
		return ctx.JSON(http.StatusUnauthorized, map[string]interface{}{
			"success": false,
			"message": "Unauthorized",
		})
	}

	// 创建流
	if err := c.rtmpManager.CreateStream(req.StreamID, req.StreamKey, req.Title); err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": "Failed to create stream",
			"error":   err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Stream created successfully",
		"data": map[string]interface{}{
			"stream_id": req.StreamID,
		},
	})
}

// StartStream 开始流
func (c *RTMPController) StartStream(ctx echo.Context) error {
	streamID := ctx.Param("stream_id")
	if streamID == "" {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Stream ID is required",
		})
	}

	if err := c.rtmpManager.StartStream(streamID); err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": "Failed to start stream",
			"error":   err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Stream started successfully",
	})
}

// StopStream 停止流
func (c *RTMPController) StopStream(ctx echo.Context) error {
	streamID := ctx.Param("stream_id")
	if streamID == "" {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Stream ID is required",
		})
	}

	if err := c.rtmpManager.StopStream(streamID); err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": "Failed to stop stream",
			"error":   err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Stream stopped successfully",
	})
}

// GetStream 获取流信息
func (c *RTMPController) GetStream(ctx echo.Context) error {
	streamID := ctx.Param("stream_id")
	if streamID == "" {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Stream ID is required",
		})
	}

	stream, exists := c.rtmpManager.GetStream(streamID)
	if !exists {
		return ctx.JSON(http.StatusNotFound, map[string]interface{}{
			"success": false,
			"message": "Stream not found",
		})
	}

	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    stream,
	})
}

// GetActiveStreams 获取所有活跃流
func (c *RTMPController) GetActiveStreams(ctx echo.Context) error {
	streams := c.rtmpManager.GetActiveStreams()

	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    streams,
	})
}

// GetAllStreams 获取所有流
func (c *RTMPController) GetAllStreams(ctx echo.Context) error {
	streams := c.rtmpManager.GetAllStreams()

	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    streams,
	})
}

// DeleteStream 删除流
func (c *RTMPController) DeleteStream(ctx echo.Context) error {
	streamID := ctx.Param("stream_id")
	if streamID == "" {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Stream ID is required",
		})
	}

	if err := c.rtmpManager.DeleteStream(streamID); err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": "Failed to delete stream",
			"error":   err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Stream deleted successfully",
	})
}

// GetStreamStats 获取流统计信息
func (c *RTMPController) GetStreamStats(ctx echo.Context) error {
	stats := c.rtmpManager.GetStats()

	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    stats,
	})
}

// UpdateViewerCount 更新观众数量
func (c *RTMPController) UpdateViewerCount(ctx echo.Context) error {
	streamID := ctx.Param("stream_id")
	if streamID == "" {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Stream ID is required",
		})
	}

	countStr := ctx.QueryParam("count")
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Invalid count parameter",
		})
	}

	c.rtmpManager.UpdateViewerCount(streamID, count)

	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Viewer count updated successfully",
	})
}

// GetStreamURLs 获取流URL
func (c *RTMPController) GetStreamURLs(ctx echo.Context) error {
	streamID := ctx.Param("stream_id")
	if streamID == "" {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Stream ID is required",
		})
	}

	stream, exists := c.rtmpManager.GetStream(streamID)
	if !exists {
		return ctx.JSON(http.StatusNotFound, map[string]interface{}{
			"success": false,
			"message": "Stream not found",
		})
	}

	urls := map[string]interface{}{
		"rtmp_url": stream.RTMPURL,
		"hls_url":  stream.HLSURL,
	}

	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    urls,
	})
}
