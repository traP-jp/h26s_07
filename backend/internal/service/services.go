package service

import "github.com/traP-jp/h26_07/backend/internal/repository"

type RoomStore interface {
	repository.RoomRepository
	repository.UserRepository
	repository.AdminRepository
}

type RoomService struct {
	tx repository.Transaction[RoomStore]
}

type MessageStore interface {
	repository.RoomRepository
	repository.MessageRepository
}

type MessageService struct{ command[MessageStore] }

type ParticipantStore interface {
	repository.RoomRepository
	repository.UserRepository
	repository.ParticipantRepository
}

type ParticipantService struct{ command[ParticipantStore] }

type GameStore interface {
	repository.RoomRepository
	repository.AdminRepository
	repository.ParticipantRepository
	repository.CardRepository
	repository.BingoRecordRepository
}

type GameService struct{ command[GameStore] }

type PickStore interface {
	repository.RoomRepository
	repository.AdminRepository
	repository.CardRepository
	repository.PickedBallRepository
	repository.BingoRecordRepository
	repository.ReachRecordRepository
}

type PickService struct{ command[PickStore] }

type SettingsStore interface {
	repository.RoomRepository
	repository.AdminRepository
	repository.UserRepository
}

type SettingsService struct{ command[SettingsStore] }

type QRCodeStore interface {
	repository.RoomRepository
	repository.AdminRepository
}

type QRCodeService struct{ command[QRCodeStore] }

type QueryStore interface {
	repository.RoomRepository
	repository.ParticipantRepository
	repository.AdminRepository
	repository.CardRepository
	repository.PickedBallRepository
	repository.BingoRecordRepository
	repository.ReachRecordRepository
}

type QueryService struct {
	tx repository.Transaction[QueryStore]
}

type Transactions struct {
	Room        repository.Transaction[RoomStore]
	Message     repository.Transaction[MessageStore]
	Participant repository.Transaction[ParticipantStore]
	Game        repository.Transaction[GameStore]
	Pick        repository.Transaction[PickStore]
	Settings    repository.Transaction[SettingsStore]
	QRCode      repository.Transaction[QRCodeStore]
	Query       repository.Transaction[QueryStore]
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

func NewServices(tx Transactions, sender RoomEventSender) *Services {
	gate := &subscriptions{sender: sender}
	return &Services{
		subscriptions:      gate,
		RoomService:        RoomService{tx.Room},
		MessageService:     MessageService{command[MessageStore]{tx.Message, gate}},
		ParticipantService: ParticipantService{command[ParticipantStore]{tx.Participant, gate}},
		GameService:        GameService{command[GameStore]{tx.Game, gate}},
		PickService:        PickService{command[PickStore]{tx.Pick, gate}},
		SettingsService:    SettingsService{command[SettingsStore]{tx.Settings, gate}},
		QRCodeService:      QRCodeService{command[QRCodeStore]{tx.QRCode, gate}},
		QueryService:       QueryService{tx.Query},
	}
}
