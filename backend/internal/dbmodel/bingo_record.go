package dbmodel

import (
	"time"

	"github.com/google/uuid"
)

type RoomBingoRecord struct {
	RecordID   uuid.UUID `gorm:"type:char(36);primaryKey"`
	PickBall   uint8     `gorm:"type:tinyint unsigned;not null"`
	RoomID     uuid.UUID `gorm:"type:char(36);not null;uniqueIndex:uq_room_bingo_records_room_order,priority:1;uniqueIndex:uq_room_bingo_records_room_user_line,priority:1;index:idx_room_bingo_records_card_room_user,priority:2;index:idx_room_bingo_records_room_user_order,priority:1"`
	UserID     string    `gorm:"type:varchar(64);not null;uniqueIndex:uq_room_bingo_records_room_user_line,priority:2;index:idx_room_bingo_records_card_room_user,priority:3;index:idx_room_bingo_records_room_user_order,priority:2"`
	CardID     uuid.UUID `gorm:"type:char(36);not null;index:idx_room_bingo_records_card_room_user,priority:1"`
	LineIndex  uint8     `gorm:"type:tinyint unsigned;not null;uniqueIndex:uq_room_bingo_records_room_user_line,priority:3;check:chk_room_bingo_records_line,line_index BETWEEN 0 AND 11"`
	BingoOrder uint      `gorm:"type:int unsigned;not null;uniqueIndex:uq_room_bingo_records_room_order,priority:2;index:idx_room_bingo_records_room_user_order,priority:3;check:chk_room_bingo_records_order,bingo_order >= 1"`
	CreatedAt  time.Time `gorm:"type:datetime(6);not null"`
}
