package model

import (
	"time"
)

type RoomSummary struct {
	RoomID         RoomID
	RoomCode       RoomCode
	State          RoomState
	PickState      RoomPickState
	QrCodeVisible  bool
	Settings       RoomSettings
	Participants   []Participant
	BingoSummaries []BingoSummary
	ReachSummaries []ReachSummary
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (room *Room) Summary() RoomSummary {
	return RoomSummary{
		RoomID: room.RoomID, RoomCode: room.RoomCode,
		State: room.State, PickState: room.PickState, QrCodeVisible: room.QrCodeVisible,
		Settings: room.Settings, Participants: room.Participants,
		BingoSummaries: room.BingoSummaries(), ReachSummaries: room.ReachSummaries(),
		CreatedAt: room.CreatedAt, UpdatedAt: room.UpdatedAt,
	}
}
