package gormrepo

import (
	"context"
	"errors"
	"fmt"
	"strings"

	driverMySQL "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/traP-jp/h26_07/backend/internal/dbmodel"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
)

func (r *Repository) CreateRoom(ctx context.Context, room *model.Room) error {
	if room == nil {
		return fmt.Errorf("%w: room is nil", repository.ErrInvalidRoomAggregate)
	}
	row := dbmodel.Room{
		RoomID:              uuid.UUID(room.RoomID),
		RoomCode:            string(room.RoomCode),
		State:               string(room.State),
		PickState:           string(room.PickState),
		QRCodeVisible:       room.QrCodeVisible,
		SettingsName:        room.Settings.Name,
		SettingsDescription: room.Settings.Description,
	}
	if err := gorm.G[dbmodel.Room](r.db).Create(ctx, &row); err != nil {
		if isRoomCodeConflict(err) {
			return repository.ErrRoomCodeConflict
		}
		return err
	}
	room.CreatedAt, room.UpdatedAt = row.CreatedAt, row.UpdatedAt
	return nil
}

func isRoomCodeConflict(err error) bool {
	var mysqlErr *driverMySQL.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 && strings.Contains(mysqlErr.Message, "uq_rooms_room_code") {
		return true
	}
	return strings.Contains(err.Error(), "UNIQUE constraint failed: rooms.room_code")
}

func (r *Repository) GetRoom(ctx context.Context, roomID model.RoomID) (*model.Room, error) {
	row, err := gorm.G[dbmodel.Room](r.db).
		Where("room_id = ?", uuid.UUID(roomID)).
		First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, model.ErrRoomNotFound
	}
	if err != nil {
		return nil, err
	}
	return roomFromRow(row), nil
}

func (r *Repository) GetRoomForUpdate(ctx context.Context, roomID model.RoomID) (*model.Room, error) {
	row, err := gorm.G[dbmodel.Room](r.db, clause.Locking{Strength: "UPDATE"}).
		Where("room_id = ?", uuid.UUID(roomID)).
		First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, model.ErrRoomNotFound
	}
	if err != nil {
		return nil, err
	}
	return roomFromRow(row), nil
}

func (r *Repository) UpdateRoomSettings(ctx context.Context, roomID model.RoomID, settings model.RoomSettings) error {
	_, err := gorm.G[dbmodel.Room](r.db).
		Where("room_id = ?", uuid.UUID(roomID)).
		Select("SettingsName", "SettingsDescription").
		Updates(ctx, dbmodel.Room{SettingsName: settings.Name, SettingsDescription: settings.Description})
	return err
}

func (r *Repository) UpdateRoomState(ctx context.Context, roomID model.RoomID, state model.RoomState, pickState model.RoomPickState) error {
	_, err := gorm.G[dbmodel.Room](r.db).
		Where("room_id = ?", uuid.UUID(roomID)).
		Select("State", "PickState").
		Updates(ctx, dbmodel.Room{State: string(state), PickState: string(pickState)})
	return err
}

func (r *Repository) UpdateRoomPickState(ctx context.Context, roomID model.RoomID, pickState model.RoomPickState) error {
	_, err := gorm.G[dbmodel.Room](r.db).
		Where("room_id = ?", uuid.UUID(roomID)).
		Select("PickState").
		Updates(ctx, dbmodel.Room{PickState: string(pickState)})
	return err
}

func (r *Repository) UpdateRoomQRCode(ctx context.Context, roomID model.RoomID, visible bool) error {
	_, err := gorm.G[dbmodel.Room](r.db).
		Where("room_id = ?", uuid.UUID(roomID)).
		Select("QRCodeVisible").
		Updates(ctx, dbmodel.Room{QRCodeVisible: visible})
	return err
}

func (r *Repository) GetRoomState(ctx context.Context, roomID model.RoomID) (model.RoomState, error) {
	row, err := gorm.G[dbmodel.Room](r.db).
		Select("state").Where("room_id = ?", uuid.UUID(roomID)).Take(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", model.ErrRoomNotFound
	}
	return model.RoomState(row.State), err
}

func (r *Repository) GetRoomStateForShare(ctx context.Context, roomID model.RoomID) (model.RoomState, error) {
	row, err := gorm.G[dbmodel.Room](r.db, clause.Locking{Strength: "SHARE"}).
		Select("state").Where("room_id = ?", uuid.UUID(roomID)).Take(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", model.ErrRoomNotFound
	}
	return model.RoomState(row.State), err
}

func roomFromRow(row dbmodel.Room) *model.Room {
	return &model.Room{
		RoomID:        model.RoomID(row.RoomID),
		RoomCode:      model.RoomCode(row.RoomCode),
		State:         model.RoomState(row.State),
		PickState:     model.RoomPickState(row.PickState),
		QrCodeVisible: row.QRCodeVisible,
		Settings: model.RoomSettings{
			Name:        row.SettingsName,
			Description: row.SettingsDescription,
			Admins:      []model.UserID{},
		},
		Participants: []model.Participant{},
		Cards:        []model.Card{},
		PickedBalls:  []model.BallNumber{},
		BingoRecords: []model.BingoRecord{},
		ReachRecords: []model.ReachRecord{},
		Messages:     []model.Message{},
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}

func (r *Repository) DeleteRoom(ctx context.Context, id model.RoomID) error {
	tx := r.db.WithContext(ctx)
	roomID := uuid.UUID(id)
	cards := tx.Model(&dbmodel.RoomCard{}).Select("card_id").Where("room_id = ?", roomID)
	if err := tx.Where("card_id IN (?)", cards).Delete(&dbmodel.RoomCardCell{}).Error; err != nil {
		return err
	}
	for _, table := range []any{
		&dbmodel.RoomMessage{}, &dbmodel.RoomBingoRecord{}, &dbmodel.RoomReachRecord{},
		&dbmodel.RoomCard{}, &dbmodel.RoomPickedBall{}, &dbmodel.RoomParticipant{},
		&dbmodel.RoomAdmin{}, &dbmodel.RoomUser{},
	} {
		if err := tx.Where("room_id = ?", roomID).Delete(table).Error; err != nil {
			return err
		}
	}
	result := tx.Where("room_id = ?", roomID).Delete(&dbmodel.Room{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return model.ErrRoomNotFound
	}
	return nil
}
