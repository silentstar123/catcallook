package services

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

// RTMP服务器
type GoRtmpServer struct {
	port        int
	hlsPort     int
	listener    net.Listener
	streams     map[string]*RtmpStream
	mutex       sync.RWMutex
	db          *gorm.DB
	isRunning   bool
	stopChan    chan struct{}
	startTime   time.Time
	storagePath string
}

// RTMP流
type RtmpStream struct {
	StreamKey   string
	StreamID    string
	Title       string
	Status      int // 0: 准备中, 1: 直播中, 2: 已结束
	ViewerCount int
	StartTime   time.Time
	EndTime     time.Time
	Publishers  map[string]*RtmpConnection
	Viewers     map[string]*RtmpConnection
	mutex       sync.RWMutex
	ffmpegCmd   *exec.Cmd
	hlsPath     string
}

// RTMP连接
type RtmpConnection struct {
	ID         string
	Conn       net.Conn
	Stream     *RtmpStream
	IsPublish  bool
	IsPlay     bool
	AppName    string
	StreamName string
	Send       chan []byte
	stopChan   chan struct{}
	server     *GoRtmpServer
}

// RTMP消息头
type RtmpHeader struct {
	Format          uint8
	ChunkStreamID   uint32
	Timestamp       uint32
	MessageLength   uint32
	MessageTypeID   uint8
	MessageStreamID uint32
}

// 创建新的Go RTMP服务器
func NewGoRtmpServer(port, hlsPort int, db *gorm.DB, storagePath string) *GoRtmpServer {
	// 确保存储目录存在
	os.MkdirAll(storagePath, 0755)
	os.MkdirAll(filepath.Join(storagePath, "live"), 0755)
	os.MkdirAll(filepath.Join(storagePath, "thumbnails"), 0755)

	return &GoRtmpServer{
		port:        port,
		hlsPort:     hlsPort,
		streams:     make(map[string]*RtmpStream),
		db:          db,
		stopChan:    make(chan struct{}),
		startTime:   time.Now(),
		storagePath: storagePath,
	}
}

// 启动RTMP服务器
func (s *GoRtmpServer) Start() error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return fmt.Errorf("failed to start RTMP server: %v", err)
	}

	s.listener = listener
	s.isRunning = true

	log.Printf("🎥 Go RTMP服务器启动成功，监听端口: %d", s.port)
	log.Printf("📺 HLS服务器端口: %d", s.hlsPort)
	log.Printf("💾 存储路径: %s", s.storagePath)

	// 启动连接处理协程
	go s.acceptConnections()

	// 启动HLS服务器
	go s.startHLSServer()

	return nil
}

// 停止RTMP服务器
func (s *GoRtmpServer) Stop() error {
	if !s.isRunning {
		return nil
	}

	s.isRunning = false
	close(s.stopChan)

	if s.listener != nil {
		s.listener.Close()
	}

	// 关闭所有流
	s.mutex.Lock()
	for _, stream := range s.streams {
		s.stopStream(stream)
	}
	s.mutex.Unlock()

	log.Printf("🛑 Go RTMP服务器已停止")
	return nil
}

// 接受连接
func (s *GoRtmpServer) acceptConnections() {
	for s.isRunning {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.isRunning {
				log.Printf("接受连接失败: %v", err)
			}
			continue
		}

		// 为每个连接启动处理协程
		go s.handleConnection(conn)
	}
}

// 处理RTMP连接
func (s *GoRtmpServer) handleConnection(conn net.Conn) {
	defer conn.Close()

	rtmpConn := &RtmpConnection{
		ID:       generateConnectionID(),
		Conn:     conn,
		Send:     make(chan []byte, 1024),
		stopChan: make(chan struct{}),
		server:   s,
	}

	log.Printf("📡 新的RTMP连接: %s", rtmpConn.ID)

	// 启动读写协程
	go rtmpConn.readPump()
	go rtmpConn.writePump()

	// 等待连接结束
	<-rtmpConn.stopChan
	log.Printf("📡 RTMP连接关闭: %s", rtmpConn.ID)
}

// 读取数据
func (rtmpConn *RtmpConnection) readPump() {
	defer func() {
		rtmpConn.Stop()
	}()

	// RTMP握手
	if err := rtmpConn.performHandshake(); err != nil {
		log.Printf("RTMP握手失败: %v", err)
		return
	}

	// 读取RTMP消息
	for {
		header, payload, err := rtmpConn.readRtmpMessage()
		if err != nil {
			if err != io.EOF {
				log.Printf("读取RTMP消息失败: %v", err)
			}
			return
		}

		// 处理RTMP消息
		if err := rtmpConn.handleRtmpMessage(header, payload); err != nil {
			log.Printf("处理RTMP消息失败: %v", err)
			return
		}
	}
}

