package repository

import (
	"context"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type AdminRepository interface {
	GetAdmins(ctx context.Context, roomID model.RoomID) ([]model.UserID, error)
	CreateAdmins(ctx context.Context, roomID model.RoomID, users []model.UserID) error
	DeleteAdmins(ctx context.Context, roomID model.RoomID, users []model.UserID) error
}
