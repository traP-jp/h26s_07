package gormrepo

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/dbmodel"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (r *Repository) CreateReachRecords(ctx context.Context, roomID model.RoomID, records []model.ReachRecord) error {
	rows := make([]dbmodel.RoomReachRecord, 0, len(records))
	for _, record := range records {
		rows = append(rows, dbmodel.RoomReachRecord{
			RecordID: uuid.UUID(record.RecordID), RoomID: uuid.UUID(roomID), UserID: string(record.UserID),
			PickBall: uint8(record.PickBall), LineIndex: uint8(record.Line),
			LastCellIndex: uint8(record.LastCellIndex), CreatedAt: record.CreatedAt,
		})
	}
	return createInBatches(ctx, r.db, rows)
}

func (r *Repository) GetReachRecords(ctx context.Context, roomID model.RoomID) ([]model.ReachRecord, error) {
	rows, err := findRoomReachRecords(ctx, r.db, []uuid.UUID{uuid.UUID(roomID)})
	if err != nil {
		return nil, err
	}
	records := make([]model.ReachRecord, 0, len(rows))
	for _, row := range rows {
		records = append(records, reachRecordFromRow(row))
	}
	return records, nil
}

func reachRecordFromRow(row dbmodel.RoomReachRecord) model.ReachRecord {
	return model.ReachRecord{
		RecordID: model.RecordID(row.RecordID), UserID: model.UserID(row.UserID), PickBall: model.BallNumber(row.PickBall),
		Line: model.LineIndex(row.LineIndex), LastCellIndex: model.CellIndex(row.LastCellIndex), CreatedAt: row.CreatedAt,
	}
}

func findRoomReachRecords(ctx context.Context, db *gorm.DB, roomIDs []uuid.UUID) ([]dbmodel.RoomReachRecord, error) {
	return gorm.G[dbmodel.RoomReachRecord](db).
		Where("room_id IN ?", roomIDs).
		Order("room_id ASC").Order("created_at ASC").Order("user_id ASC").Find(ctx)
}
