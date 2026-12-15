package service

import (
	"context"

	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
)

type adminStore interface {
	repository.AdminRepository
	repository.UserRepository
}
type lockedRoomReader interface {
	repository.RoomRepository
	repository.AdminRepository
}

func getRoomForUpdate(ctx context.Context, s lockedRoomReader, roomID model.RoomID) (*model.Room, error) {
	room, err := s.GetRoomForUpdate(ctx, roomID)
	if err != nil {
		return nil, err
	}
	room.Settings.Admins, err = s.GetAdmins(ctx, roomID)
	return room, err
}

func loadRoomGameData(ctx context.Context, s PickStore, room *model.Room) error {
	var err error
	room.Cards, err = s.GetCards(ctx, room.RoomID)
	if err != nil {
		return err
	}
	room.PickedBalls, err = s.GetPickedBalls(ctx, room.RoomID)
	if err != nil {
		return err
	}
	room.BingoRecords, err = s.GetBingoRecords(ctx, room.RoomID)
	if err != nil {
		return err
	}
	room.ReachRecords, err = s.GetReachRecords(ctx, room.RoomID)
	return err
}
