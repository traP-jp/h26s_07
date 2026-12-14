package dbmodel

import (
	"time"

	"github.com/google/uuid"
)

type Room struct {
	RoomID   uuid.UUID `gorm:"type:char(36);primaryKey;index:idx_rooms_room_code_created_at,priority:3;index:idx_rooms_created_at,priority:2"`
	RoomCode string    `gorm:"type:char(6);not null;index:idx_rooms_room_code_created_at,priority:1;check:chk_rooms_room_code,room_code REGEXP '^[0-9]{6}$'"`
	State    string    `gorm:"type:varchar(16);not null;check:chk_rooms_state_pick,state IN ('waiting','playing','finished') AND pick_state IN ('idle','picking','exhausted') AND (state <> 'waiting' OR pick_state = 'idle') AND (state <> 'finished' OR pick_state = 'idle')"`
	// CHAR の末尾空白に関する SQL モードに左右されないよう、生成式で RTRIM する。終了後は NULL にして再利用を許可する。
	ActiveRoomCode      *string   `gorm:"->;type:char(6) GENERATED ALWAYS AS (CASE WHEN state <> 'finished' THEN RTRIM(room_code) ELSE NULL END) STORED;uniqueIndex:idx_rooms_active_room_code"`
	PickState           string    `gorm:"type:varchar(16);not null"`
	QRCodeVisible       bool      `gorm:"not null;default:false"`
	SettingsName        string    `gorm:"type:varchar(255);not null"`
	SettingsDescription string    `gorm:"type:text;not null"`
	CreatedAt           time.Time `gorm:"type:datetime(6);not null;index:idx_rooms_room_code_created_at,priority:2;index:idx_rooms_created_at,priority:1"`
	UpdatedAt           time.Time `gorm:"type:datetime(6);not null"`
}
