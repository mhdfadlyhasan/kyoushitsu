package ws

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = (pongWait * 9) / 10
)

// Client is a single authenticated WebSocket connection in a session.
type Client struct {
	SessionID int64
	Role      string

	conn *websocket.Conn
	send chan []byte
}

// NewClient returns a client bound to conn.
func NewClient(conn *websocket.Conn, sessionID int64, role string) *Client {
	return &Client{
		SessionID: sessionID,
		Role:      role,
		conn:      conn,
		send:      make(chan []byte, 16),
	}
}

// Hub tracks session-scoped clients and broadcasts messages to them.
type Hub struct {
	mu      sync.RWMutex
	clients map[int64]map[*Client]struct{}
}

// NewHub returns an empty hub.
func NewHub() *Hub {
	return &Hub{clients: make(map[int64]map[*Client]struct{})}
}

// add registers a client to its session.
func (h *Hub) add(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	set := h.clients[c.SessionID]
	if set == nil {
		set = make(map[*Client]struct{})
		h.clients[c.SessionID] = set
	}
	set[c] = struct{}{}
}

// remove unregisters a client from its session.
func (h *Hub) remove(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	set := h.clients[c.SessionID]
	if set == nil {
		return
	}
	delete(set, c)
	if len(set) == 0 {
		delete(h.clients, c.SessionID)
	}
}

// Broadcast sends msg to every client of a session with the given role. If a
// client's send buffer is full the message is dropped (best-effort).
func (h *Hub) Broadcast(sessionID int64, role string, msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for c := range h.clients[sessionID] {
		if c.Role != role {
			continue
		}
		select {
		case c.send <- msg:
		default:
		}
	}
}

// Run registers the client with the hub and services the connection until it
// closes.
func (c *Client) Run(hub *Hub) {
	hub.add(c)
	defer hub.remove(c)

	done := make(chan struct{})
	go c.writePump(done)
	defer func() {
		close(done)
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(1024)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
	}
}

func (c *Client) writePump(done chan struct{}) {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return
		case msg := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
