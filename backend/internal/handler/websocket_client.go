package handler

import (
	"context"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
)

type webSocketClient struct {
	hub    *WebSocketHub
	roomID model.RoomID
	userID model.UserID
	mode   openapi.WebSocketMode
	conn   *websocket.Conn
	ctx    context.Context
	send   chan []byte

	mu        sync.Mutex
	closed    bool
	closeOnce sync.Once
}

func (c *webSocketClient) enqueue(payload []byte) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return false
	}
	select {
	case c.send <- payload:
		return true
	default:
		return false
	}
}

func (c *webSocketClient) writeLoop() {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	defer c.close()
	for {
		select {
		case <-c.ctx.Done():
			return
		case payload, ok := <-c.send:
			if !ok {
				return
			}
			ctx, cancel := context.WithTimeout(c.ctx, 10*time.Second)
			err := c.conn.Write(ctx, websocket.MessageText, payload)
			cancel()
			if err != nil {
				return
			}
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(c.ctx, 10*time.Second)
			err := c.conn.Ping(ctx)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

func (c *webSocketClient) close() {
	c.closeWithStatus(websocket.StatusNormalClosure, "connection closed")
}

func (c *webSocketClient) closeWithStatus(code websocket.StatusCode, reason string) {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		c.closed = true
		close(c.send)
		c.mu.Unlock()
		c.hub.unregister(c)
		// 接続終了処理が他のクライアントへの配信を妨げないよう、別の処理で実行する。
		go func() { _ = c.conn.Close(code, reason) }()
	})
}
