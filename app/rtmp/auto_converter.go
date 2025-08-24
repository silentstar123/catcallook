package rtmp

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// AutoHLSConverter 自动HLS转换器
type AutoHLSConverter struct {
	ffmpegPath  string
	storagePath string
	hlsPort     int
	converters  map[string]*FFmpegConverter
	mutex       sync.RWMutex
}

// FFmpegConverter FFmpeg转换器实例
type FFmpegConverter struct {
	StreamKey    string
	RTMPURL      string
	OutputDir    string
	Cmd          *exec.Cmd
	IsRunning    bool
	StartTime    time.Time
	LastActivity time.Time
	mutex        sync.RWMutex
}

// NewAutoHLSConverter 创建新的自动HLS转换器
func NewAutoHLSConverter(ffmpegPath, storagePath string, hlsPort int) *AutoHLSConverter {
	return &AutoHLSConverter{
		ffmpegPath:  ffmpegPath,
		storagePath: storagePath,
		hlsPort:     hlsPort,
		converters:  make(map[string]*FFmpegConverter),
	}
}

// StartConverter 启动HLS转换器
func (ac *AutoHLSConverter) StartConverter(streamKey string) error {
	ac.mutex.Lock()
	defer ac.mutex.Unlock()

	// 检查是否已经在运行
	if converter, exists := ac.converters[streamKey]; exists && converter.IsRunning {
		log.Printf("HLS转换器已在运行: %s", streamKey)
		return nil
	}

	// 创建输出目录
	outputDir := filepath.Join(ac.storagePath, "live", streamKey)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	// 构建RTMP URL
	rtmpURL := fmt.Sprintf("rtmp://localhost:1936/live/%s", streamKey)

	// 创建转换器
	converter := &FFmpegConverter{
		StreamKey:    streamKey,
		RTMPURL:      rtmpURL,
		OutputDir:    outputDir,
		StartTime:    time.Now(),
		LastActivity: time.Now(),
	}

	// 启动FFmpeg
	if err := converter.startFFmpeg(ac.ffmpegPath); err != nil {
		return fmt.Errorf("failed to start FFmpeg for stream %s: %v", streamKey, err)
	}

	ac.converters[streamKey] = converter
	log.Printf("HLS转换器已启动: %s", streamKey)

	// 启动监控协程
	go ac.monitorConverter(converter)

	return nil
}

// StopConverter 停止HLS转换器
func (ac *AutoHLSConverter) StopConverter(streamKey string) error {
	ac.mutex.Lock()
	defer ac.mutex.Unlock()

	converter, exists := ac.converters[streamKey]
	if !exists {
		return fmt.Errorf("converter not found: %s", streamKey)
	}

	if err := converter.stop(); err != nil {
		return fmt.Errorf("failed to stop converter %s: %v", streamKey, err)
	}

	delete(ac.converters, streamKey)
	log.Printf("HLS转换器已停止: %s", streamKey)
	return nil
}

// GetConverter 获取转换器
func (ac *AutoHLSConverter) GetConverter(streamKey string) (*FFmpegConverter, bool) {
	ac.mutex.RLock()
	defer ac.mutex.RUnlock()

	converter, exists := ac.converters[streamKey]
	return converter, exists
}

// GetActiveConverters 获取所有活跃的转换器
func (ac *AutoHLSConverter) GetActiveConverters() []string {
	ac.mutex.RLock()
	defer ac.mutex.RUnlock()

	var active []string
	for streamKey, converter := range ac.converters {
		if converter.IsRunning {
			active = append(active, streamKey)
		}
	}
	return active
}

// startFFmpeg 启动FFmpeg转换
func (fc *FFmpegConverter) startFFmpeg(ffmpegPath string) error {
	fc.mutex.Lock()
	defer fc.mutex.Unlock()

	// 构建FFmpeg命令
	args := []string{
		"-i", fc.RTMPURL,
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-tune", "zerolatency",
		"-c:a", "aac",
		"-b:v", "1000k",
		"-b:a", "128k",
		"-f", "hls",
		"-hls_time", "2",
		"-hls_list_size", "6",
		"-hls_flags", "delete_segments",
		"-hls_segment_filename", filepath.Join(fc.OutputDir, "segment_%03d.ts"),
		filepath.Join(fc.OutputDir, "index.m3u8"),
	}

	// 执行FFmpeg命令
	cmd := exec.Command(ffmpegPath, args...)
	cmd.Dir = fc.OutputDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start FFmpeg: %v", err)
	}

	fc.Cmd = cmd
	fc.IsRunning = true
	fc.LastActivity = time.Now()

	log.Printf("FFmpeg已启动: %s -> %s", fc.RTMPURL, fc.OutputDir)
	return nil
}

// stop 停止FFmpeg转换
func (fc *FFmpegConverter) stop() error {
	fc.mutex.Lock()
	defer fc.mutex.Unlock()

	if fc.Cmd != nil && fc.Cmd.Process != nil {
		if err := fc.Cmd.Process.Kill(); err != nil {
			return fmt.Errorf("failed to kill FFmpeg process: %v", err)
		}
	}

	fc.IsRunning = false
	log.Printf("FFmpeg已停止: %s", fc.StreamKey)
	return nil
}

// UpdateActivity 更新活动时间
func (fc *FFmpegConverter) UpdateActivity() {
	fc.mutex.Lock()
	defer fc.mutex.Unlock()
	fc.LastActivity = time.Now()
}

// monitorConverter 监控转换器
func (ac *AutoHLSConverter) monitorConverter(converter *FFmpegConverter) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// 检查进程是否还在运行
			if converter.Cmd != nil && converter.Cmd.Process != nil {
				if err := converter.Cmd.Process.Signal(os.Signal(nil)); err != nil {
					log.Printf("FFmpeg进程已停止: %s", converter.StreamKey)
					converter.IsRunning = false
					return
				}
			}

			// 检查输出文件是否存在
			indexFile := filepath.Join(converter.OutputDir, "index.m3u8")
			if _, err := os.Stat(indexFile); err == nil {
				converter.UpdateActivity()
			}
		}
	}
}

// CleanupInactiveConverters 清理不活跃的转换器
func (ac *AutoHLSConverter) CleanupInactiveConverters() {
	ac.mutex.Lock()
	defer ac.mutex.Unlock()

	now := time.Now()
	for streamKey, converter := range ac.converters {
		// 如果超过5分钟没有活动，停止转换器
		if now.Sub(converter.LastActivity) > 5*time.Minute {
			log.Printf("清理不活跃的转换器: %s", streamKey)
			converter.stop()
			delete(ac.converters, streamKey)
		}
	}
}

// StartCleanupRoutine 启动清理协程
func (ac *AutoHLSConverter) StartCleanupRoutine() {
	go func() {
		ticker := time.NewTicker(2 * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				ac.CleanupInactiveConverters()
			}
		}
	}()
}
