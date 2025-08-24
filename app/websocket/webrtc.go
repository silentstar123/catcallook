package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WebRTC消息类型
const (
	WebRTCMessageTypePublishStream = "publish_stream"
	WebRTCMessageTypeJoinStream    = "join_stream"
	WebRTCMessageTypeAnswer        = "answer"
	WebRTCMessageTypeIceCandidate  = "ice_candidate"
	WebRTCMessageTypeStreamReady   = "stream_ready"
	WebRTCMessageTypeError         = "error"
)

// WebRTC消息结构
type WebRTCMessage struct {
	Type      string      `json:"type"`
	StreamKey string      `json:"stream_key,omitempty"`
	Role      string      `json:"role,omitempty"`
	Offer     interface{} `json:"offer,omitempty"`
	Answer    interface{} `json:"answer,omitempty"`
	Candidate interface{} `json:"candidate,omitempty"`
	Error     string      `json:"error,omitempty"`
}

// WebRTC客户端
type WebRTCClient struct {
	ID        string
	StreamKey string
	Role      string // "publisher" or "viewer"
	Conn      *websocket.Conn
	Send      chan []byte
	Hub       *WebRTCHub
}

// WebRTC Hub
type WebRTCHub struct {
	clients    map[*WebRTCClient]bool
	streams    map[string]*WebRTCStream
	register   chan *WebRTCClient
	unregister chan *WebRTCClient
	mutex      sync.RWMutex
}

// WebRTC流
type WebRTCStream struct {
	StreamKey   string
	Publisher   *WebRTCClient
	Viewers     map[*WebRTCClient]bool
	ViewerCount int
	mutex       sync.RWMutex
}

// WebRTC升级器
var webrtcUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许所有来源，生产环境中应该限制
	},
}

// 创建新的WebRTC Hub
func NewWebRTCHub() *WebRTCHub {
	return &WebRTCHub{
		clients:    make(map[*WebRTCClient]bool),
		streams:    make(map[string]*WebRTCStream),
		register:   make(chan *WebRTCClient),
		unregister: make(chan *WebRTCClient),
	}
}

// 启动WebRTC Hub
func (h *WebRTCHub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)
		}
	}
}

// 注册WebRTC客户端
func (h *WebRTCHub) registerClient(client *WebRTCClient) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	h.clients[client] = true

	// 如果是推流者，创建或更新流
	if client.Role == "publisher" {
		stream, exists := h.streams[client.StreamKey]
		if !exists {
			stream = &WebRTCStream{
				StreamKey:   client.StreamKey,
				Publisher:   client,
				Viewers:     make(map[*WebRTCClient]bool),
				ViewerCount: 0,
			}
			h.streams[client.StreamKey] = stream
		} else {
			stream.Publisher = client
		}
		log.Printf("WebRTC推流者已注册: %s", client.StreamKey)
	}

	// 如果是观看者，添加到流
	if client.Role == "viewer" {
		if stream, exists := h.streams[client.StreamKey]; exists {
			stream.mutex.Lock()
			stream.Viewers[client] = true
			stream.ViewerCount = len(stream.Viewers)
			stream.mutex.Unlock()
			log.Printf("WebRTC观看者已注册: %s", client.StreamKey)
		}
	}

	log.Printf("WebRTC客户端已注册: %s, 角色: %s, 流: %s", client.ID, client.Role, client.StreamKey)
}

// 注销WebRTC客户端
func (h *WebRTCHub) unregisterClient(client *WebRTCClient) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		close(client.Send)
	}

	// 如果是推流者，清理流
	if client.Role == "publisher" {
		if stream, exists := h.streams[client.StreamKey]; exists {
			stream.mutex.Lock()
			// 通知所有观看者流已结束
			for viewer := range stream.Viewers {
				viewer.Send <- []byte(`{"type":"stream_ended"}`)
			}
			stream.mutex.Unlock()
			delete(h.streams, client.StreamKey)
			log.Printf("WebRTC流已结束: %s", client.StreamKey)
		}
	}

	// 如果是观看者，从流中移除
	if client.Role == "viewer" {
		if stream, exists := h.streams[client.StreamKey]; exists {
			stream.mutex.Lock()
			if _, ok := stream.Viewers[client]; ok {
				delete(stream.Viewers, client)
				stream.ViewerCount = len(stream.Viewers)
			}
			stream.mutex.Unlock()
		}
	}

	log.Printf("WebRTC客户端已注销: %s", client.ID)
}

// 处理WebRTC消息
func (h *WebRTCHub) handleWebRTCMessage(client *WebRTCClient, message *WebRTCMessage) {
	switch message.Type {
	case WebRTCMessageTypePublishStream:
		h.handlePublishStream(client, message)
	case WebRTCMessageTypeJoinStream:
		h.handleJoinStream(client, message)
	case WebRTCMessageTypeAnswer:
		h.handleAnswer(client, message)
	case WebRTCMessageTypeIceCandidate:
		h.handleIceCandidate(client, message)
	default:
		log.Printf("未知的WebRTC消息类型: %s", message.Type)
	}
}

