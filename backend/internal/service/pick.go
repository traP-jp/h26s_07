package service

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"time"

	"github.com/google/uuid"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
)

func (s *PickService) StartPick(ctx context.Context, roomID model.RoomID, actor model.UserID) error {
	var domainErr error
	err := s.run(ctx, roomID, exclusive, func(repo repository.Repository) error {
		room, err := getRoomForUpdate(ctx, repo, roomID)
		if err != nil {
			return err
		}

		room.PickedBalls, err = repo.GetPickedBalls(ctx, roomID)
		if err != nil {
			return err
		}
		domainErr = room.StartPick(actor)
		if errors.Is(domainErr, model.ErrNoDrawableBalls) {
			// 球切れ状態をコミットしてから呼び出し元に通知する。
			return repo.UpdateRoomPickState(ctx, roomID, room.PickState)
		}
		if domainErr != nil {
			return domainErr
		}
		if err := repo.UpdateRoomPickState(ctx, roomID, room.PickState); err != nil {
			return err
		}

		return nil
	}, func(sender RoomEventSender) {
		if domainErr != nil {
			return
		}
		sender.SendRoom(ctx, roomID, event.DisplayPickStarted{})
		sender.SendRoom(ctx, roomID, event.ParticipantPickStarted{})
	})
	if err != nil {
		return err
	}
	return domainErr
}

func (s *PickService) CancelPick(ctx context.Context, roomID model.RoomID, actor model.UserID) error {
	var canceled bool
	return s.run(ctx, roomID, exclusive, func(repo repository.Repository) error {
		room, err := getRoomForUpdate(ctx, repo, roomID)
		if err != nil {
			return err
		}
		if !room.IsAdmin(actor) {
			return model.ErrRoomForbidden
		}
		if room.PickState == model.RoomPickStateIdle {
			return nil
		}

		if err := room.CancelPick(actor); err != nil {
			return err
		}

		if err := repo.UpdateRoomPickState(ctx, roomID, room.PickState); err != nil {
			return err
		}

		canceled = true
		return nil
	}, func(sender RoomEventSender) {
		if !canceled {
			return
		}
		sender.SendRoom(ctx, roomID, event.DisplayPickCanceled{})
		sender.SendRoom(ctx, roomID, event.ParticipantPickCanceled{})
	})
}

func (s *PickService) FinishPick(ctx context.Context, roomID model.RoomID, actor model.UserID) error {
	var savedResult model.PickFinishedResult
	return s.run(ctx, roomID, exclusive, func(repo repository.Repository) error {
		room, err := getRoomForUpdate(ctx, repo, roomID)
		if err != nil {
			return err
		}

		if !room.IsAdmin(actor) {
			return model.ErrRoomForbidden
		}
		if !room.CanFinishPick(actor) {
			return model.ErrRoomPickNotFinishable
		}

		if err := loadRoomGameData(ctx, repo, room); err != nil {
			return err
		}
		picked, err := randomDrawableNumber(room.DrawableNumbers())
		if err != nil {
			return err
		}
		now := time.Now()
		result, err := room.FinishPick(actor, picked, func() (model.RecordID, error) {
			recordID, err := uuid.NewV7()
			if err != nil {
				return model.RecordID{}, err
			}
			return model.RecordID(recordID), nil
		}, now)
		if err != nil {
			return err
		}

		if err := persistPickResult(ctx, repo, result, now); err != nil {
			return err
		}

		savedResult = result
		return nil
	}, func(sender RoomEventSender) {
		publishPickFinished(ctx, sender, savedResult)
	})
}

func persistPickResult(ctx context.Context, s repository.Repository, result model.PickFinishedResult, pickedAt time.Time) error {
	room := result.Room
	if err := s.UpdateRoomPickState(ctx, room.RoomID, room.PickState); err != nil {
		return err
	}
	if err := s.CreatePickedBall(ctx, room.RoomID, result.PickedBall, len(room.PickedBalls), pickedAt); err != nil {
		return err
	}
	updates := make([]repository.CardCellUpdate, 0, len(result.ParticipantUpdates))
	for _, update := range result.ParticipantUpdates {
		for _, cell := range update.ChangedCells {
			updates = append(updates, repository.CardCellUpdate{CardID: update.Card.CardID, Cell: cell})
		}
	}
	if err := s.UpdateCardCells(ctx, updates); err != nil {
		return err
	}
	if err := s.CreateBingoRecords(ctx, room.RoomID, room.Cards, result.NewBingoRecords); err != nil {
		return err
	}
	return s.CreateReachRecords(ctx, room.RoomID, result.NewReachRecords)
}

func randomDrawableNumber(numbers []model.BallNumber) (model.BallNumber, error) {
	if len(numbers) == 0 {
		return 0, model.ErrNoDrawableBalls
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(numbers))))
	if err != nil {
		return 0, err
	}
	return numbers[n.Int64()], nil
}
