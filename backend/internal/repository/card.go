package repository

import (
	"context"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type OwnerCardReader interface {
	GetOwnerCard(ctx context.Context, roomID model.RoomID, user model.UserID) (*model.Card, error)
}

type CardCreator interface {
	CreateCards(ctx context.Context, roomID model.RoomID, cards []model.Card) error
	CreateCardCells(ctx context.Context, cards []model.Card) error
}

type CellWriter interface {
	UpdateCardCells(ctx context.Context, updates []CardCellUpdate) error
}

type CardReader interface {
	GetCards(ctx context.Context, roomID model.RoomID) ([]model.Card, error)
}

type CardCellUpdate struct {
	CardID model.CardID
	Cell   model.CardCell
}
