package controller

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/silentstar123/catcal-looking/app/database"
	"github.com/silentstar123/catcal-looking/app/models"
	"github.com/silentstar123/catcal-looking/app/services"
	"gorm.io/gorm"
)

type AdminController struct{}

// BanStream 封禁直播间
func (ac *AdminController) BanStream(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)

	// 检查是否为管理员
	if userInfo.Role != "admin" {
		return echo.NewHTTPError(http.StatusForbidden, "只有管理员可以执行此操作")
	}

	streamID := c.Param("id")
	if streamID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "直播流ID不能为空")
	}

	var req struct {
		Reason   string `json:"reason" validate:"required"`
		Duration int    `json:"duration"` // 封禁时长（小时），0表示永久
	}

	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "请求参数错误")
	}

	// 查找直播流
	var stream models.LiveStream
	if err := database.DB.Preload("Streamer").Where("id = ?", streamID).First(&stream).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "直播流不存在")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "数据库错误")
	}

	// 检查是否已经被封禁
	if stream.IsBanned {
		return echo.NewHTTPError(http.StatusBadRequest, "该直播流已经被封禁")
	}

	now := time.Now()
	var expiresAt *time.Time
	if req.Duration > 0 {
		exp := now.Add(time.Duration(req.Duration) * time.Hour)
		expiresAt = &exp
	}

	// 开始事务
	tx := database.DB.Begin()

	// 更新直播流状态
	updates := map[string]interface{}{
		"is_banned":  true,
		"ban_reason": req.Reason,
		"banned_at":  now,
		"banned_by":  userInfo.Account,
		"status":     2, // 设置为已结束
		"ended_at":   now,
	}

	if err := tx.Model(&stream).Updates(updates).Error; err != nil {
		tx.Rollback()
		return echo.NewHTTPError(http.StatusInternalServerError, "更新直播流失败")
	}

	// 创建封禁记录
	streamBan := models.StreamBan{
		StreamID:   stream.ID,
		StreamerID: stream.StreamerID,
		Reason:     req.Reason,
		Duration:   req.Duration,
		BannedBy:   userInfo.Account,
		BannedAt:   now,
		ExpiresAt:  expiresAt,
		IsActive:   true,
	}

	if err := tx.Create(&streamBan).Error; err != nil {
		tx.Rollback()
		return echo.NewHTTPError(http.StatusInternalServerError, "创建封禁记录失败")
	}

	// 提交事务
	tx.Commit()

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":    "直播流封禁成功",
		"stream_id":  stream.ID,
		"reason":     req.Reason,
		"duration":   req.Duration,
		"expires_at": expiresAt,
	})
}

// UnbanStream 解封直播间
func (ac *AdminController) UnbanStream(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)

	// 检查是否为管理员
	if userInfo.Role != "admin" {
		return echo.NewHTTPError(http.StatusForbidden, "只有管理员可以执行此操作")
	}

	streamID := c.Param("id")
	if streamID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "直播流ID不能为空")
	}

	// 查找直播流
	var stream models.LiveStream
	if err := database.DB.Where("id = ?", streamID).First(&stream).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "直播流不存在")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "数据库错误")
	}

	// 检查是否被封禁
	if !stream.IsBanned {
		return echo.NewHTTPError(http.StatusBadRequest, "该直播流未被封禁")
	}

	// 开始事务
	tx := database.DB.Begin()

	// 更新直播流状态
	updates := map[string]interface{}{
		"is_banned":  false,
		"ban_reason": "",
		"banned_at":  nil,
		"banned_by":  "",
	}

	if err := tx.Model(&stream).Updates(updates).Error; err != nil {
		tx.Rollback()
		return echo.NewHTTPError(http.StatusInternalServerError, "更新直播流失败")
	}

	// 更新封禁记录状态
	if err := tx.Model(&models.StreamBan{}).
		Where("stream_id = ? AND is_active = ?", streamID, true).
		Update("is_active", false).Error; err != nil {
		tx.Rollback()
		return echo.NewHTTPError(http.StatusInternalServerError, "更新封禁记录失败")
	}

	// 提交事务
	tx.Commit()

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":   "直播流解封成功",
		"stream_id": stream.ID,
	})
}

