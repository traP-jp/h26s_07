package dbmodel

import (
	"github.com/google/uuid"
)

type RoomCardCell struct {
	CardID    uuid.UUID `gorm:"type:char(36);primaryKey;uniqueIndex:uq_room_card_cells_card_number,priority:1"`
	CellIndex uint8     `gorm:"type:tinyint unsigned;primaryKey"`
	Number    *uint8    `gorm:"type:tinyint unsigned;uniqueIndex:uq_room_card_cells_card_number,priority:2;index:idx_room_card_cells_number,priority:1"`
	CellState string    `gorm:"type:varchar(16);not null;check:chk_room_card_cells_state,cell_index BETWEEN 0 AND 24 AND (number IS NULL OR number BETWEEN 1 AND 75) AND cell_state IN ('bingo','reach','open','closed') AND ((cell_index = 12 AND number IS NULL) OR (cell_index <> 12 AND number IS NOT NULL)) AND (number IS NOT NULL OR cell_state <> 'closed')"`
}
