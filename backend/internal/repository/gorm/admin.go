package gormrepo

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/dbmodel"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (r *Repository) CreateAdmins(ctx context.Context, roomID model.RoomID, users []model.UserID) error {
	rows := make([]dbmodel.RoomAdmin, 0, len(users))
	for _, user := range users {
		if err := validateUserID(user); err != nil {
			return err
		}
		rows = append(rows, dbmodel.RoomAdmin{RoomID: uuid.UUID(roomID), UserID: string(user)})
	}
	return createInBatches(ctx, r.db, rows)
}

func (r *Repository) DeleteAdmins(ctx context.Context, roomID model.RoomID, users []model.UserID) error {
	if len(users) == 0 {
		return nil
	}
	_, err := gorm.G[dbmodel.RoomAdmin](r.db).
		Where("room_id = ? AND user_id IN ?", uuid.UUID(roomID), users).
		Delete(ctx)
	return err
}

func (r *Repository) GetAdmins(ctx context.Context, roomID model.RoomID) ([]model.UserID, error) {
	rows, err := findRoomAdmins(ctx, r.db, []uuid.UUID{uuid.UUID(roomID)})
	if err != nil {
		return nil, err
	}
	admins := make([]model.UserID, 0, len(rows))
	for _, row := range rows {
		admins = append(admins, model.UserID(row.UserID))
	}
	return admins, nil
}

func findRoomAdmins(ctx context.Context, db *gorm.DB, roomIDs []uuid.UUID) ([]dbmodel.RoomAdmin, error) {
	return gorm.G[dbmodel.RoomAdmin](db).
		Where("room_id IN ?", roomIDs).
		Order("room_id ASC").Order("user_id ASC").
		Find(ctx)
}
