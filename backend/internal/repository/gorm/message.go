package gormrepo

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/dbmodel"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (r *Repository) CreateMessage(ctx context.Context, roomID model.RoomID, message model.Message) error {
	if err := validateUserID(message.Author); err != nil {
		return err
	}
	return gorm.G[dbmodel.RoomMessage](r.db).Create(ctx, &dbmodel.RoomMessage{
		MessageID: uuid.UUID(message.MessageID), RoomID: uuid.UUID(roomID),
		AuthorUserID: string(message.Author), Content: message.Content, CreatedAt: message.CreatedAt,
	})
}

func (r *Repository) GetMessages(ctx context.Context, roomID model.RoomID) ([]model.Message, error) {
	rows, err := gorm.G[dbmodel.RoomMessage](r.db).
		Where("room_id = ?", uuid.UUID(roomID)).
		Order("created_at ASC").Order("message_id ASC").Find(ctx)
	if err != nil {
		return nil, err
	}
	messages := make([]model.Message, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, model.Message{
			MessageID: model.MessageID(row.MessageID), Author: model.UserID(row.AuthorUserID),
			Content: row.Content, CreatedAt: row.CreatedAt,
		})
	}
	return messages, nil
}

func (r *Repository) IsRoomMember(ctx context.Context, roomID model.RoomID, user model.UserID) (bool, error) {
	id := uuid.UUID(roomID)
	rows, err := gorm.G[struct{ UserID string }](r.db).Raw(`
		SELECT user_id FROM room_participants WHERE room_id = ? AND user_id = ?
		UNION ALL
		SELECT user_id FROM room_admins WHERE room_id = ? AND user_id = ?`,
		id, string(user), id, string(user)).Find(ctx)
	if err != nil {
		return false, err
	}
	// DB の照合順序にかかわらず、ユーザー ID は完全一致で判定する。
	for _, row := range rows {
		if row.UserID == string(user) {
			return true, nil
		}
	}
	return false, nil
}
