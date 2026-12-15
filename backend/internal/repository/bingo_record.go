package repository

import (
	"context"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type BingoRecordRepository interface {
	GetBingoRecords(ctx context.Context, roomID model.RoomID) ([]model.BingoRecord, error)
	CreateBingoRecords(ctx context.Context, roomID model.RoomID, cards []model.Card, records []model.BingoRecord) error
}
