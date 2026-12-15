package service

import (
	"context"
	"github.com/traP-jp/h26_07/backend/internal/repository"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (s *GameService) StartGame(ctx context.Context, roomID model.RoomID, user model.UserID) error {
	return s.run(ctx, roomID, ordered, func(store repository.Repository, events *eventQueue) error {
		room, err := getRoomForUpdate(ctx, store, roomID)
		if err != nil {
			return err
		}
		if !room.IsAdmin(user) {
			return model.ErrRoomForbidden
		}
		if room.State == model.RoomStatePlaying {
			return nil
		}

		room.Participants, err = store.GetParticipants(ctx, roomID)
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
		if err := store.UpdateRoomState(ctx, roomID, room.State, room.PickState); err != nil {
			return err
		}
		if err := store.CreateCards(ctx, roomID, room.Cards); err != nil {
			return err
		}
		if err := store.CreateCardCells(ctx, room.Cards); err != nil {
			return err
		}
		events.room(event.DisplayGameStarted{})
		for _, update := range result.ParticipantCards {
			events.participant(update.UserID, event.ParticipantGameStarted{Room: room, Card: update.Card})
		}
		return nil
	})
}

func (s *GameService) FinishGame(ctx context.Context, roomID model.RoomID, user model.UserID) error {
	return s.run(ctx, roomID, ordered, func(store repository.Repository, events *eventQueue) error {
		room, err := getRoomForUpdate(ctx, store, roomID)
		if err != nil {
			return err
		}
		if !room.IsAdmin(user) {
			return model.ErrRoomForbidden
		}
		if room.State == model.RoomStateFinished {
			return nil
		}

		room.Cards, err = store.GetCards(ctx, roomID)
		if err != nil {
			return err
		}
		room.BingoRecords, err = store.GetBingoRecords(ctx, roomID)
		if err != nil {
			return err
		}
		result, err := room.FinishGame(user)
		if err != nil {
			return err
		}
		if err := store.UpdateRoomState(ctx, roomID, room.State, room.PickState); err != nil {
			return err
		}
		if result.PickCanceled {
			events.room(event.DisplayPickCanceled{})
			events.room(event.ParticipantPickCanceled{})
		}
		for _, update := range result.ParticipantUpdates {
			events.participant(update.UserID, event.ParticipantGameFinished{
				Room:      room,
				Card:      update.Card,
				PickState: room.PickState,
				State:     room.State,
			})
		}
		events.room(event.DisplayGameFinished{PickState: room.PickState, State: room.State})
		return nil
	})
}
