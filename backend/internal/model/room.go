package model

import (
	"time"

	"github.com/google/uuid"
)

type RoomID uuid.UUID

type RoomCode string

type RoomState string

const (
	RoomStateWaiting  RoomState = "waiting"
	RoomStatePlaying  RoomState = "playing"
	RoomStateFinished RoomState = "finished"
)

type Room struct {
	RoomID        RoomID
	RoomCode      RoomCode
	State         RoomState
	PickState     RoomPickState
	QrCodeVisible bool
	Settings      RoomSettings
	Participants  []Participant
	Cards         []Card
	PickedBalls   []BallNumber
	BingoRecords  []BingoRecord
	ReachRecords  []ReachRecord
	Messages      []Message
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (id RoomID) String() string {
	return uuid.UUID(id).String()
}

func NewRoom(
	roomID RoomID,
	roomCode RoomCode,
	roomsettings RoomSettings,
) *Room {
	return &Room{
		RoomID:        roomID,
		RoomCode:      roomCode,
		State:         RoomStateWaiting,
		PickState:     RoomPickStateIdle,
		QrCodeVisible: false,
		Settings:      roomsettings,
		Participants:  []Participant{},
		Cards:         []Card{},
		PickedBalls:   []BallNumber{},
		BingoRecords:  []BingoRecord{},
		ReachRecords:  []ReachRecord{},
		Messages:      []Message{},
	}
}
