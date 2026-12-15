package service

import (
	"slices"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (s *eventQueue) pickFinished(result model.PickFinishedResult) {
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
	s.room(event.DisplayPickFinished{
		Entries:     entries,
		PickedBall:  result.PickedBall,
		PickState:   room.PickState,
		PickedBalls: room.PickedBalls,
	})

	for _, update := range result.ParticipantUpdates {
		s.participant(update.UserID, event.ParticipantPickFinished{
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
		s.room(event.DisplayAllPicked{PickedBalls: room.PickedBalls})
		s.room(event.ParticipantAllPicked{PickedBalls: room.PickedBalls})
	}
}