// BanStreamer 封禁主播
func (ac *AdminController) BanStreamer(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)

	// 检查是否为管理员
	if userInfo.Role != "admin" {
		return echo.NewHTTPError(http.StatusForbidden, "只有管理员可以执行此操作")
	}

	streamerID := c.Param("id")
	if streamerID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "主播ID不能为空")
	}

	var req struct {
		Reason   string `json:"reason" validate:"required"`
		Duration int    `json:"duration"` // 封禁时长（小时），0表示永久
	}

	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "请求参数错误")
	}

	// 查找主播
	var streamer models.Streamer
	if err := database.DB.Where("id = ?", streamerID).First(&streamer).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "主播不存在")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "数据库错误")
	}

	// 检查是否已经被封禁
	if streamer.IsBanned {
		return echo.NewHTTPError(http.StatusBadRequest, "该主播已经被封禁")
	}

	now := time.Now()
	var expiresAt *time.Time
	if req.Duration > 0 {
		exp := now.Add(time.Duration(req.Duration) * time.Hour)
		expiresAt = &exp
	}

	// 开始事务
	tx := database.DB.Begin()

	// 更新主播状态
	updates := map[string]interface{}{
		"is_banned":  true,
		"ban_reason": req.Reason,
		"banned_at":  now,
		"banned_by":  userInfo.Account,
		"status":     0, // 设置为离线
	}

	if err := tx.Model(&streamer).Updates(updates).Error; err != nil {
		tx.Rollback()
		return echo.NewHTTPError(http.StatusInternalServerError, "更新主播状态失败")
	}

	// 结束该主播的所有直播流
	if err := tx.Model(&models.LiveStream{}).
		Where("streamer_id = ? AND status = ?", streamerID, 1).
		Updates(map[string]interface{}{
			"status":     2,
			"ended_at":   now,
			"is_banned":  true,
			"ban_reason": req.Reason,
			"banned_at":  now,
			"banned_by":  userInfo.Account,
		}).Error; err != nil {
		tx.Rollback()
		return echo.NewHTTPError(http.StatusInternalServerError, "结束直播流失败")
	}

	// 提交事务
	tx.Commit()

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":     "主播封禁成功",
		"streamer_id": streamer.ID,
		"reason":      req.Reason,
		"duration":    req.Duration,
		"expires_at":  expiresAt,
	})
}

// UnbanStreamer 解封主播
func (ac *AdminController) UnbanStreamer(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)

	// 检查是否为管理员
	if userInfo.Role != "admin" {
		return echo.NewHTTPError(http.StatusForbidden, "只有管理员可以执行此操作")
	}

	streamerID := c.Param("id")
	if streamerID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "主播ID不能为空")
	}

	// 查找主播
	var streamer models.Streamer
	if err := database.DB.Where("id = ?", streamerID).First(&streamer).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "主播不存在")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "数据库错误")
	}

	// 检查是否被封禁
	if !streamer.IsBanned {
		return echo.NewHTTPError(http.StatusBadRequest, "该主播未被封禁")
	}

	// 开始事务
	tx := database.DB.Begin()

	// 更新主播状态
	updates := map[string]interface{}{
		"is_banned":  false,
		"ban_reason": "",
		"banned_at":  nil,
		"banned_by":  "",
	}

	if err := tx.Model(&streamer).Updates(updates).Error; err != nil {
		tx.Rollback()
		return echo.NewHTTPError(http.StatusInternalServerError, "更新主播状态失败")
	}

	// 提交事务
	tx.Commit()

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":     "主播解封成功",
		"streamer_id": streamer.ID,
	})
}

// GetBannedStreams 获取被封禁的直播流列表
func (ac *AdminController) GetBannedStreams(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)

	// 检查是否为管理员
	if userInfo.Role != "admin" {
		return echo.NewHTTPError(http.StatusForbidden, "只有管理员可以执行此操作")
	}

	var streams []models.LiveStream
	if err := database.DB.Preload("Streamer").
		Where("is_banned = ?", true).
		Order("banned_at DESC").
		Find(&streams).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "获取封禁直播流失败")
	}

	return c.JSON(http.StatusOK, streams)
}

// GetBannedStreamers 获取被封禁的主播列表
func (ac *AdminController) GetBannedStreamers(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)

	// 检查是否为管理员
	if userInfo.Role != "admin" {
		return echo.NewHTTPError(http.StatusForbidden, "只有管理员可以执行此操作")
	}

	var streamers []models.Streamer
	if err := database.DB.Where("is_banned = ?", true).
		Order("banned_at DESC").
		Find(&streamers).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "获取封禁主播失败")
	}

	return c.JSON(http.StatusOK, streamers)
}

// GetStreamStats 获取直播统计信息
func (ac *AdminController) GetStreamStats(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)

	// 检查是否为管理员
	if userInfo.Role != "admin" {
		return echo.NewHTTPError(http.StatusForbidden, "只有管理员可以执行此操作")
	}

	var stats struct {
		TotalStreams    int64 `json:"total_streams"`
		ActiveStreams   int64 `json:"active_streams"`
		BannedStreams   int64 `json:"banned_streams"`
		TotalStreamers  int64 `json:"total_streamers"`
		ActiveStreamers int64 `json:"active_streamers"`
		BannedStreamers int64 `json:"banned_streamers"`
		TotalViewers    int64 `json:"total_viewers"`
		TotalComments   int64 `json:"total_comments"`
	}

	// 统计直播流
	database.DB.Model(&models.LiveStream{}).Count(&stats.TotalStreams)
	database.DB.Model(&models.LiveStream{}).Where("status = ?", 1).Count(&stats.ActiveStreams)
	database.DB.Model(&models.LiveStream{}).Where("is_banned = ?", true).Count(&stats.BannedStreams)

	// 统计主播
	database.DB.Model(&models.Streamer{}).Count(&stats.TotalStreamers)
	database.DB.Model(&models.Streamer{}).Where("status > ?", 0).Count(&stats.ActiveStreamers)
	database.DB.Model(&models.Streamer{}).Where("is_banned = ?", true).Count(&stats.BannedStreamers)

	// 统计观看者和评论
	database.DB.Model(&models.LiveViewer{}).Count(&stats.TotalViewers)
	database.DB.Model(&models.LiveComment{}).Count(&stats.TotalComments)

	return c.JSON(http.StatusOK, stats)
}