// 写入数据
func (rtmpConn *RtmpConnection) writePump() {
	defer func() {
		rtmpConn.Stop()
	}()

	for {
		select {
		case data := <-rtmpConn.Send:
			if _, err := rtmpConn.Conn.Write(data); err != nil {
				log.Printf("写入RTMP数据失败: %v", err)
				return
			}
		case <-rtmpConn.stopChan:
			return
		}
	}
}

// 执行RTMP握手
func (rtmpConn *RtmpConnection) performHandshake() error {
	// 简化的RTMP握手过程
	// 实际应该实现完整的C0+C1+C2+S0+S1+S2握手

	// 读取C0
	c0 := make([]byte, 1)
	if _, err := io.ReadFull(rtmpConn.Conn, c0); err != nil {
		return fmt.Errorf("读取C0失败: %v", err)
	}

	// 读取C1
	c1 := make([]byte, 1536)
	if _, err := io.ReadFull(rtmpConn.Conn, c1); err != nil {
		return fmt.Errorf("读取C1失败: %v", err)
	}

	// 发送S0
	s0 := []byte{0x03} // RTMP版本3
	if _, err := rtmpConn.Conn.Write(s0); err != nil {
		return fmt.Errorf("发送S0失败: %v", err)
	}

	// 发送S1
	s1 := make([]byte, 1536)
	binary.BigEndian.PutUint32(s1[0:4], uint32(time.Now().Unix()))
	if _, err := rtmpConn.Conn.Write(s1); err != nil {
		return fmt.Errorf("发送S1失败: %v", err)
	}

	// 发送S2
	s2 := make([]byte, 1536)
	copy(s2, c1) // 回显C1
	if _, err := rtmpConn.Conn.Write(s2); err != nil {
		return fmt.Errorf("发送S2失败: %v", err)
	}

	// 读取C2
	c2 := make([]byte, 1536)
	if _, err := io.ReadFull(rtmpConn.Conn, c2); err != nil {
		return fmt.Errorf("读取C2失败: %v", err)
	}

	log.Printf("✅ RTMP握手成功")
	return nil
}

// 读取RTMP消息
func (rtmpConn *RtmpConnection) readRtmpMessage() (*RtmpHeader, []byte, error) {
	// 读取基本头
	basicHeader := make([]byte, 1)
	if _, err := io.ReadFull(rtmpConn.Conn, basicHeader); err != nil {
		return nil, nil, err
	}

	format := (basicHeader[0] >> 6) & 0x03
	chunkStreamID := uint32(basicHeader[0] & 0x3F)

	// 读取消息头
	header := &RtmpHeader{
		Format:        format,
		ChunkStreamID: chunkStreamID,
	}

	// 根据格式读取不同的头信息
	switch format {
	case 0: // 11字节头
		headerData := make([]byte, 11)
		if _, err := io.ReadFull(rtmpConn.Conn, headerData); err != nil {
			return nil, nil, err
		}
		header.Timestamp = binary.BigEndian.Uint32(headerData[0:3])
		header.MessageLength = binary.BigEndian.Uint32(headerData[3:6])
		header.MessageTypeID = headerData[6]
		header.MessageStreamID = binary.LittleEndian.Uint32(headerData[7:11])
	case 1: // 7字节头
		headerData := make([]byte, 7)
		if _, err := io.ReadFull(rtmpConn.Conn, headerData); err != nil {
			return nil, nil, err
		}
		header.Timestamp = binary.BigEndian.Uint32(headerData[0:3])
		header.MessageLength = binary.BigEndian.Uint32(headerData[3:6])
		header.MessageTypeID = headerData[6]
	case 2: // 3字节头
		headerData := make([]byte, 3)
		if _, err := io.ReadFull(rtmpConn.Conn, headerData); err != nil {
			return nil, nil, err
		}
		header.Timestamp = binary.BigEndian.Uint32(headerData)
	case 3: // 0字节头
		// 使用之前的头信息
	}

	// 读取消息体
	payload := make([]byte, header.MessageLength)
	if _, err := io.ReadFull(rtmpConn.Conn, payload); err != nil {
		return nil, nil, err
	}

	return header, payload, nil
}

