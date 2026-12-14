package model

import (
	"cmp"
	"slices"
	"time"
)

type ReachRecord struct {
	RecordID      RecordID
	PickBall      BallNumber
	UserID        UserID
	Line          LineIndex
	LastCellIndex CellIndex
	CreatedAt     time.Time
}

type ReachSummary struct {
	UserID    UserID
	CreatedAt time.Time
}

func (room *Room) ReachSummaries() []ReachSummary {
	records := slices.Clone(room.ReachRecords)
	slices.SortFunc(records, func(a, b ReachRecord) int {
		if n := a.CreatedAt.Compare(b.CreatedAt); n != 0 {
			return n
		}
		return cmp.Compare(a.UserID, b.UserID)
	})

	bingoUserIDs := make(map[UserID]struct{})
	for _, record := range room.BingoRecords {
		bingoUserIDs[record.UserID] = struct{}{}
	}

	summaries := make([]ReachSummary, 0)
	addedUserIDs := make(map[UserID]struct{})
	for _, record := range records {
		if _, ok := bingoUserIDs[record.UserID]; ok {
			continue
		}
		if _, ok := addedUserIDs[record.UserID]; ok {
			continue
		}
		addedUserIDs[record.UserID] = struct{}{}
		summaries = append(summaries, ReachSummary{UserID: record.UserID, CreatedAt: record.CreatedAt})
	}
	return summaries
}
