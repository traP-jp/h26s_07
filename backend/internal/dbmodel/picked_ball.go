package dbmodel

import (
	"time"

	"github.com/google/uuid"
)

type RoomPickedBall struct {
	PickedBallID uuid.UUID `gorm:"type:char(36);primaryKey"`
	RoomID       uuid.UUID `gorm:"type:char(36);not null;uniqueIndex:uq_room_picked_balls_room_order,priority:1;uniqueIndex:uq_room_picked_balls_room_number,priority:1;index:idx_room_picked_balls_room_picked_at,priority:1"`
	PickOrder    uint16    `gorm:"type:smallint unsigned;not null;uniqueIndex:uq_room_picked_balls_room_order,priority:2;check:chk_room_picked_balls_order,pick_order BETWEEN 1 AND 75"`
	Number       uint8     `gorm:"type:tinyint unsigned;not null;uniqueIndex:uq_room_picked_balls_room_number,priority:2;check:chk_room_picked_balls_number,number BETWEEN 1 AND 75"`
	PickedAt     time.Time `gorm:"type:datetime(6);not null;default:CURRENT_TIMESTAMP(6);index:idx_room_picked_balls_room_picked_at,priority:2"`
}