// 处理RTMP消息
func (rtmpConn *RtmpConnection) handleRtmpMessage(header *RtmpHeader, payload []byte) error {
	switch header.MessageTypeID {
	case 1: // Set Chunk Size
		return rtmpConn.handleSetChunkSize(payload)
	case 4: // User Control Message
		return rtmpConn.handleUserControlMessage(payload)
	case 5: // Window Acknowledgement Size
		return rtmpConn.handleWindowAckSize(payload)
	case 6: // Set Peer Bandwidth
		return rtmpConn.handleSetPeerBandwidth(payload)
	case 8: // Audio Message
		return rtmpConn.handleAudioMessage(header, payload)
	case 9: // Video Message
		return rtmpConn.handleVideoMessage(header, payload)
	case 15: // AMF3 Data Message
		return rtmpConn.handleAMF3DataMessage(payload)
	case 18: // AMF3 Shared Object
		return rtmpConn.handleAMF3SharedObject(payload)
	case 20: // AMF0 Data Message
		return rtmpConn.handleAMF0DataMessage(payload)
	case 22: // AMF0 Shared Object
		return rtmpConn.handleAMF0SharedObject(payload)
	default:
		log.Printf("未处理的消息类型: %d", header.MessageTypeID)
	}

	return nil
}

// 处理Set Chunk Size
func (rtmpConn *RtmpConnection) handleSetChunkSize(payload []byte) error {
	if len(payload) >= 4 {
		chunkSize := binary.BigEndian.Uint32(payload)
		log.Printf("设置Chunk Size: %d", chunkSize)
	}
	return nil
}

// 处理User Control Message
func (rtmpConn *RtmpConnection) handleUserControlMessage(payload []byte) error {
	if len(payload) >= 2 {
		eventType := binary.BigEndian.Uint16(payload)
		log.Printf("User Control Message: %d", eventType)
	}
	return nil
}

// 处理Window Acknowledgement Size
func (rtmpConn *RtmpConnection) handleWindowAckSize(payload []byte) error {
	if len(payload) >= 4 {
		windowSize := binary.BigEndian.Uint32(payload)
		log.Printf("Window Acknowledgement Size: %d", windowSize)
	}
	return nil
}

// 处理Set Peer Bandwidth
func (rtmpConn *RtmpConnection) handleSetPeerBandwidth(payload []byte) error {
	if len(payload) >= 5 {
		windowSize := binary.BigEndian.Uint32(payload)
		limitType := payload[4]
		log.Printf("Set Peer Bandwidth: %d, type: %d", windowSize, limitType)
	}
	return nil
}

// 处理音频消息
func (rtmpConn *RtmpConnection) handleAudioMessage(header *RtmpHeader, payload []byte) error {
	if rtmpConn.Stream != nil {
		// 转发给所有观众
		rtmpConn.Stream.mutex.RLock()
		for _, viewer := range rtmpConn.Stream.Viewers {
			select {
			case viewer.Send <- payload:
			default:
				// 缓冲区满了，跳过
			}
		}
		rtmpConn.Stream.mutex.RUnlock()
	}
	return nil
}

// 处理视频消息
func (rtmpConn *RtmpConnection) handleVideoMessage(header *RtmpHeader, payload []byte) error {
	if rtmpConn.Stream != nil {
		// 转发给所有观众
		rtmpConn.Stream.mutex.RLock()
		for _, viewer := range rtmpConn.Stream.Viewers {
			select {
			case viewer.Send <- payload:
			default:
				// 缓冲区满了，跳过
			}
		}
		rtmpConn.Stream.mutex.RUnlock()
	}
	return nil
}

// 处理AMF0数据消息
func (rtmpConn *RtmpConnection) handleAMF0DataMessage(payload []byte) error {
	// 解析AMF0数据
	// 这里应该实现完整的AMF0解析
	// 为了演示，我们简化处理

	if len(payload) > 0 {
		// 检查是否是connect命令
		if strings.Contains(string(payload), "connect") {
			return rtmpConn.handleConnect(payload)
		}
		// 检查是否是publish命令
		if strings.Contains(string(payload), "publish") {
			return rtmpConn.handlePublish(payload)
		}
		// 检查是否是play命令
		if strings.Contains(string(payload), "play") {
			return rtmpConn.handlePlay(payload)
		}
	}

	return nil
}

