package handler

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/coder/websocket"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
)

type participantKey struct {
	roomID model.RoomID
	userID model.UserID
}

type clientSet map[*webSocketClient]struct{}

type WebSocketHub struct {
	mu           sync.RWMutex
	clients      map[model.RoomID]clientSet
	participants map[participantKey]clientSet
}

func NewWebSocketHub() *WebSocketHub {
	return &WebSocketHub{
		clients:      make(map[model.RoomID]clientSet),
		participants: make(map[participantKey]clientSet),
	}
}

func (h *WebSocketHub) register(client *webSocketClient) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[client.roomID]; !ok {
		h.clients[client.roomID] = make(clientSet)
	}
	h.clients[client.roomID][client] = struct{}{}
	if client.mode == openapi.Participant {
		key := participantKey{client.roomID, client.userID}
		if h.participants[key] == nil {
			h.participants[key] = make(clientSet)
		}
		h.participants[key][client] = struct{}{}
	}
}

func (h *WebSocketHub) unregister(client *webSocketClient) {
	h.mu.Lock()
	defer h.mu.Unlock()

	clients := h.clients[client.roomID]
	if clients == nil {
		return
	}
	if client.mode == openapi.Participant {
		key := participantKey{client.roomID, client.userID}
		delete(h.participants[key], client)
		if len(h.participants[key]) == 0 {
			delete(h.participants, key)
		}
	}
	delete(clients, client)
	if len(clients) == 0 {
		delete(h.clients, client.roomID)
	}
}

func (h *WebSocketHub) SendRoom(ctx context.Context, roomID model.RoomID, event event.Event) error {
	h.mu.RLock()
	clientsByRoom := h.clients[roomID]
	// 同じ表示モードには一度だけ JSON 化したデータを配る。
	byMode := make(map[openapi.WebSocketMode][]*webSocketClient, 2)
	for client := range clientsByRoom {
		byMode[client.mode] = append(byMode[client.mode], client)
	}
	h.mu.RUnlock()

	var sendErr error
	for mode, clients := range byMode {
		payload, ok, err := marshalWebSocketEventForMode(mode, event)
		if err != nil {
			sendErr = errors.Join(sendErr, err)
			continue
		}
		if ok {
			sendErr = errors.Join(sendErr, enqueueClients(clients, payload))
		}
	}
	if sendErr != nil {
		slog.ErrorContext(ctx, "room event broadcast failed", "room_id", roomID, "error", sendErr)
	}
	return sendErr
}

func (h *WebSocketHub) SendParticipant(ctx context.Context, roomID model.RoomID, userID model.UserID, event event.Event) error {
	h.mu.RLock()
	targets := h.participants[participantKey{roomID, userID}]
	clients := make([]*webSocketClient, 0, len(targets))
	for client := range targets {
		clients = append(clients, client)
	}
	h.mu.RUnlock()
	if len(clients) == 0 {
		return nil
	}
	payload, err := marshalWebSocketEvent(openapi.Participant, event)
	if err == nil {
		err = enqueueClients(clients, payload)
	}
	if err != nil {
		slog.ErrorContext(ctx, "room event broadcast failed", "room_id", roomID, "user_id", userID, "error", err)
	}
	return err
}

func enqueueClients(clients []*webSocketClient, payload []byte) error {
	var sendErr error
	for _, client := range clients {
		if !client.enqueue(payload) {
			client.closeWithStatus(websocket.StatusTryAgainLater, "client is too slow")
			sendErr = errors.Join(sendErr, errors.New("websocket client send buffer is full"))
		}
	}
	return sendErr
}

// 4004 は削除が確定し再接続できないことをクライアントに伝える。
const roomDeletedStatus websocket.StatusCode = 4004

func (h *WebSocketHub) CloseDeletedRoom(roomID model.RoomID) {
	h.mu.RLock()
	clients := make([]*webSocketClient, 0, len(h.clients[roomID]))
	for client := range h.clients[roomID] {
		clients = append(clients, client)
	}
	h.mu.RUnlock()
	for _, client := range clients {
		client.closeWithStatus(roomDeletedStatus, "room deleted")
	}
}
