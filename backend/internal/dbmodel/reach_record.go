package dbmodel

import (
	"time"

	"github.com/google/uuid"
)

type RoomReachRecord struct {
	RecordID      uuid.UUID `gorm:"type:char(36);primaryKey"`
	PickBall      uint8     `gorm:"type:tinyint unsigned;not null"`
	RoomID        uuid.UUID `gorm:"type:char(36);not null;uniqueIndex:uq_room_reach_records_room_user,priority:1;index:idx_room_reach_records_room_created,priority:1"`
	UserID        string    `gorm:"type:varchar(64);not null;uniqueIndex:uq_room_reach_records_room_user,priority:2"`
	LineIndex     uint8     `gorm:"type:tinyint unsigned;not null;check:chk_room_reach_records_line,line_index BETWEEN 0 AND 11"`
	LastCellIndex uint8     `gorm:"type:tinyint unsigned;not null;check:chk_room_reach_records_last_cell,last_cell_index BETWEEN 0 AND 24"`
	CreatedAt     time.Time `gorm:"type:datetime(6);not null;index:idx_room_reach_records_room_created,priority:2"`
}
