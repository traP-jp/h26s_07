package gormrepo

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/dbmodel"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (r *Repository) CreateParticipant(ctx context.Context, roomID model.RoomID, participant model.Participant) error {
	if err := validateUserID(participant.UserID); err != nil {
		return err
	}
	return gorm.G[dbmodel.RoomParticipant](r.db).Create(ctx, &dbmodel.RoomParticipant{
		RoomID: uuid.UUID(roomID), UserID: string(participant.UserID), JoinedAt: participant.JoinedAt,
	})
}

func (r *Repository) GetParticipants(ctx context.Context, roomID model.RoomID) ([]model.Participant, error) {
	rows, err := findRoomParticipants(ctx, r.db, []uuid.UUID{uuid.UUID(roomID)})
	if err != nil {
		return nil, err
	}
	participants := make([]model.Participant, 0, len(rows))
	for _, row := range rows {
		participants = append(participants, participantFromRow(row))
	}
	return participants, nil
}

func participantFromRow(row dbmodel.RoomParticipant) model.Participant {
	return model.Participant{UserID: model.UserID(row.UserID), JoinedAt: row.JoinedAt}
}

func findRoomParticipants(ctx context.Context, db *gorm.DB, roomIDs []uuid.UUID) ([]dbmodel.RoomParticipant, error) {
	return gorm.G[dbmodel.RoomParticipant](db).
		Where("room_id IN ?", roomIDs).
		Order("room_id ASC").Order("joined_at ASC").Order("user_id ASC").
		Find(ctx)
}

func (r *Repository) IsParticipant(ctx context.Context, roomID model.RoomID, user model.UserID) (bool, error) {
	rows, err := gorm.G[dbmodel.RoomParticipant](r.db).
		Select("user_id").Where("room_id = ? AND user_id = ?", uuid.UUID(roomID), string(user)).Find(ctx)
	return len(rows) != 0 && rows[0].UserID == string(user), err
}