// 处理推流请求
func (h *WebRTCHub) handlePublishStream(client *WebRTCClient, message *WebRTCMessage) {
	if client.Role != "publisher" {
		client.Send <- []byte(`{"type":"error","error":"只有推流者可以发布流"}`)
		return
	}

	// 发送确认消息
	client.Send <- []byte(`{"type":"stream_published"}`)
	log.Printf("WebRTC流已发布: %s", client.StreamKey)
}

// 处理加入流请求
func (h *WebRTCHub) handleJoinStream(client *WebRTCClient, message *WebRTCMessage) {
	if client.Role != "viewer" {
		client.Send <- []byte(`{"type":"error","error":"只有观看者可以加入流"}`)
		return
	}

	// 检查流是否存在
	h.mutex.RLock()
	_, exists := h.streams[client.StreamKey]
	h.mutex.RUnlock()

	if !exists {
		client.Send <- []byte(`{"type":"error","error":"流不存在"}`)
		return
	}

	// 发送流准备就绪消息
	client.Send <- []byte(`{"type":"stream_ready"}`)
	log.Printf("WebRTC观看者已加入流: %s", client.StreamKey)
}

// 处理Answer
func (h *WebRTCHub) handleAnswer(client *WebRTCClient, message *WebRTCMessage) {
	// 转发Answer给推流者
	h.mutex.RLock()
	stream, exists := h.streams[client.StreamKey]
	h.mutex.RUnlock()

	if !exists || stream.Publisher == nil {
		client.Send <- []byte(`{"type":"error","error":"流不存在或推流者离线"}`)
		return
	}

	// 转发给推流者
	answerMsg := &WebRTCMessage{
		Type:      WebRTCMessageTypeAnswer,
		StreamKey: client.StreamKey,
		Answer:    message.Answer,
	}

	if answerData, err := json.Marshal(answerMsg); err == nil {
		stream.Publisher.Send <- answerData
	}
}

// 处理ICE候选
func (h *WebRTCHub) handleIceCandidate(client *WebRTCClient, message *WebRTCMessage) {
	// 转发ICE候选
	h.mutex.RLock()
	stream, exists := h.streams[client.StreamKey]
	h.mutex.RUnlock()

	if !exists {
		return
	}

	iceMsg := &WebRTCMessage{
		Type:      WebRTCMessageTypeIceCandidate,
		StreamKey: client.StreamKey,
		Candidate: message.Candidate,
	}

	if iceData, err := json.Marshal(iceMsg); err == nil {
		// 如果是推流者，转发给所有观看者
		if client.Role == "publisher" {
			stream.mutex.RLock()
			for viewer := range stream.Viewers {
				viewer.Send <- iceData
			}
			stream.mutex.RUnlock()
		} else {
			// 如果是观看者，转发给推流者
			if stream.Publisher != nil {
				stream.Publisher.Send <- iceData
			}
		}
	}
}

// 服务WebRTC WebSocket连接
func ServeWebRTC(hub *WebRTCHub, w http.ResponseWriter, r *http.Request) {
	// 从查询参数获取信息
	streamKey := r.URL.Query().Get("stream_key")
	role := r.URL.Query().Get("role")

	if streamKey == "" {
		http.Error(w, "stream_key is required", 400)
		return
	}

	if role == "" {
		role = "viewer" // 默认为观看者
	}

	if role != "publisher" && role != "viewer" {
		http.Error(w, "role must be 'publisher' or 'viewer'", 400)
		return
	}

	// 升级HTTP连接为WebSocket
	conn, err := webrtcUpgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebRTC WebSocket升级失败:", err)
		return
	}

	// 创建WebRTC客户端
	client := &WebRTCClient{
		ID:        conn.RemoteAddr().String(),
		StreamKey: streamKey,
		Role:      role,
		Conn:      conn,
		Send:      make(chan []byte, 256),
		Hub:       hub,
	}

	// 注册客户端
	hub.register <- client

	// 启动读写协程
	go client.writePump()
	go client.readPump()
}

// WebRTC客户端读取消息
func (c *WebRTCClient) readPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebRTC WebSocket读取错误: %v", err)
			}
			break
		}

		// 解析消息
		var webrtcMessage WebRTCMessage
		if err := json.Unmarshal(message, &webrtcMessage); err != nil {
			log.Printf("WebRTC消息解析失败: %v", err)
			continue
		}

		// 处理消息
		c.Hub.handleWebRTCMessage(c, &webrtcMessage)
	}
}

// WebRTC客户端写入消息
func (c *WebRTCClient) writePump() {
	defer func() {
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				return
			}
		}
	}
}
