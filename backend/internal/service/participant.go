package service

import (
	"context"
	"github.com/traP-jp/h26_07/backend/internal/repository"
	"time"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (s *ParticipantService) PostParticipants(ctx context.Context, roomID model.RoomID, user model.UserID) error {
	return s.run(ctx, roomID, concurrent, func(store repository.Repository, events *eventQueue) error {
		state, err := store.GetRoomStateForShare(ctx, roomID)
		if err != nil {
			return err
		}
		// 同一ユーザーの同時参加だけを room_users の複合主キーで直列化してから参加済みか確認する。
		if err := store.CreateUsers(ctx, roomID, []model.UserID{user}); err != nil {
			return err
		}
		joined, err := store.IsParticipant(ctx, roomID, user)
		if err != nil || joined {
			return err
		}
		if !state.CanJoin() {
			return model.ErrRoomNotJoinable
		}
		now := time.Now()
		if err := store.CreateParticipant(ctx, roomID, model.Participant{UserID: user, JoinedAt: now}); err != nil {
			return err
		}
		// 参加一覧を使う表示画面にだけ参加者追加を通知する。
		events.room(event.DisplayParticipantJoined{UserID: user})
		return nil
	})
}
