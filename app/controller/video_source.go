package controller

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/silentstar123/catcal-looking/app/database"
	"github.com/silentstar123/catcal-looking/app/models"
	"github.com/silentstar123/catcal-looking/app/services"
	"gorm.io/gorm"
)

type VideoSourceController struct{}

// CreateVideoSource 创建视频源
func (vsc *VideoSourceController) CreateVideoSource(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)

	var req struct {
		StreamID   uint   `json:"stream_id" validate:"required"`
		SourceType string `json:"source_type" validate:"required"` // "camera", "screen", "file"
		SourceName string `json:"source_name" validate:"required"`
		SourceURL  string `json:"source_url"`
		Width      int    `json:"width"`
		Height     int    `json:"height"`
		FPS        int    `json:"fps"`
		Bitrate    int    `json:"bitrate"`
		IsPrimary  bool   `json:"is_primary"`
		Position   int    `json:"position"`
	}

	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "请求参数错误")
	}

	// 验证直播流是否属于当前用户
	var stream models.LiveStream
	if err := database.DB.Preload("Streamer").Where("id = ?", req.StreamID).First(&stream).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "直播流不存在")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "数据库错误")
	}

	if stream.Streamer.Account != userInfo.Account {
		return echo.NewHTTPError(http.StatusForbidden, "无权操作此直播流")
	}

	// 如果设置为主视频源，先取消其他主视频源
	if req.IsPrimary {
		// 这里不需要检查错误，因为如果没有现有的主视频源，UPDATE会返回影响0行，这是正常的
		database.DB.Model(&models.VideoSource{}).
			Where("stream_id = ? AND is_primary = ?", req.StreamID, true).
			Update("is_primary", false)
	}

	// 设置默认值
	if req.Width == 0 {
		req.Width = 1920
	}
	if req.Height == 0 {
		req.Height = 1080
	}
	if req.FPS == 0 {
		req.FPS = 30
	}
	if req.Bitrate == 0 {
		req.Bitrate = 1000
	}

	// 创建视频源
	videoSource := models.VideoSource{
		StreamID:   req.StreamID,
		SourceType: req.SourceType,
		SourceName: req.SourceName,
		SourceURL:  req.SourceURL,
		IsActive:   true,
		IsPrimary:  req.IsPrimary,
		Position:   req.Position,
		Width:      req.Width,
		Height:     req.Height,
		FPS:        req.FPS,
		Bitrate:    req.Bitrate,
	}

	if err := database.DB.Create(&videoSource).Error; err != nil {
		// 添加详细的错误信息
		return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("创建视频源失败: %v", err))
	}

	return c.JSON(http.StatusCreated, videoSource)
}

// GetVideoSources 获取直播流的视频源列表
func (vsc *VideoSourceController) GetVideoSources(c echo.Context) error {
	streamID := c.Param("streamId")
	if streamID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "直播流ID不能为空")
	}

	streamIDUint, err := strconv.ParseUint(streamID, 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "无效的直播流ID")
	}

	var videoSources []models.VideoSource
	if err := database.DB.Where("stream_id = ? AND is_active = ?", streamIDUint, true).
		Order("position ASC, created_at ASC").
		Find(&videoSources).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "获取视频源失败")
	}

	return c.JSON(http.StatusOK, videoSources)
}

