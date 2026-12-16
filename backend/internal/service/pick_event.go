package service

import (
	"context"
	"slices"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func publishPickFinished(ctx context.Context, sender RoomEventSender, result model.PickFinishedResult) {
	room := result.Room
	newIDs := make(map[model.RecordID]bool, len(result.NewBingoRecords)+len(result.NewReachRecords))
	for _, record := range result.NewBingoRecords {
		newIDs[record.RecordID] = true
	}
	for _, record := range result.NewReachRecords {
		newIDs[record.RecordID] = true
	}
	var entries []model.ActivityLogEntry
	if len(newIDs) > 0 {
		entries = slices.DeleteFunc(room.ActivityLog(), func(entry model.ActivityLogEntry) bool { return !newIDs[entry.ID] })
	}
	sender.SendRoom(ctx, room.RoomID, event.DisplayPickFinished{
		Entries:     entries,
		PickedBall:  result.PickedBall,
		PickState:   room.PickState,
		PickedBalls: room.PickedBalls,
	})

	for _, update := range result.ParticipantUpdates {
		sender.SendParticipant(ctx, room.RoomID, update.UserID, event.ParticipantPickFinished{
			Room:        room,
			Card:        update.Card,
			Changes:     update.CardChanges,
			Entries:     entries,
			PickedBall:  result.PickedBall,
			PickState:   room.PickState,
			PickedBalls: room.PickedBalls,
		})
	}

	if result.AllPicked {
		sender.SendRoom(ctx, room.RoomID, event.DisplayAllPicked{PickedBalls: room.PickedBalls})
		sender.SendRoom(ctx, room.RoomID, event.ParticipantAllPicked{PickedBalls: room.PickedBalls})
	}
}
