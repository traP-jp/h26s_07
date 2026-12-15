package service

import (
	"context"
	"github.com/traP-jp/h26_07/backend/internal/repository"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (s *QRCodeService) ShowQRCode(ctx context.Context, roomID model.RoomID, user model.UserID) error {
	return s.run(ctx, roomID, ordered, func(store repository.Repository, events *eventQueue) error {
		room, err := getRoomForUpdate(ctx, store, roomID)
		if err != nil {
			return err
		}
		if !room.IsAdmin(user) {
			return model.ErrRoomForbidden
		}
		room.QrCodeVisible = true
		err = store.UpdateRoomQRCode(ctx, roomID, room.QrCodeVisible)
		if err != nil {
			return err
		}
		events.room(event.DisplayShowQRCode{})
		return nil
	})
}

func (s *QRCodeService) HideQRCode(ctx context.Context, roomID model.RoomID, user model.UserID) error {
	return s.run(ctx, roomID, ordered, func(store repository.Repository, events *eventQueue) error {
		room, err := getRoomForUpdate(ctx, store, roomID)
		if err != nil {
			return err
		}
		if !room.IsAdmin(user) {
			return model.ErrRoomForbidden
		}
		room.QrCodeVisible = false
		err = store.UpdateRoomQRCode(ctx, roomID, room.QrCodeVisible)
		if err != nil {
			return err
		}
		events.room(event.DisplayHideQRCode{})
		return nil
	})
}
