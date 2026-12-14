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

func (r *Repository) CreateBingoRecords(ctx context.Context, roomID model.RoomID, cards []model.Card, records []model.BingoRecord) error {
	if len(records) == 0 {
		return nil
	}
	cardByOwner := make(map[model.UserID]model.CardID, len(cards))
	for _, card := range cards {
		cardByOwner[card.OwnerUserID] = card.CardID
	}
	rows := make([]dbmodel.RoomBingoRecord, 0, len(records))
	for _, record := range records {
		cardID, ok := cardByOwner[record.UserID]
		if !ok {
			return fmt.Errorf("%w: bingo record user %s has no card", repository.ErrInvalidRoomAggregate, record.UserID)
		}
		rows = append(rows, dbmodel.RoomBingoRecord{
			RecordID: uuid.UUID(record.RecordID), RoomID: uuid.UUID(roomID),
			CardID: uuid.UUID(cardID), UserID: string(record.UserID),
			PickBall: uint8(record.PickBall), LineIndex: uint8(record.Line),
			BingoOrder: uint(record.Order), CreatedAt: record.CreatedAt,
		})
	}
	return createInBatches(ctx, r.db, rows)
}

func (r *Repository) GetBingoRecords(ctx context.Context, roomID model.RoomID) ([]model.BingoRecord, error) {
	rows, err := findRoomBingoRecords(ctx, r.db, []uuid.UUID{uuid.UUID(roomID)})
	if err != nil {
		return nil, err
	}
	records := make([]model.BingoRecord, 0, len(rows))
	for _, row := range rows {
		records = append(records, bingoRecordFromRow(row))
	}
	return records, nil
}

func bingoRecordFromRow(row dbmodel.RoomBingoRecord) model.BingoRecord {
	return model.BingoRecord{
		RecordID: model.RecordID(row.RecordID), UserID: model.UserID(row.UserID), PickBall: model.BallNumber(row.PickBall),
		Line: model.LineIndex(row.LineIndex), Order: model.BingoOrder(row.BingoOrder), CreatedAt: row.CreatedAt,
	}
}

func findRoomBingoRecords(ctx context.Context, db *gorm.DB, roomIDs []uuid.UUID) ([]dbmodel.RoomBingoRecord, error) {
	return gorm.G[dbmodel.RoomBingoRecord](db).
		Where("room_id IN ?", roomIDs).
		Order("room_id ASC").Order("bingo_order ASC").Find(ctx)
}
