package repository

// Repository はトランザクション内で使う各データの操作をまとめる。
type Repository interface {
	RoomRepository
	AdminRepository
	UserRepository
	MessageRepository
	ParticipantRepository
	CardRepository
	PickedBallRepository
	BingoRecordRepository
	ReachRecordRepository
}
