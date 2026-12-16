package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/coder/websocket"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"

	authmiddleware "github.com/traP-jp/h26_07/backend/internal/middleware"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
	"github.com/traP-jp/h26_07/backend/internal/service"
	"github.com/traP-jp/h26_07/backend/internal/utils"
)

type RoomWebSocketHandler struct {
	roomService    *service.Services
	hub            *WebSocketHub
	originPatterns []string
}

func NewRoomWebSocketHandler(roomService *service.Services, hub *WebSocketHub, originPatterns []string) *RoomWebSocketHandler {
	return &RoomWebSocketHandler{
		roomService:    roomService,
		hub:            hub,
		originPatterns: append([]string(nil), originPatterns...),
	}
}

func (h *RoomWebSocketHandler) Connect(c *echo.Context) error {
	userID := authmiddleware.UserID(c.Request().Context())
	roomID, ok := parseRoomIDParam(c)
	if !ok {
		return c.JSON(http.StatusBadRequest, openapi.Error{Message: "Invalid roomId"})
	}
	mode := openapi.WebSocketMode(c.QueryParam("mode"))
	if !mode.Valid() {
		return c.JSON(http.StatusBadRequest, openapi.Error{Message: "invalid websocket mode"})
	}

	unlock := h.roomService.LockRoom(roomID)
	defer func() {
		if unlock != nil {
			unlock()
		}
	}()
	var room *model.Room
	var err error
	if mode == openapi.Participant {
		room, err = h.roomService.GetParticipantSnapshot(c.Request().Context(), roomID, userID)
	} else {
		room, err = h.roomService.GetDisplaySnapshot(c.Request().Context(), roomID)
	}
	if errors.Is(err, model.ErrRoomForbidden) {
		return c.JSON(http.StatusForbidden, openapi.Error{Message: "participant websocket requires room participant"})
	}
	if err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			// ブラウザはハンドシェイクの HTTP ステータスを読めない。削除中に
			// オフラインだったクライアントにも、再接続時に終了理由を伝える。
			if strings.EqualFold(c.Request().Header.Get("Upgrade"), "websocket") {
				unlock()
				unlock = nil
				conn, err := websocket.Accept(c.Response(), c.Request(), &websocket.AcceptOptions{OriginPatterns: h.originPatterns})
				if err == nil {
					_ = conn.Close(roomDeletedStatus, "room not found")
				}
				return nil
			}

			return c.JSON(http.StatusNotFound, openapi.Error{Message: "room not found"})
		}
		return c.JSON(http.StatusInternalServerError, openapi.Error{Message: "Internal Server Error"})
	}

	initialEvent, ok, err := buildInitializedEvent(room, mode, userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, openapi.Error{Message: "Internal Server Error"})
	}
	if !ok {
		return c.JSON(http.StatusBadRequest, openapi.Error{Message: "invalid websocket mode"})
	}
	initialPayload, err := marshalWebSocketEvent(mode, initialEvent)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, openapi.Error{Message: "Internal Server Error"})
	}

	conn, err := websocket.Accept(c.Response(), c.Request(), &websocket.AcceptOptions{
		OriginPatterns: h.originPatterns,
	})
	if err != nil {
		return nil
	}
	ctx := conn.CloseRead(context.Background())

	client := &webSocketClient{
		hub:    h.hub,
		roomID: roomID,
		userID: userID,
		mode:   mode,
		conn:   conn,
		ctx:    ctx,
		send:   make(chan []byte, 64),
	}
	if !client.enqueue(initialPayload) {
		client.close()
		return nil
	}
	h.hub.register(client)
	unlock()
	unlock = nil
	go client.writeLoop()

	<-ctx.Done()
	client.close()
	return nil
}

func parseRoomIDParam(c *echo.Context) (model.RoomID, bool) {
	roomID, err := uuid.Parse(c.Param("roomId"))
	if err != nil {
		return model.RoomID{}, false
	}
	return model.RoomID(roomID), true
}

func buildInitializedEvent(room *model.Room, mode openapi.WebSocketMode, userID model.UserID) (any, bool, error) {
	switch mode {
	case openapi.Participant:
		body := openapi.ParticipantInitializedBody{
			ActivityLog: utils.ConvertActivityLogToOpenAPI(room.ActivityLog()),
			State:       openapi.RoomState(room.State),
			Settings:    convertRoomSettingsToOpenAPI(room.Settings),
			PickState:   openapi.PickState(room.PickState),
			PickedBalls: utils.ConvertPickedBallsToOpenAPI(room.PickedBalls),
		}
		if room.State != model.RoomStateWaiting {
			if card, ok := room.CardByUserID(userID); ok {
				body.Card = new(utils.ConvertCardToOpenAPI(room, card))
			}
		}
		return openapi.ParticipantInitializedEvent{
			Type: openapi.ParticipantInitializedEventTypeInitialized,
			Body: body,
		}, true, nil
	case openapi.Display:
		participants := make([]openapi.User, 0, len(room.Participants))
		for _, participant := range room.Participants {
			participants = append(participants, openapi.User{UserID: string(participant.UserID)})
		}
		return openapi.DisplayInitializedEvent{
			Type: openapi.DisplayInitializedEventTypeInitialized,
			Body: openapi.DisplayInitializedBody{
				Participants:  participants,
				ActivityLog:   utils.ConvertActivityLogToOpenAPI(room.ActivityLog()),
				State:         openapi.RoomState(room.State),
				Settings:      convertRoomSettingsToOpenAPI(room.Settings),
				PickState:     openapi.PickState(room.PickState),
				PickedBalls:   utils.ConvertPickedBallsToOpenAPI(room.PickedBalls),
				QrCodeVisible: room.QrCodeVisible,
			},
		}, true, nil
	default:
		return nil, false, nil
	}
}