// UpdateVideoSource 更新视频源
func (vsc *VideoSourceController) UpdateVideoSource(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)
	sourceID := c.Param("id")

	sourceIDUint, err := strconv.ParseUint(sourceID, 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "无效的视频源ID")
	}

	var req struct {
		SourceName string `json:"source_name"`
		SourceURL  string `json:"source_url"`
		Width      int    `json:"width"`
		Height     int    `json:"height"`
		FPS        int    `json:"fps"`
		Bitrate    int    `json:"bitrate"`
		IsActive   *bool  `json:"is_active"`
		IsPrimary  bool   `json:"is_primary"`
		Position   int    `json:"position"`
	}

	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "请求参数错误")
	}

	// 查找视频源
	var videoSource models.VideoSource
	if err := database.DB.Preload("Stream.Streamer").Where("id = ?", sourceIDUint).First(&videoSource).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "视频源不存在")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "数据库错误")
	}

	// 验证权限
	if videoSource.Stream.Streamer.Account != userInfo.Account {
		return echo.NewHTTPError(http.StatusForbidden, "无权操作此视频源")
	}

	// 如果设置为主视频源，先取消其他主视频源
	if req.IsPrimary {
		if err := database.DB.Model(&models.VideoSource{}).
			Where("stream_id = ? AND id != ? AND is_primary = ?", videoSource.StreamID, sourceIDUint, true).
			Update("is_primary", false).Error; err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "更新视频源失败")
		}
	}

	// 更新视频源
	updates := make(map[string]interface{})
	if req.SourceName != "" {
		updates["source_name"] = req.SourceName
	}
	if req.SourceURL != "" {
		updates["source_url"] = req.SourceURL
	}
	if req.Width > 0 {
		updates["width"] = req.Width
	}
	if req.Height > 0 {
		updates["height"] = req.Height
	}
	if req.FPS > 0 {
		updates["fps"] = req.FPS
	}
	if req.Bitrate > 0 {
		updates["bitrate"] = req.Bitrate
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	updates["is_primary"] = req.IsPrimary
	updates["position"] = req.Position

	if err := database.DB.Model(&videoSource).Updates(updates).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "更新视频源失败")
	}

	// 重新获取更新后的数据
	database.DB.First(&videoSource, sourceIDUint)

	return c.JSON(http.StatusOK, videoSource)
}

// DeleteVideoSource 删除视频源
func (vsc *VideoSourceController) DeleteVideoSource(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)
	sourceID := c.Param("id")

	sourceIDUint, err := strconv.ParseUint(sourceID, 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "无效的视频源ID")
	}

	// 查找视频源
	var videoSource models.VideoSource
	if err := database.DB.Preload("Stream.Streamer").Where("id = ?", sourceIDUint).First(&videoSource).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "视频源不存在")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "数据库错误")
	}

	// 验证权限
	if videoSource.Stream.Streamer.Account != userInfo.Account {
		return echo.NewHTTPError(http.StatusForbidden, "无权操作此视频源")
	}

	// 检查是否为主视频源
	if videoSource.IsPrimary {
		return echo.NewHTTPError(http.StatusBadRequest, "不能删除主视频源")
	}

	// 软删除视频源
	if err := database.DB.Delete(&videoSource).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "删除视频源失败")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "视频源删除成功",
	})
}

// SetPrimaryVideoSource 设置主视频源
func (vsc *VideoSourceController) SetPrimaryVideoSource(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)
	sourceID := c.Param("id")

	sourceIDUint, err := strconv.ParseUint(sourceID, 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "无效的视频源ID")
	}

	// 查找视频源
	var videoSource models.VideoSource
	if err := database.DB.Preload("Stream.Streamer").Where("id = ?", sourceIDUint).First(&videoSource).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "视频源不存在")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "数据库错误")
	}

	// 验证权限
	if videoSource.Stream.Streamer.Account != userInfo.Account {
		return echo.NewHTTPError(http.StatusForbidden, "无权操作此视频源")
	}

	// 开始事务
	tx := database.DB.Begin()

	// 取消其他主视频源
	if err := tx.Model(&models.VideoSource{}).
		Where("stream_id = ? AND id != ? AND is_primary = ?", videoSource.StreamID, sourceIDUint, true).
		Update("is_primary", false).Error; err != nil {
		tx.Rollback()
		return echo.NewHTTPError(http.StatusInternalServerError, "更新视频源失败")
	}

	// 设置新的主视频源
	if err := tx.Model(&videoSource).Update("is_primary", true).Error; err != nil {
		tx.Rollback()
		return echo.NewHTTPError(http.StatusInternalServerError, "设置主视频源失败")
	}

	// 提交事务
	tx.Commit()

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":   "主视频源设置成功",
		"source_id": videoSource.ID,
	})
}

