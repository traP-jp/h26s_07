package repository

import (
	"context"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type UserRepository interface {
	CreateUsers(ctx context.Context, roomID model.RoomID, users []model.UserID) error
}
