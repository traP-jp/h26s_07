package gormrepo

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/traP-jp/h26_07/backend/internal/dbmodel"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
)

func (r *Repository) CreateUsers(ctx context.Context, roomID model.RoomID, users []model.UserID) error {
	rows := make([]dbmodel.RoomUser, 0, len(users))
	for _, user := range users {
		if err := validateUserID(user); err != nil {
			return err
		}
		rows = append(rows, dbmodel.RoomUser{
			RoomID: uuid.UUID(roomID), UserID: string(user), UserName: string(user),
		})
	}
	if len(rows) == 0 {
		return nil
	}
	return gorm.G[dbmodel.RoomUser](r.db, clause.OnConflict{DoNothing: true}).CreateInBatches(ctx, &rows, 500)
}

func validateUserID(userID model.UserID) error {
	if userID == "" {
		return fmt.Errorf("%w: empty user id", repository.ErrInvalidRoomAggregate)
	}
	return nil
}
