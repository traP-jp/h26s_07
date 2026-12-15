package gormrepo

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/dbmodel"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
)

func (r *Repository) CreateCards(ctx context.Context, roomID model.RoomID, cards []model.Card) error {
	rows := make([]dbmodel.RoomCard, 0, len(cards))
	seenIDs := make(map[model.CardID]bool, len(cards))
	seenNumbers := make(map[model.CardNumber]bool, len(cards))
	for _, card := range cards {
		if seenIDs[card.CardID] {
			return fmt.Errorf("%w: duplicate card id %s", repository.ErrInvalidRoomAggregate, uuid.UUID(card.CardID))
		}
		seenIDs[card.CardID] = true
		if err := validateUserID(card.OwnerUserID); err != nil {
			return err
		}
		if !card.CardNumber.Valid() {
			return fmt.Errorf("%w: invalid card number %q", repository.ErrInvalidRoomAggregate, card.CardNumber)
		}
		if seenNumbers[card.CardNumber] {
			return fmt.Errorf("%w: duplicate card number %s", repository.ErrInvalidRoomAggregate, card.CardNumber)
		}
		seenNumbers[card.CardNumber] = true
		rows = append(rows, dbmodel.RoomCard{
			CardID: uuid.UUID(card.CardID), RoomID: uuid.UUID(roomID), CardNumber: string(card.CardNumber),
			OwnerUserID: string(card.OwnerUserID),
		})
	}
	return createInBatches(ctx, r.db, rows)
}

func (r *Repository) GetCards(ctx context.Context, roomID model.RoomID) ([]model.Card, error) {
	db := r.db
	rows, err := gorm.G[dbmodel.RoomCard](db).
		Where("room_id = ?", uuid.UUID(roomID)).
		Order("created_at ASC").Order("owner_user_id ASC").Find(ctx)
	if err != nil {
		return nil, err
	}
	return loadCardsWithCells(ctx, db, rows)
}

func (r *Repository) GetOwnerCard(ctx context.Context, roomID model.RoomID, user model.UserID) (*model.Card, error) {
	db := r.db
	rows, err := gorm.G[dbmodel.RoomCard](db).Where("room_id = ? AND owner_user_id = ?", uuid.UUID(roomID), string(user)).Find(ctx)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	cards, err := loadCardsWithCells(ctx, db, rows)
	if err != nil {
		return nil, err
	}
	return &cards[0], nil
}

func loadCardsWithCells(ctx context.Context, db *gorm.DB, rows []dbmodel.RoomCard) ([]model.Card, error) {
	cards := make([]model.Card, len(rows))
	if len(rows) == 0 {
		return cards, nil
	}
	cardIDs := make([]uuid.UUID, 0, len(rows))
	cardIndex := make(map[uuid.UUID]int, len(rows))
	for i, row := range rows {
		cardIDs = append(cardIDs, row.CardID)
		cardIndex[row.CardID] = i
		cards[i] = model.Card{
			CardID:      model.CardID(row.CardID),
			CardNumber:  model.CardNumber(row.CardNumber),
			OwnerUserID: model.UserID(row.OwnerUserID),
		}
	}

	cells, err := gorm.G[dbmodel.RoomCardCell](db).Where("card_id IN ?", cardIDs).Find(ctx)
	if err != nil {
		return nil, err
	}
	cellCounts := make([]int, len(cards))
	for _, row := range cells {
		if row.CellIndex >= model.CardCellCount {
			return nil, fmt.Errorf(
				"%w: card %s has out-of-range cell index %d",
				repository.ErrInvalidRoomAggregate,
				row.CardID,
				row.CellIndex,
			)
		}
		index, ok := cardIndex[row.CardID]
		if !ok {
			continue
		}
		cell := model.CardCell{Index: model.CellIndex(row.CellIndex), CellState: model.CardCellState(row.CellState)}
		if row.Number != nil {
			number := model.BallNumber(*row.Number)
			cell.Number = &number
		}
		cards[index].Cells[row.CellIndex] = cell
		cellCounts[index]++
	}
	for i, count := range cellCounts {
		if count != model.CardCellCount {
			return nil, fmt.Errorf("%w: card %s has %d cells", repository.ErrInvalidRoomAggregate, cardIDs[i], count)
		}
	}
	return cards, nil
}
