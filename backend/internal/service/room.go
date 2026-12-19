package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"github.com/google/uuid"

	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
)

func (s *RoomService) CreateRoom(ctx context.Context, settings model.RoomSettings, creator model.UserID) (*model.Room, error) {
	if !settings.HasAdmin(creator) {
		settings.Admins = append(settings.Admins, creator)
	}
	if !settings.Valid() {
		return nil, model.ErrRoomSettingsInvalid
	}
	uuid, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	for {
		generatedCode, err := random6Digits()
		if err != nil {
			return nil, err
		}
		room := model.NewRoom(model.RoomID(uuid), model.RoomCode(generatedCode), settings)
		err = s.tx(ctx, func(repo repository.Repository) error {
			if err := repo.CreateRoom(ctx, room); err != nil {
				return err
			}
			return createRoomAdmins(ctx, repo, room.RoomID, sortedRoomUsers(room.Settings.Admins))
		})
		if errors.Is(err, repository.ErrRoomCodeConflict) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return room, nil
	}
}

func random6Digits() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func (s *RoomService) DeleteRoom(ctx context.Context, id model.RoomID, actor model.UserID) error {
	return s.run(ctx, id, exclusive, func(repo repository.Repository) error {
		room, err := getRoomForUpdate(ctx, repo, id)
		if err != nil {
			return err
		}
		if !room.IsAdmin(actor) {
			return model.ErrRoomForbidden
		}
		return repo.DeleteRoom(ctx, id)
	}, func(sender RoomEventSender) {
		sender.CloseDeletedRoom(id)
	})
}
