package service

import "github.com/traP-jp/h26_07/backend/internal/repository"

type RoomStore interface {
	repository.RoomCreator
	repository.UserRepository
	repository.AdminCreator
}

type RoomService struct {
	tx repository.Transaction[RoomStore]
}

type MessageStore interface {
	repository.RoomStateReader
	repository.MembershipReader
	repository.MessageRepository
	repository.RoomReader
}

type MessageService struct{ command[MessageStore] }

type ParticipantStore interface {
	repository.RoomStateReader
	repository.UserRepository
	repository.ParticipantRepository
}

type ParticipantService struct{ command[ParticipantStore] }

type GameStore interface {
	repository.RoomLocker
	repository.AdminReader
	repository.ParticipantReader
	repository.RoomStateWriter
	repository.CardReader
	repository.CardCreator
	repository.BingoRecordReader
}

type GameService struct{ command[GameStore] }

type PickStore interface {
	repository.RoomLocker
	repository.AdminReader
	repository.PickStateWriter
	repository.CardReader
	repository.CellWriter
	repository.PickedBallRepository
	repository.BingoRecordRepository
	repository.ReachRecordRepository
}

type PickService struct{ command[PickStore] }

type SettingsStore interface {
	repository.RoomLocker
	repository.AdminRepository
	repository.UserRepository
	repository.RoomSettingsWriter
}

type SettingsService struct{ command[SettingsStore] }

type QRCodeStore interface {
	repository.RoomLocker
	repository.AdminReader
	repository.QRCodeWriter
}

type QRCodeService struct{ command[QRCodeStore] }

type QueryStore interface {
	repository.RoomReader
	repository.RoomLister
	repository.MembershipReader
	repository.ParticipantReader
	repository.AdminReader
	repository.OwnerCardReader
	repository.PickedBallReader
	repository.BingoRecordReader
	repository.ReachRecordReader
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
