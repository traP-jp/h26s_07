package repository

import (
	"context"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type BingoRecordReader interface {
	GetBingoRecords(ctx context.Context, roomID model.RoomID) ([]model.BingoRecord, error)
}

type BingoRecordRepository interface {
	BingoRecordReader
	CreateBingoRecords(ctx context.Context, roomID model.RoomID, cards []model.Card, records []model.BingoRecord) error
}
