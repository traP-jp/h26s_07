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
	err := s.run(ctx, roomID, concurrent, func(store repository.Repository, events *eventQueue) error {
		state, err := store.GetRoomStateForShare(ctx, roomID)
		if err != nil {
			return err
		}
		member, err := store.IsRoomMember(ctx, roomID, user)
		if err != nil {
			return err
		}
		messageID, err := uuid.NewV7()
		if err != nil {
			return err
		}
		createdMessage, err := model.NewMessage(state, member, user, content, time.Now(), model.MessageID(messageID))
		if err != nil {
			return err
		}
		if err := store.CreateMessage(ctx, roomID, createdMessage); err != nil {
			return err
		}
		events.room(event.ParticipantMessageCreated{Message: createdMessage})
		events.room(event.DisplayMessageCreated{Message: createdMessage})
		result = &createdMessage
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *MessageService) GetMessages(ctx context.Context, roomID model.RoomID, user model.UserID) ([]model.Message, error) {
	var messages []model.Message
	err := s.tx(ctx, func(store repository.Repository) error {
		member, err := store.IsRoomMember(ctx, roomID, user)
		if err != nil {
			return err
		}
		if !member {
			// 所属がないときだけ、存在しないルームと権限不足を区別する。
			if _, err := store.GetRoom(ctx, roomID); err != nil {
				return err
			}
			return model.ErrRoomForbidden
		}
		messages, err = store.GetMessages(ctx, roomID)
		return err
	})
	return messages, err
}
