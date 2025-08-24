package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// 客户端连接
type Client struct {
	ID       string
	UserID   uint
	Account  string
	Username string
	Conn     *websocket.Conn
	Send     chan []byte
	Hub      *Hub
	StreamID string
	IsHost   bool
	IsViewer bool
}

// WebSocket Hub
type Hub struct {
	clients    map[*Client]bool
	streams    map[string]*StreamRoom
	broadcast  chan *Message
	register   chan *Client
	unregister chan *Client
	mutex      sync.RWMutex
}

// 直播房间
type StreamRoom struct {
	StreamID    string
	Clients     map[*Client]bool
	Host        *Client
	Viewers     map[*Client]bool
	ViewerCount int
	mutex       sync.RWMutex
}

// 消息类型
type Message struct {
	Type      string      `json:"type"`
	UserID    uint        `json:"user_id"`
	Account   string      `json:"account"`
	Username  string      `json:"username"`
	Content   string      `json:"content"`
	StreamID  string      `json:"stream_id"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

// WebSocket升级器
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许所有来源，生产环境中应该限制
	},
}

// 创建新的Hub
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		streams:    make(map[string]*StreamRoom),
		broadcast:  make(chan *Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// 启动Hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastMessage(message)
		}
	}
}

// 注册客户端
func (h *Hub) registerClient(client *Client) {
	h.mutex.Lock()
	h.clients[client] = true
	h.mutex.Unlock()

	// 如果客户端指定了流ID，加入对应的房间
	if client.StreamID != "" {
		h.joinStreamRoom(client)
	}

	log.Printf("Client registered: %s (Stream: %s, Host: %v)", client.Username, client.StreamID, client.IsHost)
}

// 注销客户端
func (h *Hub) unregisterClient(client *Client) {
	h.mutex.Lock()
	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		close(client.Send)
	}
	h.mutex.Unlock()

	// 从流房间中移除
	if client.StreamID != "" {
		h.leaveStreamRoom(client)
	}

	log.Printf("Client unregistered: %s", client.Username)
}

// 加入流房间
func (h *Hub) joinStreamRoom(client *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	streamID := client.StreamID
	if _, exists := h.streams[streamID]; !exists {
		h.streams[streamID] = &StreamRoom{
			StreamID: streamID,
			Clients:  make(map[*Client]bool),
			Viewers:  make(map[*Client]bool),
		}
	}

	room := h.streams[streamID]
	room.mutex.Lock()
	defer room.mutex.Unlock()

	room.Clients[client] = true

	if client.IsHost {
		room.Host = client
	} else {
		room.Viewers[client] = true
		client.IsViewer = true
	}

	room.ViewerCount = len(room.Viewers)

	// 广播观众数量更新
	h.broadcastToStream(streamID, &Message{
		Type:      "viewer_count",
		StreamID:  streamID,
		Data:      map[string]interface{}{"count": room.ViewerCount},
		Timestamp: time.Now().Unix(),
	})

	// 发送欢迎消息
	welcomeMsg := &Message{
		Type:      "system",
		StreamID:  streamID,
		Content:   client.Username + " joined the stream",
		Timestamp: time.Now().Unix(),
	}
	h.broadcastToStream(streamID, welcomeMsg)
}

// 离开流房间
func (h *Hub) leaveStreamRoom(client *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	streamID := client.StreamID
	if room, exists := h.streams[streamID]; exists {
		room.mutex.Lock()
		defer room.mutex.Unlock()

		if _, ok := room.Clients[client]; ok {
			delete(room.Clients, client)
			if client.IsViewer {
				delete(room.Viewers, client)
			}
			room.ViewerCount = len(room.Viewers)

			// 广播观众数量更新
			h.broadcastToStream(streamID, &Message{
				Type:      "viewer_count",
				StreamID:  streamID,
				Data:      map[string]interface{}{"count": room.ViewerCount},
				Timestamp: time.Now().Unix(),
			})

			// 发送离开消息
			leaveMsg := &Message{
				Type:      "system",
				StreamID:  streamID,
				Content:   client.Username + " left the stream",
				Timestamp: time.Now().Unix(),
			}
			h.broadcastToStream(streamID, leaveMsg)

			// 如果房间为空，删除房间
			if len(room.Clients) == 0 {
				delete(h.streams, streamID)
			}
		}
	}
}

// 广播消息到指定流
func (h *Hub) broadcastToStream(streamID string, message *Message) {
	h.mutex.RLock()
	room, exists := h.streams[streamID]
	h.mutex.RUnlock()

	if !exists {
		return
	}

	room.mutex.RLock()
	defer room.mutex.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	for client := range room.Clients {
		select {
		case client.Send <- data:
		default:
			close(client.Send)
			delete(room.Clients, client)
		}
	}
}

// 广播消息到所有客户端
func (h *Hub) broadcastMessage(message *Message) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	for client := range h.clients {
		select {
		case client.Send <- data:
		default:
			close(client.Send)
			delete(h.clients, client)
		}
	}
}

// 客户端读取消息
func (c *Client) readPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(512)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket read error: %v", err)
			}
			break
		}

		// 解析消息
		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			continue
		}

		// 设置用户信息
		msg.UserID = c.UserID
		msg.Account = c.Account
		msg.Username = c.Username
		msg.StreamID = c.StreamID
		msg.Timestamp = time.Now().Unix()

		// 处理消息
		c.handleMessage(&msg)
	}
}

// 客户端写入消息
func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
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
		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// 处理消息
func (c *Client) handleMessage(message *Message) {
	switch message.Type {
	case "comment":
		// 处理评论消息
		c.Hub.broadcastToStream(c.StreamID, message)
	case "like":
		// 处理点赞消息
		c.Hub.broadcastToStream(c.StreamID, message)
	case "gift":
		// 处理礼物消息
		c.Hub.broadcastToStream(c.StreamID, message)
	case "join":
		// 处理加入房间消息
		c.Hub.broadcastToStream(c.StreamID, message)
	case "leave":
		// 处理离开房间消息
		c.Hub.broadcastToStream(c.StreamID, message)
	default:
		log.Printf("Unknown message type: %s", message.Type)
	}
}

// 获取房间信息
func (h *Hub) GetRoomInfo(streamID string) (int, bool) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	room, exists := h.streams[streamID]
	if !exists {
		return 0, false
	}

	room.mutex.RLock()
	defer room.mutex.RUnlock()

	return room.ViewerCount, true
}

// 获取所有活跃流
func (h *Hub) GetActiveStreams() []string {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	var streams []string
	for streamID := range h.streams {
		streams = append(streams, streamID)
	}

	return streams
}

// 服务WebSocket连接
func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	// 从查询参数获取用户信息
	userIDStr := r.URL.Query().Get("user_id")
	account := r.URL.Query().Get("account")
	username := r.URL.Query().Get("username")
	streamID := r.URL.Query().Get("stream_id")
	isHostStr := r.URL.Query().Get("is_host")

	// 解析用户ID
	userID := uint(0)
	if userIDStr != "" {
		if id, err := strconv.ParseUint(userIDStr, 10, 32); err == nil {
			userID = uint(id)
		}
	}

	// 解析是否为主播
	isHost := false
	if isHostStr == "true" {
		isHost = true
	}

	// 升级HTTP连接为WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	// 创建客户端
	client := &Client{
		ID:       account,
		UserID:   userID,
		Account:  account,
		Username: username,
		Hub:      hub,
		Conn:     conn,
		Send:     make(chan []byte, 256),
		StreamID: streamID,
		IsHost:   isHost,
	}

	// 注册客户端
	hub.register <- client

	// 启动读写协程
	go client.writePump()
	go client.readPump()
}
