package service

import (
	"context"
	"github.com/traP-jp/h26_07/backend/internal/repository"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (s *QueryService) ListRooms(ctx context.Context) ([]model.RoomSummary, error) {
	var rooms []*model.Room
	err := s.tx(ctx, func(store repository.Repository) error {
		var err error
		rooms, err = store.GetRooms(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}
	summaries := make([]model.RoomSummary, 0, len(rooms))
	for _, room := range rooms {
		summaries = append(summaries, room.Summary())
	}
	return summaries, nil
}

// 複数の SELECT で構成する初期状態は同じトランザクションで読み取る。
func (s *QueryService) GetRoomDetail(ctx context.Context, id model.RoomID, user model.UserID) (model.RoomSummary, error) {
	var detail model.RoomSummary
	err := s.tx(ctx, func(store repository.Repository) error {
		room, err := store.GetRoom(ctx, id)
		if err != nil {
			return err
		}
		member, err := store.IsRoomMember(ctx, id, user)
		if err != nil {
			return err
		}
		if !member {
			return model.ErrRoomForbidden
		}
		room.Participants, err = store.GetParticipants(ctx, id)
		if err != nil {
			return err
		}
		if err := loadSettingsAndRecords(ctx, store, room); err != nil {
			return err
		}
		detail = room.Summary()
		return nil
	})
	return detail, err
}

func (s *QueryService) GetParticipantSnapshot(ctx context.Context, id model.RoomID, user model.UserID) (*model.Room, error) {
	var snapshot *model.Room
	err := s.tx(ctx, func(store repository.Repository) error {
		room, err := store.GetRoom(ctx, id)
		if err != nil {
			return err
		}
		joined, err := store.IsParticipant(ctx, id, user)
		if err != nil {
			return err
		}
		if !joined {
			return model.ErrRoomForbidden
		}
		if room.State != model.RoomStateWaiting {
			card, err := store.GetOwnerCard(ctx, id, user)
			if err != nil {
				return err
			}
			if card != nil {
				room.Cards = []model.Card{*card}
			}
		}
		if err := loadSnapshot(ctx, store, room); err != nil {
			return err
		}
		snapshot = room
		return nil
	})
	return snapshot, err
}

func (s *QueryService) GetDisplaySnapshot(ctx context.Context, id model.RoomID) (*model.Room, error) {
	var snapshot *model.Room
	err := s.tx(ctx, func(store repository.Repository) error {
		room, err := store.GetRoom(ctx, id)
		if err != nil {
			return err
		}
		room.Participants, err = store.GetParticipants(ctx, id)
		if err != nil {
			return err
		}
		if err := loadSnapshot(ctx, store, room); err != nil {
			return err
		}
		snapshot = room
		return nil
	})
	return snapshot, err
}

func loadSnapshot(ctx context.Context, store repository.Repository, room *model.Room) error {
	var err error
	room.PickedBalls, err = store.GetPickedBalls(ctx, room.RoomID)
	if err != nil {
		return err
	}
	return loadSettingsAndRecords(ctx, store, room)
}

func loadSettingsAndRecords(ctx context.Context, store repository.Repository, room *model.Room) error {
	var err error
	room.Settings.Admins, err = store.GetAdmins(ctx, room.RoomID)
	if err != nil {
		return err
	}
	room.BingoRecords, err = store.GetBingoRecords(ctx, room.RoomID)
	if err != nil {
		return err
	}
	room.ReachRecords, err = store.GetReachRecords(ctx, room.RoomID)
	return err
}