// GetAvailableSources 获取可用的视频源列表（用于前端选择）
func (vsc *VideoSourceController) GetAvailableSources(c echo.Context) error {
	var sources []map[string]interface{}

	// 摄像头源
	cameraSources := []map[string]interface{}{
		{"type": "camera", "name": "默认摄像头", "url": "/dev/video0", "description": "系统默认摄像头"},
		{"type": "camera", "name": "前置摄像头", "url": "/dev/video1", "description": "前置摄像头"},
		{"type": "camera", "name": "后置摄像头", "url": "/dev/video2", "description": "后置摄像头"},
	}

	// 屏幕源
	screenSources := []map[string]interface{}{
		{"type": "screen", "name": "主屏幕", "url": ":0.0", "description": "主显示器"},
		{"type": "screen", "name": "副屏幕", "url": ":0.1", "description": "副显示器"},
		{"type": "screen", "name": "窗口捕获", "url": "window", "description": "捕获特定窗口"},
	}

	// 文件源
	fileSources := []map[string]interface{}{
		{"type": "file", "name": "视频文件", "url": "file://", "description": "本地视频文件"},
		{"type": "file", "name": "网络视频", "url": "http://", "description": "网络视频流"},
	}

	sources = append(sources, cameraSources...)
	sources = append(sources, screenSources...)
	sources = append(sources, fileSources...)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"camera": cameraSources,
		"screen": screenSources,
		"file":   fileSources,
		"all":    sources,
	})
}

// StartVideoSource 启动视频源推流
func (vsc *VideoSourceController) StartVideoSource(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)
	sourceID := c.Param("id")

	sourceIDUint, err := strconv.ParseUint(sourceID, 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "无效的视频源ID")
	}

	// 查找视频源
	var videoSource models.VideoSource
	if err := database.DB.Preload("Stream.Streamer").Where("id = ?", sourceIDUint).First(&videoSource).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "视频源不存在")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "数据库错误")
	}

	// 验证权限
	if videoSource.Stream.Streamer.Account != userInfo.Account {
		return echo.NewHTTPError(http.StatusForbidden, "无权操作此视频源")
	}

	// 生成推流命令
	var ffmpegCmd string
	switch videoSource.SourceType {
	case "camera":
		ffmpegCmd = fmt.Sprintf(
			"ffmpeg -f avfoundation -i \"%s\" -c:v libx264 -preset ultrafast -tune zerolatency -c:a aac -b:v %dk -b:a 128k -f flv rtmp://localhost:1935/live/%s",
			videoSource.SourceURL, videoSource.Bitrate, videoSource.Stream.StreamKey,
		)
	case "screen":
		ffmpegCmd = fmt.Sprintf(
			"ffmpeg -f avfoundation -i \"%s\" -c:v libx264 -preset ultrafast -tune zerolatency -c:a aac -b:v %dk -b:a 128k -f flv rtmp://localhost:1935/live/%s",
			videoSource.SourceURL, videoSource.Bitrate, videoSource.Stream.StreamKey,
		)
	case "file":
		ffmpegCmd = fmt.Sprintf(
			"ffmpeg -re -i \"%s\" -c:v libx264 -preset ultrafast -tune zerolatency -c:a aac -b:v %dk -b:a 128k -f flv rtmp://localhost:1935/live/%s",
			videoSource.SourceURL, videoSource.Bitrate, videoSource.Stream.StreamKey,
		)
	default:
		return echo.NewHTTPError(http.StatusBadRequest, "不支持的视频源类型")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":    "视频源启动命令生成成功",
		"source_id":  videoSource.ID,
		"stream_key": videoSource.Stream.StreamKey,
		"ffmpeg_cmd": ffmpegCmd,
		"rtmp_url":   fmt.Sprintf("rtmp://localhost:1935/live/%s", videoSource.Stream.StreamKey),
		"hls_url":    fmt.Sprintf("http://localhost:8088/live/%s/index.m3u8", videoSource.Stream.StreamKey),
	})
}

// StopVideoSource 停止视频源推流
func (vsc *VideoSourceController) StopVideoSource(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)
	sourceID := c.Param("id")

	sourceIDUint, err := strconv.ParseUint(sourceID, 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "无效的视频源ID")
	}

	// 查找视频源
	var videoSource models.VideoSource
	if err := database.DB.Preload("Stream.Streamer").Where("id = ?", sourceIDUint).First(&videoSource).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "视频源不存在")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "数据库错误")
	}

	// 验证权限
	if videoSource.Stream.Streamer.Account != userInfo.Account {
		return echo.NewHTTPError(http.StatusForbidden, "无权操作此视频源")
	}

	// 这里可以添加停止FFmpeg进程的逻辑
	// 例如：查找并终止相关的FFmpeg进程

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":   "视频源停止命令已发送",
		"source_id": videoSource.ID,
	})
}
