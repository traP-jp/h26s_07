package service

import (
	"context"
	"github.com/traP-jp/h26_07/backend/internal/repository"
	"time"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (s *ParticipantService) PostParticipants(ctx context.Context, roomID model.RoomID, user model.UserID) error {
	var joinedNow bool
	return s.run(ctx, roomID, shared, func(repo repository.Repository) error {
		state, err := repo.GetRoomStateForShare(ctx, roomID)
		if err != nil {
			return err
		}
		// 同一ユーザーの同時参加だけを room_users の複合主キーで直列化してから参加済みか確認する。
		if err := repo.CreateUsers(ctx, roomID, []model.UserID{user}); err != nil {
			return err
		}
		joined, err := repo.IsParticipant(ctx, roomID, user)
		if err != nil || joined {
			return err
		}
		if !state.CanJoin() {
			return model.ErrRoomNotJoinable
		}
		now := time.Now()
		if err := repo.CreateParticipant(ctx, roomID, model.Participant{UserID: user, JoinedAt: now}); err != nil {
			return err
		}
		// 参加一覧を使う表示画面にだけ参加者追加を通知する。
		joinedNow = true
		return nil
	}, func(sender RoomEventSender) {
		if !joinedNow {
			return
		}
		sender.SendRoom(ctx, roomID, event.DisplayParticipantJoined{UserID: user})
	})
}
