package repository

import (
	"context"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type CardRepository interface {
	GetOwnerCard(ctx context.Context, roomID model.RoomID, user model.UserID) (*model.Card, error)
	CreateCards(ctx context.Context, roomID model.RoomID, cards []model.Card) error
	CreateCardCells(ctx context.Context, cards []model.Card) error
	UpdateCardCells(ctx context.Context, updates []CardCellUpdate) error
	GetCards(ctx context.Context, roomID model.RoomID) ([]model.Card, error)
}

type CardCellUpdate struct {
	CardID model.CardID
	Cell   model.CardCell
}
