package dbmodel

import (
	"time"

	"github.com/google/uuid"
)

type RoomMessage struct {
	MessageID    uuid.UUID `gorm:"type:char(36);primaryKey"`
	RoomID       uuid.UUID `gorm:"type:char(36);not null;index:idx_room_messages_room_created,priority:1;index:idx_room_messages_room_author,priority:1;index:idx_room_messages_author,priority:2"`
	AuthorUserID string    `gorm:"type:varchar(64);not null;index:idx_room_messages_room_author,priority:2;index:idx_room_messages_author,priority:1"`
	Content      string    `gorm:"type:varchar(500);not null;check:chk_room_messages_content,CHAR_LENGTH(content) > 0"`
	CreatedAt    time.Time `gorm:"type:datetime(6);not null;index:idx_room_messages_room_created,priority:2"`
}
