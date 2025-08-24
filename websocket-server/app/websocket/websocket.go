package websocket

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许所有来源
	},
}

// ServeWs 处理WebSocket连接
func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	client := &Client{
		hub:  hub,
		send: make(chan []byte, 256),
	}

	hub.register <- client

	// 启动goroutine处理客户端消息
	go func() {
		defer func() {
			hub.unregister <- client
			conn.Close()
		}()

		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				log.Printf("WebSocket read error: %v", err)
				break
			}

			// 广播消息给所有客户端
			hub.broadcast <- message
		}
	}()

	// 启动goroutine发送消息给客户端
	go func() {
		defer conn.Close()

		for {
			select {
			case message, ok := <-client.send:
				if !ok {
					conn.WriteMessage(websocket.CloseMessage, []byte{})
					return
				}

				w, err := conn.NextWriter(websocket.TextMessage)
				if err != nil {
					return
				}

				w.Write(message)

				if err := w.Close(); err != nil {
					return
				}
			}
		}
	}()
}

// ServeWebRTC 处理WebRTC连接（简化实现）
func ServeWebRTC(hub *Hub, w http.ResponseWriter, r *http.Request) {
	// 简化实现：返回WebRTC配置信息
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{
		"status": "ok",
		"message": "WebRTC endpoint ready",
		"ice_servers": [
			{"urls": "stun:stun.l.google.com:19302"}
		]
	}`))
}
