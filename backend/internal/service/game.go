package service

import (
	"context"
	"github.com/traP-jp/h26_07/backend/internal/repository"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (s *GameService) StartGame(ctx context.Context, roomID model.RoomID, user model.UserID) error {
	var savedRoom *model.Room
	var savedResult model.GameStartedResult
	return s.run(ctx, roomID, exclusive, func(repo repository.Repository) error {
		room, err := getRoomForUpdate(ctx, repo, roomID)
		if err != nil {
			return err
		}
		if !room.IsAdmin(user) {
			return model.ErrRoomForbidden
		}
		if room.State == model.RoomStatePlaying {
			return nil
		}

		room.Participants, err = repo.GetParticipants(ctx, roomID)
		if err != nil {
			return err
		}
		cards := make([]model.Card, 0, len(room.Participants))
		for _, participant := range room.Participants {
			card, err := model.MakeRandomCard(participant.UserID)
			if err != nil {
				return err
			}
			cards = append(cards, card)
		}
		result, err := room.StartGame(user, cards)
		if err != nil {
			return err
		}
		if err := repo.UpdateRoomState(ctx, roomID, room.State, room.PickState); err != nil {
			return err
		}
		if err := repo.CreateCards(ctx, roomID, room.Cards); err != nil {
			return err
		}
		if err := repo.CreateCardCells(ctx, room.Cards); err != nil {
			return err
		}
		savedRoom, savedResult = room, result
		return nil
	}, func(sender RoomEventSender) {
		if savedRoom == nil {
			return
		}
		sender.SendRoom(ctx, roomID, event.DisplayGameStarted{})
		for _, update := range savedResult.ParticipantCards {
			sender.SendParticipant(ctx, roomID, update.UserID, event.ParticipantGameStarted{Room: savedRoom, Card: update.Card})
		}
	})
}

func (s *GameService) FinishGame(ctx context.Context, roomID model.RoomID, user model.UserID) error {
	var savedRoom *model.Room
	var savedResult model.GameFinishedResult
	return s.run(ctx, roomID, exclusive, func(repo repository.Repository) error {
		room, err := getRoomForUpdate(ctx, repo, roomID)
		if err != nil {
			return err
		}
		if !room.IsAdmin(user) {
			return model.ErrRoomForbidden
		}
		if room.State == model.RoomStateFinished {
			return nil
		}

		room.Cards, err = repo.GetCards(ctx, roomID)
		if err != nil {
			return err
		}
		room.BingoRecords, err = repo.GetBingoRecords(ctx, roomID)
		if err != nil {
			return err
		}
		result, err := room.FinishGame(user)
		if err != nil {
			return err
		}
		if err := repo.UpdateRoomState(ctx, roomID, room.State, room.PickState); err != nil {
			return err
		}
		savedRoom, savedResult = room, result
		return nil
	}, func(sender RoomEventSender) {
		if savedRoom == nil {
			return
		}
		if savedResult.PickCanceled {
			sender.SendRoom(ctx, roomID, event.DisplayPickCanceled{})
			sender.SendRoom(ctx, roomID, event.ParticipantPickCanceled{})
		}
		for _, update := range savedResult.ParticipantUpdates {
			sender.SendParticipant(ctx, roomID, update.UserID, event.ParticipantGameFinished{
				Room:      savedRoom,
				Card:      update.Card,
				PickState: savedRoom.PickState,
				State:     savedRoom.State,
			})
		}
		sender.SendRoom(ctx, roomID, event.DisplayGameFinished{PickState: savedRoom.PickState, State: savedRoom.State})
	})
}
