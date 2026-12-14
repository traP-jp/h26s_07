package repository

import (
	"context"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type AdminReader interface {
	GetAdmins(ctx context.Context, roomID model.RoomID) ([]model.UserID, error)
}

type AdminCreator interface {
	CreateAdmins(ctx context.Context, roomID model.RoomID, users []model.UserID) error
}

type AdminRepository interface {
	AdminReader
	AdminCreator
	DeleteAdmins(ctx context.Context, roomID model.RoomID, users []model.UserID) error
}
