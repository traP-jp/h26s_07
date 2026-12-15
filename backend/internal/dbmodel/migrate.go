package dbmodel

import (
	"context"

	"gorm.io/gorm"
)

func AutoMigrate(ctx context.Context, db *gorm.DB) error {
	db = db.WithContext(ctx)
	return db.AutoMigrate(
		&Room{},
		&RoomUser{},
		&RoomAdmin{},
		&RoomParticipant{},
		&RoomCard{},
		&RoomCardCell{},
		&RoomPickedBall{},
		&RoomBingoRecord{},
		&RoomReachRecord{},
		&RoomMessage{},
	)
}
