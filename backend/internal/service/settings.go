package service

import (
	"context"
	"github.com/traP-jp/h26_07/backend/internal/repository"
	"slices"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

type RoomSettingsUpdate struct {
	Name        string
	Description string
	Admins      *[]model.UserID
}

func (s *SettingsService) PutSettings(
	ctx context.Context,
	roomID model.RoomID,
	user model.UserID,
	input RoomSettingsUpdate,
) (model.RoomSettings, error) {
	var result model.RoomSettings
	err := s.run(ctx, roomID, exclusive, func(repo repository.Repository) error {
		room, err := getRoomForUpdate(ctx, repo, roomID)
		if err != nil {
			return err
		}
		previousAdmins := room.Settings.Admins
		admins := append([]model.UserID(nil), previousAdmins...)
		if input.Admins != nil {
			admins = append([]model.UserID(nil), *input.Admins...)
		}
		settings := model.RoomSettings{
			Name:        input.Name,
			Description: input.Description,
			Admins:      admins,
		}
		if !room.IsAdmin(user) {
			return model.ErrRoomForbidden
		}
		if room.State == model.RoomStateFinished {
			return model.ErrRoomNotConfigurable
		}
		if !settings.Valid() {
			return model.ErrRoomSettingsInvalid
		}
		room.Settings = settings
		if err := repo.UpdateRoomSettings(ctx, roomID, room.Settings); err != nil {
			return err
		}
		if err := updateRoomAdmins(ctx, repo, room, previousAdmins); err != nil {
			return err
		}
		result = room.Settings
		return nil
	}, func(sender RoomEventSender) {
		sender.SendRoom(ctx, roomID, event.DisplayGameSettingsUpdated{Settings: result})
		sender.SendRoom(ctx, roomID, event.ParticipantGameSettingsUpdated{Settings: result})
	})
	return result, err
}

func createRoomAdmins(ctx context.Context, s repository.Repository, roomID model.RoomID, admins []model.UserID) error {
	if err := s.CreateUsers(ctx, roomID, admins); err != nil {
		return err
	}
	return s.CreateAdmins(ctx, roomID, admins)
}

func updateRoomAdmins(ctx context.Context, s repository.Repository, room *model.Room, previousAdmins []model.UserID) error {
	admins := sortedRoomUsers(room.Settings.Admins)
	var removed, added []model.UserID
	for _, user := range previousAdmins {
		if !slices.Contains(admins, user) {
			removed = append(removed, user)
		}
	}
	for _, user := range admins {
		if !slices.Contains(previousAdmins, user) {
			added = append(added, user)
		}
	}
	if err := s.DeleteAdmins(ctx, room.RoomID, removed); err != nil {
		return err
	}
	return createRoomAdmins(ctx, s, room.RoomID, added)
}

func sortedRoomUsers(users []model.UserID) []model.UserID {
	return slices.Compact(slices.Sorted(slices.Values(users)))
}
