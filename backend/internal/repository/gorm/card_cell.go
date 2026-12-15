package gormrepo

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/dbmodel"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
)

func (r *Repository) CreateCardCells(ctx context.Context, cards []model.Card) error {
	rows := make([]dbmodel.RoomCardCell, 0, len(cards)*model.CardCellCount)
	for _, card := range cards {
		cardID := uuid.UUID(card.CardID)
		for _, cell := range card.Cells {
			var number *uint8
			if cell.Number != nil {
				value := uint8(*cell.Number)
				number = &value
			}
			rows = append(rows, dbmodel.RoomCardCell{
				CardID: cardID, CellIndex: uint8(cell.Index), Number: number, CellState: string(cell.CellState),
			})
		}
	}
	return createInBatches(ctx, r.db, rows)
}

func (r *Repository) UpdateCardCells(ctx context.Context, updates []repository.CardCellUpdate) error {
	if len(updates) == 0 {
		return nil
	}

	caseSQL := strings.Builder{}
	caseArgs := make([]any, 0, len(updates)*3)
	caseSQL.WriteString("CASE")
	whereSQL := strings.Builder{}
	whereArgs := make([]any, 0, len(updates)*3)
	for i, update := range updates {
		cardID := uuid.UUID(update.CardID)
		cellIndex := uint8(update.Cell.Index)
		caseSQL.WriteString(" WHEN card_id = ? AND cell_index = ? THEN ?")
		caseArgs = append(caseArgs, cardID, cellIndex, string(update.Cell.CellState))
		if i > 0 {
			whereSQL.WriteString(" OR ")
		}
		whereSQL.WriteString("(card_id = ? AND cell_index = ?)")
		whereArgs = append(whereArgs, cardID, cellIndex)
	}
	caseSQL.WriteString(" END")
	_, err := gorm.G[dbmodel.RoomCardCell](r.db).
		Where(whereSQL.String(), whereArgs...).
		Update(ctx, "cell_state", gorm.Expr(caseSQL.String(), caseArgs...))
	return err
}
