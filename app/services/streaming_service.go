package services

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/silentstar123/catcal-looking/app/database"
	"github.com/silentstar123/catcal-looking/app/models"
)

// 流媒体服务
type StreamingService struct {
	rtmpPort    int
	hlsPort     int
	storagePath string
	streams     map[string]*Stream
	mutex       sync.RWMutex
	ffmpegPath  string
}

// 直播流
type Stream struct {
	ID          string
	StreamKey   string
	Title       string
	Status      int // 0: 准备中, 1: 直播中, 2: 已结束
	RTMPURL     string
	HLSURL      string
	ViewerCount int
	StartTime   time.Time
	EndTime     time.Time
	FFmpegCmd   *exec.Cmd
	IsActive    bool
}

// 流媒体配置
type StreamConfig struct {
	RTMPPort    int    `json:"rtmp_port"`
	HLSPort     int    `json:"hls_port"`
	StoragePath string `json:"storage_path"`
	FFmpegPath  string `json:"ffmpeg_path"`
}

// 创建新的流媒体服务
func NewStreamingService(config StreamConfig) *StreamingService {
	// 确保存储目录存在
	os.MkdirAll(config.StoragePath, 0755)
	os.MkdirAll(filepath.Join(config.StoragePath, "live"), 0755)
	os.MkdirAll(filepath.Join(config.StoragePath, "thumbnails"), 0755)

	return &StreamingService{
		rtmpPort:    config.RTMPPort,
		hlsPort:     config.HLSPort,
		storagePath: config.StoragePath,
		streams:     make(map[string]*Stream),
		ffmpegPath:  config.FFmpegPath,
	}
}

// 开始直播流
func (s *StreamingService) StartStream(streamID, streamKey, title string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// 检查流是否已存在
	if _, exists := s.streams[streamID]; exists {
		return fmt.Errorf("stream %s already exists", streamID)
	}

	// 创建流对象
	stream := &Stream{
		ID:        streamID,
		StreamKey: streamKey,
		Title:     title,
		Status:    1, // 直播中
		RTMPURL:   fmt.Sprintf("rtmp://localhost:%d/live/%s", s.rtmpPort, streamKey),
		HLSURL:    fmt.Sprintf("http://localhost:%d/live/%s.m3u8", s.hlsPort, streamKey),
		StartTime: time.Now(),
		IsActive:  true,
	}

	// 启动FFmpeg转换
	if err := s.startFFmpeg(stream); err != nil {
		return fmt.Errorf("failed to start FFmpeg: %v", err)
	}

	// 保存到内存
	s.streams[streamID] = stream

	// 更新数据库状态
	if err := s.updateStreamStatus(streamID, 1); err != nil {
		log.Printf("Failed to update stream status: %v", err)
	}

	log.Printf("Stream started: %s (%s)", streamID, title)
	return nil
}

// 停止直播流
func (s *StreamingService) StopStream(streamID string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	stream, exists := s.streams[streamID]
	if !exists {
		return fmt.Errorf("stream %s not found", streamID)
	}

	// 停止FFmpeg
	if stream.FFmpegCmd != nil && stream.FFmpegCmd.Process != nil {
		stream.FFmpegCmd.Process.Kill()
	}

	// 更新状态
	stream.Status = 2 // 已结束
	stream.EndTime = time.Now()
	stream.IsActive = false

	// 更新数据库状态
	if err := s.updateStreamStatus(streamID, 2); err != nil {
		log.Printf("Failed to update stream status: %v", err)
	}

	// 从内存中移除
	delete(s.streams, streamID)

	log.Printf("Stream stopped: %s", streamID)
	return nil
}

