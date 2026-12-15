package dbmodel

import (
	"time"

	"github.com/google/uuid"
)

type RoomAdmin struct {
	RoomID    uuid.UUID `gorm:"type:char(36);primaryKey;index:idx_room_admins_user_id,priority:2"`
	UserID    string    `gorm:"type:varchar(64);primaryKey;index:idx_room_admins_user_id,priority:1"`
	CreatedAt time.Time `gorm:"type:datetime(6);not null"`
}
