package controller

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/silentstar123/catcal-looking/app/database"
	"github.com/silentstar123/catcal-looking/app/models"
	"github.com/silentstar123/catcal-looking/app/rtmp"
	"github.com/silentstar123/catcal-looking/app/services"
	"gorm.io/gorm"
)

type LiveController struct {
	rtmpManager *rtmp.RTMPManager
}

func NewLiveController(rtmpManager *rtmp.RTMPManager) *LiveController {
	return &LiveController{
		rtmpManager: rtmpManager,
	}
}

type CreateStreamRequest struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Tags        string `json:"tags"`
}

type RegisterStreamerRequest struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Tags        string `json:"tags"`
}

type StreamResponse struct {
	ID          uint       `json:"id"`
	StreamKey   string     `json:"stream_key"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      int        `json:"status"`
	ViewerCount int        `json:"viewer_count"`
	StartedAt   *time.Time `json:"started_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

func (lc *LiveController) CreateStream(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)

	var req CreateStreamRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}

	// Check if user is a streamer
	var streamer models.Streamer
	if err := database.DB.Where("account = ?", userInfo.Account).First(&streamer).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusForbidden, "User is not a streamer")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Database error")
	}

	// Generate stream key
	streamKey := generateStreamKey()

	// Create live stream
	stream := models.LiveStream{
		StreamerID:  streamer.ID,
		StreamKey:   streamKey,
		Title:       req.Title,
		Description: req.Description,
		Status:      0, // 准备中
	}

	if err := database.DB.Create(&stream).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to create stream")
	}

	response := StreamResponse{
		ID:          stream.ID,
		StreamKey:   stream.StreamKey,
		Title:       stream.Title,
		Description: stream.Description,
		Status:      stream.Status,
		ViewerCount: stream.ViewerCount,
		StartedAt:   stream.StartedAt,
		CreatedAt:   stream.CreatedAt,
	}

	return c.JSON(http.StatusCreated, response)
}

func (lc *LiveController) RegisterStreamer(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)

	var req RegisterStreamerRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}

	// Check if user is already a streamer
	var existingStreamer models.Streamer
	if err := database.DB.Where("account = ?", userInfo.Account).First(&existingStreamer).Error; err == nil {
		return echo.NewHTTPError(http.StatusConflict, "User is already a streamer")
	}

	// Create new streamer
	streamer := models.Streamer{
		UserID:      0, // We'll use account instead of user_id
		Account:     userInfo.Account,
		Title:       req.Title,
		Description: req.Description,
		Category:    req.Category,
		Tags:        req.Tags,
		Status:      1, // Active
	}

	if err := database.DB.Create(&streamer).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to create streamer")
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message":  "Streamer registered successfully",
		"streamer": streamer,
	})
}

func (lc *LiveController) GetMyStreams(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)

	// First get the streamer by account
	var streamer models.Streamer
	if err := database.DB.Where("account = ?", userInfo.Account).First(&streamer).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusForbidden, "User is not a streamer")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Database error")
	}

	var streams []models.LiveStream
	if err := database.DB.Preload("Streamer").Where("streamer_id = ?", streamer.ID).Order("created_at DESC").Find(&streams).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to get streams")
	}

	var responses []StreamResponse
	for _, stream := range streams {
		response := StreamResponse{
			ID:          stream.ID,
			StreamKey:   stream.StreamKey,
			Title:       stream.Title,
			Description: stream.Description,
			Status:      stream.Status,
			ViewerCount: stream.ViewerCount,
			StartedAt:   stream.StartedAt,
			CreatedAt:   stream.CreatedAt,
		}
		responses = append(responses, response)
	}

	return c.JSON(http.StatusOK, responses)
}

func (lc *LiveController) GetLiveStreams(c echo.Context) error {
	var streams []models.LiveStream
	if err := database.DB.Preload("Streamer").Where("status = ?", 1).Order("viewer_count DESC").Find(&streams).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to get live streams")
	}

	return c.JSON(http.StatusOK, streams)
}

func (lc *LiveController) GetStreamByID(c echo.Context) error {
	streamID := c.Param("id")

	var stream models.LiveStream
	if err := database.DB.Preload("Streamer").First(&stream, streamID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "Stream not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Database error")
	}

	return c.JSON(http.StatusOK, stream)
}

