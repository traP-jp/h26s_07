package service

import (
	"context"
	"github.com/traP-jp/h26_07/backend/internal/repository"
	"time"

	"github.com/google/uuid"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (s *MessageService) PostMessage(ctx context.Context, roomID model.RoomID, user model.UserID, content string) (*model.Message, error) {
	var result *model.Message
	err := s.run(ctx, roomID, shared, func(repo repository.Repository) error {
		state, err := repo.GetRoomState(ctx, roomID)
		if err != nil {
			return err
		}
		member, err := repo.IsRoomMember(ctx, roomID, user)
		if err != nil {
			return err
		}
		if !member {
			return model.ErrRoomMessageNotAllowed
		}
		if state == model.RoomStateFinished {
			return model.ErrRoomMessageNotPostable
		}
		messageID, err := uuid.NewV7()
		if err != nil {
			return err
		}
		createdMessage, err := model.NewMessage(user, content, time.Now(), model.MessageID(messageID))
		if err != nil {
			return err
		}
		if err := repo.CreateMessage(ctx, roomID, createdMessage); err != nil {
			return err
		}
		result = &createdMessage
		return nil
	}, func(sender RoomEventSender) {
		sender.SendRoom(ctx, roomID, event.ParticipantMessageCreated{Message: *result})
		sender.SendRoom(ctx, roomID, event.DisplayMessageCreated{Message: *result})
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *MessageService) GetMessages(ctx context.Context, roomID model.RoomID, user model.UserID) ([]model.Message, error) {
	var messages []model.Message
	err := s.tx(ctx, func(repo repository.Repository) error {
		member, err := repo.IsRoomMember(ctx, roomID, user)
		if err != nil {
			return err
		}
		if !member {
			// 所属がないときだけ、存在しないルームと権限不足を区別する。
			if _, err := repo.GetRoom(ctx, roomID); err != nil {
				return err
			}
			return model.ErrRoomForbidden
		}
		messages, err = repo.GetMessages(ctx, roomID)
		return err
	})
	return messages, err
}
