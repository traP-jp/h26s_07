package service

import (
	"context"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

type RoomEventSender interface {
	CloseDeletedRoom(roomID model.RoomID)
	SendRoom(ctx context.Context, roomID model.RoomID, event event.Event) error
	SendParticipant(ctx context.Context, roomID model.RoomID, userID model.UserID, event event.Event) error
}
