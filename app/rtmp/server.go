package rtmp

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

// StreamCallback 流回调接口
type StreamCallback interface {
	OnStreamStarted(streamKey string)
	OnStreamStopped(streamKey string)
}

// RTMPServer RTMP服务器
type RTMPServer struct {
	port     int
	listener net.Listener
	streams  map[string]*Stream
	callback StreamCallback
	mutex    sync.RWMutex
	ctx      context.Context
	cancel   context.CancelFunc
}

// Stream 流对象
type Stream struct {
	ID          string
	StreamKey   string
	Publisher   *Publisher
	Subscribers map[string]*Subscriber
	mutex       sync.RWMutex
	IsActive    bool
	StartTime   time.Time
	Data        []byte
}

// Publisher 发布者
type Publisher struct {
	ID       string
	Conn     net.Conn
	Stream   *Stream
	IsActive bool
}

// Subscriber 订阅者
type Subscriber struct {
	ID       string
	Conn     net.Conn
	Stream   *Stream
	IsActive bool
}

// NewRTMPServer 创建新的RTMP服务器
func NewRTMPServer(port int) *RTMPServer {
	ctx, cancel := context.WithCancel(context.Background())
	return &RTMPServer{
		port:     port,
		streams:  make(map[string]*Stream),
		callback: nil,
		ctx:      ctx,
		cancel:   cancel,
	}
}

// SetCallback 设置回调
func (s *RTMPServer) SetCallback(callback StreamCallback) {
	s.callback = callback
}

// Start 启动RTMP服务器
func (s *RTMPServer) Start() error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return fmt.Errorf("failed to start RTMP server: %v", err)
	}

	s.listener = listener
	log.Printf("RTMP server started on port %d", s.port)

	// 启动接受连接的协程
	go s.acceptConnections()

	return nil
}

// Stop 停止RTMP服务器
func (s *RTMPServer) Stop() error {
	s.cancel()
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}

// acceptConnections 接受连接
func (s *RTMPServer) acceptConnections() {
	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			conn, err := s.listener.Accept()
			if err != nil {
				log.Printf("Failed to accept connection: %v", err)
				continue
			}

			go s.handleConnection(conn)
		}
	}
}

// handleConnection 处理连接
func (s *RTMPServer) handleConnection(conn net.Conn) {
	defer conn.Close()

	// 简单的RTMP握手模拟
	if err := s.handleRTMPHandshake(conn); err != nil {
		log.Printf("RTMP handshake failed: %v", err)
		return
	}

	// 读取流密钥
	streamKey, err := s.readStreamKey(conn)
	if err != nil {
		log.Printf("Failed to read stream key: %v", err)
		return
	}

	log.Printf("New RTMP connection for stream: %s", streamKey)

	// 检查是发布者还是订阅者
	if s.isPublisher(conn) {
		s.handlePublisher(conn, streamKey)
	} else {
		s.handleSubscriber(conn, streamKey)
	}
}

// handleRTMPHandshake 处理RTMP握手
func (s *RTMPServer) handleRTMPHandshake(conn net.Conn) error {
	// 读取C0
	c0 := make([]byte, 1)
	if _, err := conn.Read(c0); err != nil {
		return err
	}

	// 读取C1
	c1 := make([]byte, 1536)
	if _, err := conn.Read(c1); err != nil {
		return err
	}

	// 发送S0
	if _, err := conn.Write([]byte{0x03}); err != nil {
		return err
	}

	// 发送S1
	s1 := make([]byte, 1536)
	if _, err := conn.Write(s1); err != nil {
		return err
	}

	// 读取C2
	_ = make([]byte, 1536)
	if _, err := conn.Read(make([]byte, 1536)); err != nil {
		return err
	}

	// 发送S2
	s2 := make([]byte, 1536)
	if _, err := conn.Write(s2); err != nil {
		return err
	}

	return nil
}

// readStreamKey 读取流密钥
func (s *RTMPServer) readStreamKey(conn net.Conn) (string, error) {
	// 简单的流密钥读取逻辑
	buffer := make([]byte, 1024)
	_, err := conn.Read(buffer)
	if err != nil {
		return "", err
	}

	// 这里应该解析RTMP消息来获取流密钥
	// 简化实现，使用默认流密钥
	return "default_stream", nil
}

// isPublisher 判断是否为发布者
func (s *RTMPServer) isPublisher(conn net.Conn) bool {
	// 简化实现，假设第一个连接是发布者
	return true
}

