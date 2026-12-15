package service

import "github.com/traP-jp/h26_07/backend/internal/repository"

type RoomService struct {
	tx repository.Transaction[repository.Repository]
}

type MessageService struct{ command }

type ParticipantService struct{ command }

type GameService struct{ command }

type PickService struct{ command }

type SettingsService struct{ command }

type QRCodeService struct{ command }

type QueryService struct {
	tx repository.Transaction[repository.Repository]
}

type Services struct {
	RoomService
	MessageService
	ParticipantService
	GameService
	PickService
	SettingsService
	QRCodeService
	QueryService
	*subscriptions
}

func NewServices(tx repository.Transaction[repository.Repository], sender RoomEventSender) *Services {
	gate := &subscriptions{sender: sender}
	return &Services{
		subscriptions:      gate,
		RoomService:        RoomService{tx},
		MessageService:     MessageService{command{tx, gate}},
		ParticipantService: ParticipantService{command{tx, gate}},
		GameService:        GameService{command{tx, gate}},
		PickService:        PickService{command{tx, gate}},
		SettingsService:    SettingsService{command{tx, gate}},
		QRCodeService:      QRCodeService{command{tx, gate}},
		QueryService:       QueryService{tx},
	}
}
