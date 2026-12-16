package repository

import (
	"context"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type MessageRepository interface {
	GetMessages(ctx context.Context, roomID model.RoomID) ([]model.Message, error)
	CreateMessage(ctx context.Context, roomID model.RoomID, message model.Message) error
}
