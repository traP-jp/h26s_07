package model

import (
	"cmp"
	"slices"
	"time"
)

type BingoOrder uint

type BingoRecord struct {
	RecordID  RecordID
	PickBall  BallNumber
	UserID    UserID
	Line      LineIndex
	Order     BingoOrder
	CreatedAt time.Time
}

type BingoSummary struct {
	UserID      UserID
	BingoOrders []BingoOrder
	CreatedAt   time.Time
}

func (room *Room) BingoSummaries() []BingoSummary {
	records := slices.Clone(room.BingoRecords)
	slices.SortFunc(records, func(a, b BingoRecord) int {
		if n := cmp.Compare(a.Order, b.Order); n != 0 {
			return n
		}
		return cmp.Compare(a.UserID, b.UserID)
	})

	summaries := make([]BingoSummary, 0)
	indexByUserID := make(map[UserID]int)
	for _, record := range records {
		index, ok := indexByUserID[record.UserID]
		if !ok {
			index = len(summaries)
			indexByUserID[record.UserID] = index
			summaries = append(summaries, BingoSummary{
				UserID:      record.UserID,
				BingoOrders: []BingoOrder{},
				CreatedAt:   record.CreatedAt,
			})
		}
		summaries[index].BingoOrders = append(summaries[index].BingoOrders, record.Order)
	}
	return summaries
}
