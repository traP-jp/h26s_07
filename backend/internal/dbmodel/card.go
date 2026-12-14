package dbmodel

import (
	"time"

	"github.com/google/uuid"
)

type RoomCard struct {
	CardID      uuid.UUID `gorm:"type:char(36);primaryKey;uniqueIndex:uq_room_cards_card_room_owner,priority:1"`
	RoomID      uuid.UUID `gorm:"type:char(36);not null;uniqueIndex:uq_room_cards_room_owner,priority:1;uniqueIndex:uq_room_cards_room_card_number,priority:1;uniqueIndex:uq_room_cards_card_room_owner,priority:2;index:idx_room_cards_room,priority:1"`
	CardNumber  string    `gorm:"type:char(36);not null;uniqueIndex:uq_room_cards_room_card_number,priority:2;check:chk_room_cards_card_number,card_number REGEXP '^[0-9]{36}$'"`
	OwnerUserID string    `gorm:"type:varchar(64);not null;uniqueIndex:uq_room_cards_room_owner,priority:2;uniqueIndex:uq_room_cards_card_room_owner,priority:3"`
	CreatedAt   time.Time `gorm:"type:datetime(6);not null"`
}
