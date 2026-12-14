package repository

import (
	"context"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type MembershipReader interface {
	IsRoomMember(ctx context.Context, roomID model.RoomID, user model.UserID) (bool, error)
}

type MessageReader interface {
	GetMessages(ctx context.Context, roomID model.RoomID) ([]model.Message, error)
}

type MessageRepository interface {
	MessageReader
	CreateMessage(ctx context.Context, roomID model.RoomID, message model.Message) error
}
