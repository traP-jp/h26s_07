package dbmodel

import (
	"time"

	"github.com/google/uuid"
)

type RoomUser struct {
	RoomID    uuid.UUID `gorm:"type:char(36);primaryKey;index:idx_room_users_user_id,priority:2"`
	UserID    string    `gorm:"type:varchar(64);primaryKey;index:idx_room_users_user_id,priority:1;check:chk_room_users_user_id,CHAR_LENGTH(user_id) > 0"`
	UserName  string    `gorm:"type:varchar(255);not null;check:chk_room_users_user_name,CHAR_LENGTH(user_name) > 0"`
	CreatedAt time.Time `gorm:"type:datetime(6);not null"`
	UpdatedAt time.Time `gorm:"type:datetime(6);not null"`
}
