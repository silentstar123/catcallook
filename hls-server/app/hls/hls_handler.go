package hls

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/labstack/echo/v4"
)

// HLSHandler HLS处理器
type HLSHandler struct {
	storagePath string
	ffmpegPath  string
}

// NewHLSHandler 创建HLS处理器
func NewHLSHandler(storagePath, ffmpegPath string) *HLSHandler {
	return &HLSHandler{
		storagePath: storagePath,
		ffmpegPath:  ffmpegPath,
	}
}

// ServePlaylist 提供播放列表
func (h *HLSHandler) ServePlaylist(c echo.Context) error {
	streamKey := c.Param("stream_key")
	playlistPath := filepath.Join(h.storagePath, "live", streamKey, "index.m3u8")

	// 添加调试信息
	log.Printf("Debug: storagePath=%s, streamKey=%s, fullPath=%s", h.storagePath, streamKey, playlistPath)

	// 检查播放列表文件是否存在
	if _, err := os.Stat(playlistPath); os.IsNotExist(err) {
		log.Printf("Debug: File not found: %s", playlistPath)
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Stream not found",
		})
	}

	// 设置响应头
	c.Response().Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	c.Response().Header().Set("Cache-Control", "no-cache")
	c.Response().Header().Set("Access-Control-Allow-Origin", "*")

	// 提供播放列表文件
	return c.File(playlistPath)
}

// ServeSegment 提供视频片段
func (h *HLSHandler) ServeSegment(c echo.Context) error {
	streamKey := c.Param("stream_key")
	segmentName := c.Param("segment")
	segmentPath := filepath.Join(h.storagePath, "live", streamKey, segmentName)

	// 添加调试信息
	log.Printf("Debug: ServeSegment - streamKey=%s, segmentName=%s, segmentPath=%s", streamKey, segmentName, segmentPath)

	// 检查片段文件是否存在
	if _, err := os.Stat(segmentPath); os.IsNotExist(err) {
		log.Printf("Debug: Segment file not found: %s", segmentPath)
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Segment not found",
		})
	}

	// 设置响应头
	c.Response().Header().Set("Content-Type", "video/MP2T")
	c.Response().Header().Set("Cache-Control", "public, max-age=31536000")
	c.Response().Header().Set("Access-Control-Allow-Origin", "*")

	// 提供视频片段文件
	return c.File(segmentPath)
}

// ServeThumbnail 提供缩略图
func (h *HLSHandler) ServeThumbnail(c echo.Context) error {
	streamKey := c.Param("stream_key")
	thumbnailPath := filepath.Join(h.storagePath, "thumbnails", streamKey+".jpg")

	// 检查缩略图文件是否存在
	if _, err := os.Stat(thumbnailPath); os.IsNotExist(err) {
		// 返回默认缩略图
		return c.File("static/default-thumbnail.jpg")
	}

	// 设置响应头
	c.Response().Header().Set("Content-Type", "image/jpeg")
	c.Response().Header().Set("Cache-Control", "public, max-age=3600")
	c.Response().Header().Set("Access-Control-Allow-Origin", "*")

	// 提供缩略图文件
	return c.File(thumbnailPath)
}