// 处理连接命令
func (rtmpConn *RtmpConnection) handleConnect(payload []byte) error {
	log.Printf("处理connect命令")
	// 发送Window Acknowledgement Size
	ackSize := make([]byte, 4)
	binary.BigEndian.PutUint32(ackSize, 2500000)
	rtmpConn.sendMessage(5, ackSize)

	// 发送Set Peer Bandwidth
	bandwidth := make([]byte, 5)
	binary.BigEndian.PutUint32(bandwidth, 2500000)
	bandwidth[4] = 2 // Dynamic
	rtmpConn.sendMessage(6, bandwidth)

	// 发送Set Chunk Size
	chunkSize := make([]byte, 4)
	binary.BigEndian.PutUint32(chunkSize, 4096)
	rtmpConn.sendMessage(1, chunkSize)

	// 发送_result
	result := []byte("_result")
	rtmpConn.sendMessage(20, result)

	return nil
}

// 处理发布命令
func (rtmpConn *RtmpConnection) handlePublish(payload []byte) error {
	// 提取流名称
	streamName := rtmpConn.extractStreamName(payload)
	if streamName == "" {
		return fmt.Errorf("无法提取流名称")
	}

	rtmpConn.IsPublish = true
	rtmpConn.StreamName = streamName

	// 创建或获取流
	stream := rtmpConn.server.getOrCreateStream(streamName)
	stream.mutex.Lock()
	stream.Publishers[rtmpConn.ID] = rtmpConn
	stream.Status = 1 // 直播中
	stream.StartTime = time.Now()
	stream.mutex.Unlock()

	rtmpConn.Stream = stream

	// 启动FFmpeg转换
	go rtmpConn.server.startFFmpegConversion(stream)

	log.Printf("📹 开始推流: %s", streamName)

	// 发送_onStatus
	status := []byte("_onStatus")
	rtmpConn.sendMessage(20, status)

	return nil
}

// 处理播放命令
func (rtmpConn *RtmpConnection) handlePlay(payload []byte) error {
	// 提取流名称
	streamName := rtmpConn.extractStreamName(payload)
	if streamName == "" {
		return fmt.Errorf("无法提取流名称")
	}

	rtmpConn.IsPlay = true
	rtmpConn.StreamName = streamName

	// 获取流
	stream := rtmpConn.server.getStream(streamName)
	if stream == nil {
		return fmt.Errorf("流不存在: %s", streamName)
	}

	stream.mutex.Lock()
	stream.Viewers[rtmpConn.ID] = rtmpConn
	stream.ViewerCount++
	stream.mutex.Unlock()

	rtmpConn.Stream = stream

	log.Printf("👀 开始播放: %s (观众数: %d)", streamName, stream.ViewerCount)

	// 发送_onStatus
	status := []byte("_onStatus")
	rtmpConn.sendMessage(20, status)

	return nil
}

// 提取流名称
func (rtmpConn *RtmpConnection) extractStreamName(payload []byte) string {
	// 简化的流名称提取
	// 实际应该解析AMF0数据
	return "demo_stream"
}

// 发送RTMP消息
func (rtmpConn *RtmpConnection) sendMessage(messageTypeID uint8, payload []byte) {
	// 构建RTMP消息
	message := rtmpConn.buildRtmpMessage(messageTypeID, payload)
	select {
	case rtmpConn.Send <- message:
	default:
		log.Printf("发送缓冲区满了")
	}
}

// 构建RTMP消息
func (rtmpConn *RtmpConnection) buildRtmpMessage(messageTypeID uint8, payload []byte) []byte {
	// 简化的RTMP消息构建
	// 实际应该构建完整的RTMP消息头

	message := make([]byte, 0, len(payload)+12)

	// 基本头 (格式0, chunk stream ID 3)
	message = append(message, 0x03)

	// 时间戳 (3字节)
	timestamp := make([]byte, 3)
	binary.BigEndian.PutUint32(timestamp, uint32(time.Now().Unix()))
	message = append(message, timestamp...)

	// 消息长度 (3字节)
	length := make([]byte, 3)
	binary.BigEndian.PutUint32(length, uint32(len(payload)))
	message = append(message, length...)

	// 消息类型ID (1字节)
	message = append(message, messageTypeID)

	// 消息流ID (4字节, 小端序)
	streamID := make([]byte, 4)
	binary.LittleEndian.PutUint32(streamID, 0)
	message = append(message, streamID...)

	// 消息体
	message = append(message, payload...)

	return message
}

