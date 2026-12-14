package dbmodel

import (
	"context"
	"fmt"
	"math/big"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type legacyRoomCard struct {
	CardID     uuid.UUID `gorm:"type:char(36);primaryKey"`
	CardNumber string    `gorm:"type:char(36)"`
}

func (legacyRoomCard) TableName() string { return "room_cards" }

func backfillRoomCardNumbers(ctx context.Context, db *gorm.DB) error {
	migrator := db.Migrator()
	if !migrator.HasTable(&legacyRoomCard{}) {
		return nil
	}
	// 既存カードを補完できるよう、最初は NULL を許可する。
	if !migrator.HasColumn(&legacyRoomCard{}, "CardNumber") {
		if err := migrator.AddColumn(&legacyRoomCard{}, "CardNumber"); err != nil {
			return err
		}
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		cards, err := gorm.G[legacyRoomCard](tx).
			Select("card_id").
			Where("card_number IS NULL OR card_number = ''").
			Find(ctx)
		if err != nil {
			return err
		}

		modulus := new(big.Int).Exp(big.NewInt(10), big.NewInt(36), nil)
		for _, card := range cards {
			number := new(big.Int).SetBytes(card.CardID[:])
			number.Mod(number, modulus)
			if _, err := gorm.G[legacyRoomCard](tx).
				Where("card_id = ?", card.CardID).
				Where("card_number IS NULL OR card_number = ''").
				Update(ctx, "card_number", fmt.Sprintf("%036d", number)); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}

	columns, err := migrator.ColumnTypes(&legacyRoomCard{})
	if err != nil {
		return err
	}
	// AutoMigrate は既存の NULL 許可カラムを NOT NULL に変更しない。
	for _, column := range columns {
		if column.Name() == "card_number" {
			if nullable, ok := column.Nullable(); ok && nullable {
				return migrator.AlterColumn(&RoomCard{}, "CardNumber")
			}
			break
		}
	}
	return nil
}
