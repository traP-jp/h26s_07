package dbmodel

import (
	"time"

	"github.com/google/uuid"
)

type RoomParticipant struct {
	RoomID   uuid.UUID `gorm:"type:char(36);primaryKey;index:idx_room_participants_user_id,priority:2"`
	UserID   string    `gorm:"type:varchar(64);primaryKey;index:idx_room_participants_user_id,priority:1"`
	JoinedAt time.Time `gorm:"type:datetime(6);not null;default:CURRENT_TIMESTAMP(6)"`
}