func (lc *LiveController) StartStream(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)
	streamID := c.Param("id")

	var stream models.LiveStream
	if err := database.DB.Preload("Streamer").First(&stream, streamID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "Stream not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Database error")
	}

	// Check if user owns this stream
	if stream.Streamer.Account != userInfo.Account {
		return echo.NewHTTPError(http.StatusForbidden, "Not authorized to start this stream")
	}

	// Check if stream is already live
	if stream.Status == 1 {
		return echo.NewHTTPError(http.StatusBadRequest, "Stream is already live")
	}

	// Update stream status
	now := time.Now()
	stream.Status = 1 // 直播中
	stream.StartedAt = &now

	if err := database.DB.Save(&stream).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to start stream")
	}

	// Update streamer status
	if err := database.DB.Model(&stream.Streamer).Update("status", 2).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to update streamer status")
	}

	// 启动RTMP流转换
	if lc.rtmpManager != nil {
		// 创建RTMP流
		if err := lc.rtmpManager.CreateStream(stream.StreamKey, stream.StreamKey, stream.Title); err != nil {
			log.Printf("Failed to create RTMP stream: %v", err)
		}
		// 启动RTMP流
		if err := lc.rtmpManager.StartStream(stream.StreamKey); err != nil {
			log.Printf("Failed to start RTMP stream: %v", err)
		}
	}

	// 返回推流信息
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "直播开始成功！现在可以开始推流了",
		"stream":  stream,
		"streaming_info": map[string]interface{}{
			"rtmp_url":   fmt.Sprintf("rtmp://localhost:1936/live/%s", stream.StreamKey),
			"stream_key": stream.StreamKey,
			"push_url":   fmt.Sprintf("rtmp://localhost:1936/live/%s", stream.StreamKey),
			"play_url":   fmt.Sprintf("rtmp://localhost:1936/live/%s", stream.StreamKey),
			"hls_url":    fmt.Sprintf("http://localhost:8088/live/%s/index.m3u8", stream.StreamKey),
			"player_url": fmt.Sprintf("http://localhost:8085/static/player.html?stream_key=%s", stream.StreamKey),
		},
		"instructions": map[string]interface{}{
			"obs_studio": "在OBS Studio中设置推流地址为上述rtmp_url",
			"ffmpeg":     "使用FFmpeg推流到上述rtmp_url",
			"viewers":    "观众可以通过player_url观看直播",
		},
	})
}

func (lc *LiveController) EndStream(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)
	streamID := c.Param("id")

	var stream models.LiveStream
	if err := database.DB.Preload("Streamer").First(&stream, streamID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "Stream not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Database error")
	}

	// Check if user owns this stream
	if stream.Streamer.Account != userInfo.Account {
		return echo.NewHTTPError(http.StatusForbidden, "Not authorized to end this stream")
	}

	// Calculate duration
	var duration int
	if stream.StartedAt != nil {
		duration = int(time.Since(*stream.StartedAt).Seconds())
	}

	// Update stream status
	now := time.Now()
	stream.Status = 2 // 已结束
	stream.EndedAt = &now
	stream.Duration = duration

	if err := database.DB.Save(&stream).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to end stream")
	}

	// Update streamer status
	if err := database.DB.Model(&stream.Streamer).Update("status", 0).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to update streamer status")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Stream ended successfully",
		"stream":  stream,
	})
}

func (lc *LiveController) JoinStream(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)
	streamID := c.Param("id")

	var stream models.LiveStream
	if err := database.DB.First(&stream, streamID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "Stream not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Database error")
	}

	// Check if stream is live
	if stream.Status != 1 {
		return echo.NewHTTPError(http.StatusBadRequest, "Stream is not live")
	}

	// Create or update viewer record
	var viewer models.LiveViewer
	err := database.DB.Where("stream_id = ? AND account = ?", streamID, userInfo.Account).First(&viewer).Error
	if err == gorm.ErrRecordNotFound {
		// Create new viewer record
		viewer = models.LiveViewer{
			StreamID: stream.ID,
			UserID:   0, // We'll use account instead
			Account:  userInfo.Account,
			JoinedAt: time.Now(),
		}
		if err := database.DB.Create(&viewer).Error; err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "Failed to join stream")
		}
	} else if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Database error")
	} else {
		// Update existing viewer record
		viewer.LeftAt = nil
		if err := database.DB.Save(&viewer).Error; err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "Failed to update viewer record")
		}
	}

	// Increment viewer count
	if err := database.DB.Model(&stream).Update("viewer_count", gorm.Expr("viewer_count + 1")).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to update viewer count")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Joined stream successfully",
		"stream":  stream,
	})
}

func (lc *LiveController) LeaveStream(c echo.Context) error {
	userInfo := c.Get("user_info").(*services.UserInfo)
	streamID := c.Param("id")

	var viewer models.LiveViewer
	if err := database.DB.Where("stream_id = ? AND account = ?", streamID, userInfo.Account).First(&viewer).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "Viewer record not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Database error")
	}

	// Update viewer record
	now := time.Now()
	viewer.LeftAt = &now
	viewer.Duration = int(now.Sub(viewer.JoinedAt).Seconds())

	if err := database.DB.Save(&viewer).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to update viewer record")
	}

	// Decrement viewer count
	if err := database.DB.Model(&models.LiveStream{}).Where("id = ?", streamID).Update("viewer_count", gorm.Expr("viewer_count - 1")).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to update viewer count")
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Left stream successfully",
	})
}

// Helper function to generate stream key
func generateStreamKey() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
