package rtmp

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
)

// RTMPManager RTMP服务器管理器
type RTMPManager struct {
	rtmpServer    *RTMPServer
	rtmpPort      int
	hlsPort       int
	storagePath   string
	ffmpegPath    string
	streams       map[string]*StreamInfo
	autoConverter *AutoHLSConverter
	mutex         sync.RWMutex
}

// StreamInfo 流信息
type StreamInfo struct {
	ID          string    `json:"id"`
	StreamKey   string    `json:"stream_key"`
	Title       string    `json:"title"`
	Status      int       `json:"status"` // 0: 准备中, 1: 直播中, 2: 已结束
	RTMPURL     string    `json:"rtmp_url"`
	HLSURL      string    `json:"hls_url"`
	ViewerCount int       `json:"viewer_count"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	IsActive    bool      `json:"is_active"`
	FFmpegCmd   *exec.Cmd `json:"-"`
}

// NewRTMPManager 创建新的RTMP管理器
func NewRTMPManager(rtmpPort, hlsPort int, storagePath, ffmpegPath string) *RTMPManager {
	// 确保存储目录存在
	os.MkdirAll(storagePath, 0755)
	os.MkdirAll(filepath.Join(storagePath, "live"), 0755)
	os.MkdirAll(filepath.Join(storagePath, "thumbnails"), 0755)

	// 创建自动HLS转换器
	autoConverter := NewAutoHLSConverter(ffmpegPath, storagePath, hlsPort)

	return &RTMPManager{
		rtmpServer:    NewRTMPServer(rtmpPort),
		rtmpPort:      rtmpPort,
		hlsPort:       hlsPort,
		storagePath:   storagePath,
		ffmpegPath:    ffmpegPath,
		streams:       make(map[string]*StreamInfo),
		autoConverter: autoConverter,
	}
}

// Start 启动RTMP管理器
func (m *RTMPManager) Start() error {
	// 设置RTMP服务器回调
	m.rtmpServer.SetCallback(m)

	// 启动RTMP服务器
	if err := m.rtmpServer.Start(); err != nil {
		return fmt.Errorf("failed to start RTMP server: %v", err)
	}

	// 启动HLS服务器
	go m.startHLSServer()

	// 启动自动HLS转换器清理协程
	m.autoConverter.StartCleanupRoutine()

	log.Printf("RTMP manager started successfully")
	return nil
}

// Stop 停止RTMP管理器
func (m *RTMPManager) Stop() error {
	// 停止所有流
	m.mutex.Lock()
	for _, stream := range m.streams {
		if stream.IsActive {
			m.stopStreamInternal(stream.ID)
		}
	}
	m.mutex.Unlock()

	// 停止RTMP服务器
	return m.rtmpServer.Stop()
}

// startHLSServer 启动HLS服务器
func (m *RTMPManager) startHLSServer() {
	e := echo.New()

	// 设置静态文件服务
	e.Static("/live", filepath.Join(m.storagePath, "live"))
	e.Static("/thumbnails", filepath.Join(m.storagePath, "thumbnails"))

	// 添加CORS中间件
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Response().Header().Set("Access-Control-Allow-Origin", "*")
			c.Response().Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Response().Header().Set("Access-Control-Allow-Headers", "*")
			return next(c)
		}
	})

	// 启动HLS服务器
	serverAddr := fmt.Sprintf(":%d", m.hlsPort)
	log.Printf("HLS server started on port %d", m.hlsPort)
	if err := e.Start(serverAddr); err != nil && err != http.ErrServerClosed {
		log.Printf("HLS server error: %v", err)
	}
}

// CreateStream 创建流
func (m *RTMPManager) CreateStream(streamID, streamKey, title string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// 检查流是否已存在
	if _, exists := m.streams[streamID]; exists {
		return fmt.Errorf("stream %s already exists", streamID)
	}

	// 创建流信息
	stream := &StreamInfo{
		ID:        streamID,
		StreamKey: streamKey,
		Title:     title,
		Status:    0, // 准备中
		RTMPURL:   fmt.Sprintf("rtmp://localhost:%d/live/%s", m.rtmpPort, streamKey),
		HLSURL:    fmt.Sprintf("http://localhost:%d/live/%s/index.m3u8", m.hlsPort, streamKey),
		StartTime: time.Now(),
		IsActive:  false,
	}

	m.streams[streamID] = stream

	log.Printf("Stream created: %s (%s)", streamID, title)
	return nil
}

// StartStream 开始流
func (m *RTMPManager) StartStream(streamID string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	stream, exists := m.streams[streamID]
	if !exists {
		return fmt.Errorf("stream %s not found", streamID)
	}

	if stream.IsActive {
		return fmt.Errorf("stream %s is already active", streamID)
	}

	// 启动FFmpeg转换
	if err := m.startFFmpeg(stream); err != nil {
		return fmt.Errorf("failed to start FFmpeg: %v", err)
	}

	// 更新状态
	stream.Status = 1 // 直播中
	stream.IsActive = true
	stream.StartTime = time.Now()

	log.Printf("Stream started: %s", streamID)
	return nil
}

// OnRTMPStreamStarted RTMP流开始时的回调
func (m *RTMPManager) OnStreamStarted(streamKey string) {
	log.Printf("检测到RTMP推流开始: %s", streamKey)

	// 自动启动HLS转换器
	if err := m.autoConverter.StartConverter(streamKey); err != nil {
		log.Printf("自动启动HLS转换器失败: %s, 错误: %v", streamKey, err)
	} else {
		log.Printf("HLS转换器已自动启动: %s", streamKey)
	}
}

// OnRTMPStreamStopped RTMP流停止时的回调
func (m *RTMPManager) OnStreamStopped(streamKey string) {
	log.Printf("检测到RTMP推流停止: %s", streamKey)

	// 停止HLS转换器
	if err := m.autoConverter.StopConverter(streamKey); err != nil {
		log.Printf("停止HLS转换器失败: %s, 错误: %v", streamKey, err)
	} else {
		log.Printf("HLS转换器已停止: %s", streamKey)
	}
}

// StopStream 停止流
func (m *RTMPManager) StopStream(streamID string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	return m.stopStreamInternal(streamID)
}

// stopStreamInternal 内部停止流方法
func (m *RTMPManager) stopStreamInternal(streamID string) error {
	stream, exists := m.streams[streamID]
	if !exists {
		return fmt.Errorf("stream %s not found", streamID)
	}

	if !stream.IsActive {
		return fmt.Errorf("stream %s is not active", streamID)
	}

	// 停止FFmpeg
	if stream.FFmpegCmd != nil && stream.FFmpegCmd.Process != nil {
		stream.FFmpegCmd.Process.Kill()
	}

	// 更新状态
	stream.Status = 2 // 已结束
	stream.EndTime = time.Now()
	stream.IsActive = false

	log.Printf("Stream stopped: %s", streamID)
	return nil
}

// startFFmpeg 启动FFmpeg转换
func (m *RTMPManager) startFFmpeg(stream *StreamInfo) error {
	// 创建输出目录
	outputDir := filepath.Join(m.storagePath, "live", stream.StreamKey)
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
		filepath.Join(outputDir, "index.m3u8"),
	}

	// 执行FFmpeg命令
	cmd := exec.Command(m.ffmpegPath, args...)
	cmd.Dir = outputDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start FFmpeg: %v", err)
	}

	stream.FFmpegCmd = cmd

	// 启动监控协程
	go m.monitorFFmpeg(stream)

	return nil
}

// monitorFFmpeg 监控FFmpeg进程
func (m *RTMPManager) monitorFFmpeg(stream *StreamInfo) {
	stream.FFmpegCmd.Wait()

	// FFmpeg进程结束，更新状态
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if stream.IsActive {
		stream.Status = 2
		stream.EndTime = time.Now()
		stream.IsActive = false
	}
}

// GetStream 获取流信息
func (m *RTMPManager) GetStream(streamID string) (*StreamInfo, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	stream, exists := m.streams[streamID]
	return stream, exists
}

// GetActiveStreams 获取所有活跃流
func (m *RTMPManager) GetActiveStreams() []*StreamInfo {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	var activeStreams []*StreamInfo
	for _, stream := range m.streams {
		if stream.IsActive {
			activeStreams = append(activeStreams, stream)
		}
	}

	return activeStreams
}

// GetAllStreams 获取所有流
func (m *RTMPManager) GetAllStreams() []*StreamInfo {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	var streams []*StreamInfo
	for _, stream := range m.streams {
		streams = append(streams, stream)
	}

	return streams
}

// UpdateViewerCount 更新观众数量
func (m *RTMPManager) UpdateViewerCount(streamID string, count int) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if stream, exists := m.streams[streamID]; exists {
		stream.ViewerCount = count
	}
}

// GetStats 获取统计信息
func (m *RTMPManager) GetStats() map[string]interface{} {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	stats := map[string]interface{}{
		"total_streams":  len(m.streams),
		"active_streams": 0,
		"total_viewers":  0,
		"rtmp_port":      m.rtmpPort,
		"hls_port":       m.hlsPort,
		"storage_path":   m.storagePath,
	}

	for _, stream := range m.streams {
		if stream.IsActive {
			stats["active_streams"] = stats["active_streams"].(int) + 1
			stats["total_viewers"] = stats["total_viewers"].(int) + stream.ViewerCount
		}
	}

	return stats
}

// DeleteStream 删除流
func (m *RTMPManager) DeleteStream(streamID string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	stream, exists := m.streams[streamID]
	if !exists {
		return fmt.Errorf("stream %s not found", streamID)
	}

	// 如果流正在运行，先停止
	if stream.IsActive {
		m.stopStreamInternal(streamID)
	}

	// 删除流文件
	streamDir := filepath.Join(m.storagePath, "live", stream.StreamKey)
	if err := os.RemoveAll(streamDir); err != nil {
		log.Printf("Failed to remove stream directory: %v", err)
	}

	// 从内存中删除
	delete(m.streams, streamID)

	log.Printf("Stream deleted: %s", streamID)
	return nil
}
