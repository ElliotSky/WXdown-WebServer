package websocket

import (
	"encoding/json"
	"sync"

	gorilla "github.com/gorilla/websocket"
	"wxdown-webserver-v3/pkg/logger"
)

// Hub WebSocket Hub
type Hub struct {
	// 已注册的客户端
	clients map[*Client]bool

	// 每个用户的连接数（用于限制）
	userConnections map[uint]int

	// 客户端注册
	register chan *Client

	// 客户端注销
	unregister chan *Client

	// 广播消息
	broadcast chan []byte

	// 互斥锁
	mu sync.RWMutex

	// 每个用户最大连接数
	maxConnectionsPerUser int
}

// Register 注册客户端
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// NewHub 创建新的Hub
func NewHub() *Hub {
	return &Hub{
		clients:               make(map[*Client]bool),
		userConnections:       make(map[uint]int),
		register:              make(chan *Client),
		unregister:            make(chan *Client),
		broadcast:             make(chan []byte, 256),
		maxConnectionsPerUser: 5, // 每个用户最多5个连接
	}
}

// Run 运行Hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			// 检查用户连接数限制
			connCount := h.userConnections[client.userID]
			if connCount >= h.maxConnectionsPerUser {
				logger.L().Warn("ws_conn_limit", "user_id", client.userID, "limit", h.maxConnectionsPerUser)
				// 关闭该用户最早的连接
				for c := range h.clients {
					if c.userID == client.userID {
						delete(h.clients, c)
						close(c.send)
						c.conn.Close()
						h.userConnections[client.userID]--
						break
					}
				}
			}
			h.clients[client] = true
			h.userConnections[client.userID]++
			h.mu.Unlock()
			logger.L().Info("ws_client_connected", "clients", len(h.clients), "user_id", client.userID, "user_conns", h.userConnections[client.userID])

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				h.userConnections[client.userID]--
				if h.userConnections[client.userID] <= 0 {
					delete(h.userConnections, client.userID)
				}
			}
			h.mu.Unlock()
			logger.L().Info("ws_client_disconnected", "clients", len(h.clients))

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

// BroadcastMessage 广播消息给所有客户端
func (h *Hub) BroadcastMessage(messageType string, data interface{}) {
	msg := Message{
		Type: messageType,
		Data: data,
	}
	bytes, err := json.Marshal(msg)
	if err != nil {
		logger.L().Warn("ws_message_marshal_failed", "err", err)
		return
	}
	h.broadcast <- bytes
}

// SendToUser 发送消息给特定用户的所有客户端
func (h *Hub) SendToUser(userID uint, messageType string, data interface{}) {
	msg := Message{
		Type: messageType,
		Data: data,
	}
	bytes, err := json.Marshal(msg)
	if err != nil {
		logger.L().Warn("ws_message_marshal_failed", "err", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for client := range h.clients {
		if client.userID == userID {
			select {
			case client.send <- bytes:
			default:
				close(client.send)
				delete(h.clients, client)
			}
		}
	}
}

// Message WebSocket消息
type Message struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

// Client WebSocket客户端
type Client struct {
	hub    *Hub
	conn   *gorilla.Conn
	send   chan []byte
	userID uint
}

// NewClient 创建新客户端
func NewClient(hub *Hub, conn *gorilla.Conn, userID uint) *Client {
	return &Client{
		hub:    hub,
		conn:   conn,
		send:   make(chan []byte, 256),
		userID: userID,
	}
}

// ReadPump 读取消息
func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if gorilla.IsUnexpectedCloseError(err, gorilla.CloseGoingAway, gorilla.CloseAbnormalClosure) {
				logger.L().Warn("ws_unexpected_close", "err", err, "user_id", c.userID)
			}
			break
		}
	}
}

// WritePump 写入消息
func (c *Client) WritePump() {
	defer c.conn.Close()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(gorilla.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(gorilla.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// 批量发送待发送的消息
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}
		}
	}
}

