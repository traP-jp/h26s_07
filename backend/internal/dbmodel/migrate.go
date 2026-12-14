package dbmodel

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

func AutoMigrate(ctx context.Context, db *gorm.DB) error {
	db = db.WithContext(ctx)
	if err := backfillRoomCardNumbers(ctx, db); err != nil {
		return fmt.Errorf("backfill room card numbers: %w", err)
	}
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
