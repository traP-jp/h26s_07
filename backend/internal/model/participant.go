package model

import "time"

type UserID string

type Participant struct {
	UserID   UserID
	JoinedAt time.Time
}

func (room *Room) IsAdmin(userID UserID) bool {
	return room.Settings.HasAdmin(userID)
}

func (state RoomState) CanJoin() bool {
	return state == RoomStateWaiting
}