// handlePublisher 处理发布者
func (s *RTMPServer) handlePublisher(conn net.Conn, streamKey string) {
	s.mutex.Lock()
	stream, exists := s.streams[streamKey]
	if !exists {
		stream = &Stream{
			ID:          streamKey,
			StreamKey:   streamKey,
			Subscribers: make(map[string]*Subscriber),
			IsActive:    true,
			StartTime:   time.Now(),
		}
		s.streams[streamKey] = stream
	}
	s.mutex.Unlock()

	publisher := &Publisher{
		ID:       streamKey,
		Conn:     conn,
		Stream:   stream,
		IsActive: true,
	}

	stream.Publisher = publisher

	log.Printf("Publisher connected: %s", streamKey)

	// 读取媒体数据并转发给订阅者
	s.handlePublisherData(publisher)
}

// handlePublisherData 处理发布者数据
func (s *RTMPServer) handlePublisherData(publisher *Publisher) {
	defer func() {
		publisher.IsActive = false
		s.removeStream(publisher.Stream.ID)
		log.Printf("Publisher disconnected: %s", publisher.ID)
	}()

	buffer := make([]byte, 4096)
	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			n, err := publisher.Conn.Read(buffer)
			if err != nil {
				log.Printf("Failed to read data from publisher: %v", err)
				return
			}

			if n > 0 {
				// 保存数据到流
				publisher.Stream.mutex.Lock()
				publisher.Stream.Data = append(publisher.Stream.Data, buffer[:n]...)
				publisher.Stream.mutex.Unlock()

				// 转发给所有订阅者
				s.broadcastData(publisher.Stream, buffer[:n])
			}
		}
	}
}

// handleSubscriber 处理订阅者
func (s *RTMPServer) handleSubscriber(conn net.Conn, streamKey string) {
	s.mutex.RLock()
	stream, exists := s.streams[streamKey]
	s.mutex.RUnlock()

	if !exists {
		log.Printf("Stream not found: %s", streamKey)
		return
	}

	subscriberID := fmt.Sprintf("%s_%d", streamKey, time.Now().UnixNano())
	subscriber := &Subscriber{
		ID:       subscriberID,
		Conn:     conn,
		Stream:   stream,
		IsActive: true,
	}

	stream.mutex.Lock()
	stream.Subscribers[subscriberID] = subscriber
	stream.mutex.Unlock()

	log.Printf("Subscriber connected: %s -> %s", subscriberID, streamKey)

	// 发送现有数据给新订阅者
	stream.mutex.RLock()
	if len(stream.Data) > 0 {
		subscriber.Conn.Write(stream.Data)
	}
	stream.mutex.RUnlock()

	// 等待连接关闭
	<-s.ctx.Done()
}

// broadcastData 广播数据给所有订阅者
func (s *RTMPServer) broadcastData(stream *Stream, data []byte) {
	stream.mutex.RLock()
	subscribers := make([]*Subscriber, 0, len(stream.Subscribers))
	for _, sub := range stream.Subscribers {
		if sub.IsActive {
			subscribers = append(subscribers, sub)
		}
	}
	stream.mutex.RUnlock()

	for _, subscriber := range subscribers {
		go func(sub *Subscriber) {
			if _, err := sub.Conn.Write(data); err != nil {
				log.Printf("Failed to write data to subscriber %s: %v", sub.ID, err)
				sub.IsActive = false
				s.removeSubscriber(stream.ID, sub.ID)
			}
		}(subscriber)
	}
}

// removeSubscriber 移除订阅者
func (s *RTMPServer) removeSubscriber(streamID, subscriberID string) {
	s.mutex.RLock()
	stream, exists := s.streams[streamID]
	s.mutex.RUnlock()

	if !exists {
		return
	}

	stream.mutex.Lock()
	delete(stream.Subscribers, subscriberID)
	stream.mutex.Unlock()

	log.Printf("Subscriber removed: %s", subscriberID)
}

// removeStream 移除流
func (s *RTMPServer) removeStream(streamID string) {
	s.mutex.Lock()
	delete(s.streams, streamID)
	s.mutex.Unlock()

	log.Printf("Stream removed: %s", streamID)
}

// GetStream 获取流信息
func (s *RTMPServer) GetStream(streamID string) (*Stream, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	stream, exists := s.streams[streamID]
	return stream, exists
}

// GetActiveStreams 获取所有活跃流
func (s *RTMPServer) GetActiveStreams() []*Stream {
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

// GetStreamStats 获取流统计信息
func (s *RTMPServer) GetStreamStats() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	stats := map[string]interface{}{
		"total_streams":     len(s.streams),
		"active_streams":    0,
		"total_subscribers": 0,
	}

	for _, stream := range s.streams {
		if stream.IsActive {
			stats["active_streams"] = stats["active_streams"].(int) + 1
			stream.mutex.RLock()
			stats["total_subscribers"] = stats["total_subscribers"].(int) + len(stream.Subscribers)
			stream.mutex.RUnlock()
		}
	}

	return stats
}