// 启动FFmpeg转换
func (s *StreamingService) startFFmpeg(stream *Stream) error {
	// 创建输出目录
	outputDir := filepath.Join(s.storagePath, "live", stream.StreamKey)
	os.MkdirAll(outputDir, 0755)

	// 构建FFmpeg命令
	args := []string{
		"-i", stream.RTMPURL,
		"-c:v", "libx264", // 视频编码器
		"-preset", "ultrafast", // 编码预设
		"-tune", "zerolatency", // 低延迟调优
		"-c:a", "aac", // 音频编码器
		"-b:v", "1000k", // 视频比特率
		"-b:a", "128k", // 音频比特率
		"-f", "hls", // 输出格式
		"-hls_time", "2", // 分段时间
		"-hls_list_size", "6", // 播放列表大小
		"-hls_flags", "delete_segments", // 删除旧片段
		"-hls_segment_filename", filepath.Join(outputDir, "segment_%03d.ts"),
		filepath.Join(outputDir, "playlist.m3u8"),
	}

	// 执行FFmpeg命令
	cmd := exec.Command(s.ffmpegPath, args...)
	cmd.Dir = outputDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start FFmpeg: %v", err)
	}

	stream.FFmpegCmd = cmd

	// 启动监控协程
	go s.monitorFFmpeg(stream)

	return nil
}

// 监控FFmpeg进程
func (s *StreamingService) monitorFFmpeg(stream *Stream) {
	stream.FFmpegCmd.Wait()

	// FFmpeg进程结束，更新状态
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if stream.IsActive {
		stream.Status = 2
		stream.EndTime = time.Now()
		stream.IsActive = false

		// 更新数据库
		s.updateStreamStatus(stream.ID, 2)
	}
}

// 获取流信息
func (s *StreamingService) GetStream(streamID string) (*Stream, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	stream, exists := s.streams[streamID]
	return stream, exists
}

// 获取所有活跃流
func (s *StreamingService) GetActiveStreams() []*Stream {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var activeStreams []*Stream
	for _, stream := range s.streams {
		if stream.IsActive {
			activeStreams = append(activeStreams, stream)
		}
	}

	return activeStreams
}

// 更新观众数量
func (s *StreamingService) UpdateViewerCount(streamID string, count int) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if stream, exists := s.streams[streamID]; exists {
		stream.ViewerCount = count
	}
}

// 更新数据库中的流状态
func (s *StreamingService) updateStreamStatus(streamID string, status int) error {
	var stream models.LiveStream
	if err := database.DB.Where("id = ?", streamID).First(&stream).Error; err != nil {
		return err
	}

	updates := map[string]interface{}{
		"status": status,
	}

	if status == 1 { // 开始直播
		updates["started_at"] = time.Now()
	} else if status == 2 { // 结束直播
		updates["ended_at"] = time.Now()
	}

	return database.DB.Model(&stream).Updates(updates).Error
}

// 生成缩略图
func (s *StreamingService) GenerateThumbnail(streamID string) error {
	stream, exists := s.GetStream(streamID)
	if !exists {
		return fmt.Errorf("stream %s not found", streamID)
	}

	// 使用FFmpeg生成缩略图
	thumbnailPath := filepath.Join(s.storagePath, "thumbnails", streamID+".jpg")
	args := []string{
		"-i", stream.RTMPURL,
		"-ss", "00:00:01", // 从1秒开始
		"-vframes", "1", // 只取一帧
		"-q:v", "2", // 高质量
		thumbnailPath,
	}

	cmd := exec.Command(s.ffmpegPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

// 获取流媒体统计信息
func (s *StreamingService) GetStats() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	stats := map[string]interface{}{
		"total_streams":  len(s.streams),
		"active_streams": 0,
		"total_viewers":  0,
		"rtmp_port":      s.rtmpPort,
		"hls_port":       s.hlsPort,
		"storage_path":   s.storagePath,
	}

	for _, stream := range s.streams {
		if stream.IsActive {
			stats["active_streams"] = stats["active_streams"].(int) + 1
			stats["total_viewers"] = stats["total_viewers"].(int) + stream.ViewerCount
		}
	}

	return stats
}