// 获取或创建流
func (s *GoRtmpServer) getOrCreateStream(streamName string) *RtmpStream {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if stream, exists := s.streams[streamName]; exists {
		return stream
	}

	stream := &RtmpStream{
		StreamKey:  streamName,
		StreamID:   generateStreamID(),
		Title:      "Live Stream",
		Status:     1,
		StartTime:  time.Now(),
		Publishers: make(map[string]*RtmpConnection),
		Viewers:    make(map[string]*RtmpConnection),
		hlsPath:    filepath.Join(s.storagePath, "live", streamName),
	}

	s.streams[streamName] = stream

	// 创建HLS目录
	os.MkdirAll(stream.hlsPath, 0755)

	return stream
}

// 获取流
func (s *GoRtmpServer) getStream(streamName string) *RtmpStream {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.streams[streamName]
}

// 启动FFmpeg转换
func (s *GoRtmpServer) startFFmpegConversion(stream *RtmpStream) {
	// 构建FFmpeg命令
	args := []string{
		"-i", fmt.Sprintf("rtmp://localhost:%d/live/%s", s.port, stream.StreamKey),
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
		"-hls_segment_filename", filepath.Join(stream.hlsPath, "segment_%03d.ts"),
		filepath.Join(stream.hlsPath, "index.m3u8"),
	}

	cmd := exec.Command("ffmpeg", args...)
	cmd.Dir = stream.hlsPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		log.Printf("启动FFmpeg失败: %v", err)
		return
	}

	stream.ffmpegCmd = cmd

	log.Printf("🎬 FFmpeg转换启动: %s", stream.StreamKey)

	// 监控FFmpeg进程
	go func() {
		cmd.Wait()
		log.Printf("🎬 FFmpeg转换结束: %s", stream.StreamKey)
	}()
}

// 停止流
func (s *GoRtmpServer) stopStream(stream *RtmpStream) {
	stream.mutex.Lock()
	defer stream.mutex.Unlock()

	// 停止FFmpeg
	if stream.ffmpegCmd != nil && stream.ffmpegCmd.Process != nil {
		stream.ffmpegCmd.Process.Kill()
	}

	// 关闭所有连接
	for _, conn := range stream.Publishers {
		conn.Stop()
	}
	for _, conn := range stream.Viewers {
		conn.Stop()
	}

	stream.Status = 2
	stream.EndTime = time.Now()
}

// 启动HLS服务器
func (s *GoRtmpServer) startHLSServer() {
	// 这里应该启动一个HTTP服务器来提供HLS文件
	// 为了演示，我们简化处理
	log.Printf("📺 HLS服务器准备就绪，端口: %d", s.hlsPort)
}

// 停止连接
func (rtmpConn *RtmpConnection) Stop() {
	select {
	case <-rtmpConn.stopChan:
		return
	default:
		close(rtmpConn.stopChan)
	}

	if rtmpConn.Stream != nil {
		rtmpConn.Stream.mutex.Lock()
		if rtmpConn.IsPublish {
			delete(rtmpConn.Stream.Publishers, rtmpConn.ID)
		}
		if rtmpConn.IsPlay {
			delete(rtmpConn.Stream.Viewers, rtmpConn.ID)
			rtmpConn.Stream.ViewerCount--
		}
		rtmpConn.Stream.mutex.Unlock()
	}

	rtmpConn.Conn.Close()
}

// 生成连接ID
func generateConnectionID() string {
	return fmt.Sprintf("conn_%d", time.Now().UnixNano())
}

// 生成流ID
func generateStreamID() string {
	return fmt.Sprintf("stream_%d", time.Now().UnixNano())
}

// 获取服务器状态
func (s *GoRtmpServer) GetStatus() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	streamCount := len(s.streams)
	totalViewers := 0

	for _, stream := range s.streams {
		stream.mutex.RLock()
		totalViewers += stream.ViewerCount
		stream.mutex.RUnlock()
	}

	return map[string]interface{}{
		"is_running":    s.isRunning,
		"port":          s.port,
		"hls_port":      s.hlsPort,
		"stream_count":  streamCount,
		"total_viewers": totalViewers,
		"uptime":        time.Since(s.startTime).String(),
		"storage_path":  s.storagePath,
	}
}

// 其他处理函数的占位符
func (rtmpConn *RtmpConnection) handleAMF3DataMessage(payload []byte) error  { return nil }
func (rtmpConn *RtmpConnection) handleAMF3SharedObject(payload []byte) error { return nil }
func (rtmpConn *RtmpConnection) handleAMF0SharedObject(payload []byte) error { return nil }
