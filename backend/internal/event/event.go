// Package event はユースケースが発行するドメインイベントを定義する。
package event

import "github.com/traP-jp/h26_07/backend/internal/model"

type Event interface{ isEvent() }
type DisplayGameStarted struct{}

func (DisplayGameStarted) isEvent() {}

type ParticipantGameStarted struct {
	Room *model.Room
	Card model.Card
}

func (ParticipantGameStarted) isEvent() {}

type DisplayPickStarted struct{}

func (DisplayPickStarted) isEvent() {}

type ParticipantPickStarted struct{}

func (ParticipantPickStarted) isEvent() {}

type DisplayPickCanceled struct{}

func (DisplayPickCanceled) isEvent() {}

type ParticipantPickCanceled struct{}

func (ParticipantPickCanceled) isEvent() {}

type DisplayGameFinished struct {
	State     model.RoomState
	PickState model.RoomPickState
}

func (DisplayGameFinished) isEvent() {}

type ParticipantGameFinished struct {
	Room      *model.Room
	Card      model.Card
	State     model.RoomState
	PickState model.RoomPickState
}

func (ParticipantGameFinished) isEvent() {}

type DisplayParticipantJoined struct{ UserID model.UserID }

func (DisplayParticipantJoined) isEvent() {}

type DisplayMessageCreated struct{ Message model.Message }

func (DisplayMessageCreated) isEvent() {}

type ParticipantMessageCreated struct{ Message model.Message }

func (ParticipantMessageCreated) isEvent() {}

type DisplayPickFinished struct {
	Entries     []model.ActivityLogEntry
	PickedBall  model.BallNumber
	PickState   model.RoomPickState
	PickedBalls []model.BallNumber
}

func (DisplayPickFinished) isEvent() {}

type ParticipantPickFinished struct {
	Room        *model.Room
	Card        model.Card
	Changes     model.CardChanges
	Entries     []model.ActivityLogEntry
	PickedBall  model.BallNumber
	PickState   model.RoomPickState
	PickedBalls []model.BallNumber
}

func (ParticipantPickFinished) isEvent() {}

type DisplayAllPicked struct{ PickedBalls []model.BallNumber }

func (DisplayAllPicked) isEvent() {}

type ParticipantAllPicked struct{ PickedBalls []model.BallNumber }

func (ParticipantAllPicked) isEvent() {}

type DisplayGameSettingsUpdated struct{ Settings model.RoomSettings }

func (DisplayGameSettingsUpdated) isEvent() {}

type ParticipantGameSettingsUpdated struct{ Settings model.RoomSettings }

func (ParticipantGameSettingsUpdated) isEvent() {}

type DisplayShowQRCode struct{}

func (DisplayShowQRCode) isEvent() {}

type DisplayHideQRCode struct{}

func (DisplayHideQRCode) isEvent() {}
