package service

import (
	"context"
	"github.com/traP-jp/h26_07/backend/internal/repository"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (s *QRCodeService) ShowQRCode(ctx context.Context, roomID model.RoomID, user model.UserID) error {
	var changed bool
	return s.run(ctx, roomID, exclusive, func(repo repository.Repository) error {
		room, err := getRoomForUpdate(ctx, repo, roomID)
		if err != nil {
			return err
		}
		if !room.IsAdmin(user) {
			return model.ErrRoomForbidden
		}
		room.QrCodeVisible = true
		err = repo.UpdateRoomQRCode(ctx, roomID, room.QrCodeVisible)
		if err != nil {
			return err
		}
		changed = true
		return nil
	}, func(sender RoomEventSender) {
		if !changed {
			return
		}
		sender.SendRoom(ctx, roomID, event.DisplayShowQRCode{})
	})
}

func (s *QRCodeService) HideQRCode(ctx context.Context, roomID model.RoomID, user model.UserID) error {
	var changed bool
	return s.run(ctx, roomID, exclusive, func(repo repository.Repository) error {
		room, err := getRoomForUpdate(ctx, repo, roomID)
		if err != nil {
			return err
		}
		if !room.IsAdmin(user) {
			return model.ErrRoomForbidden
		}
		room.QrCodeVisible = false
		err = repo.UpdateRoomQRCode(ctx, roomID, room.QrCodeVisible)
		if err != nil {
			return err
		}
		changed = true
		return nil
	}, func(sender RoomEventSender) {
		if !changed {
			return
		}
		sender.SendRoom(ctx, roomID, event.DisplayHideQRCode{})
	})
}
