package repository

import (
	"context"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type ReachRecordReader interface {
	GetReachRecords(ctx context.Context, roomID model.RoomID) ([]model.ReachRecord, error)
}

type ReachRecordRepository interface {
	ReachRecordReader
	CreateReachRecords(ctx context.Context, roomID model.RoomID, records []model.ReachRecord) error
}
