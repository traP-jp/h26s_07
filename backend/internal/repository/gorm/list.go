package gormrepo

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/dbmodel"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

// GetRooms は一覧に使う管理者、参加者、ビンゴ・リーチの記録を一括で取得する。
func (r *Repository) GetRooms(ctx context.Context) ([]*model.Room, error) {
	db := r.db
	rows, err := gorm.G[dbmodel.Room](db).Order("created_at DESC").Order("room_id ASC").Find(ctx)
	if err != nil {
		return nil, err
	}
	rooms := make([]*model.Room, 0, len(rows))
	if len(rows) == 0 {
		return rooms, nil
	}

	roomIDs := make([]uuid.UUID, 0, len(rows))
	roomByID := make(map[uuid.UUID]*model.Room, len(rows))
	for _, row := range rows {
		room := roomFromRow(row)
		rooms = append(rooms, room)
		roomIDs = append(roomIDs, row.RoomID)
		roomByID[row.RoomID] = room
	}

	admins, err := findRoomAdmins(ctx, db, roomIDs)
	if err != nil {
		return nil, err
	}
	for _, row := range admins {
		room := roomByID[row.RoomID]
		room.Settings.Admins = append(room.Settings.Admins, model.UserID(row.UserID))
	}

	participants, err := findRoomParticipants(ctx, db, roomIDs)
	if err != nil {
		return nil, err
	}
	for _, row := range participants {
		room := roomByID[row.RoomID]
		room.Participants = append(room.Participants, participantFromRow(row))
	}

	bingos, err := findRoomBingoRecords(ctx, db, roomIDs)
	if err != nil {
		return nil, err
	}
	for _, row := range bingos {
		room := roomByID[row.RoomID]
		room.BingoRecords = append(room.BingoRecords, bingoRecordFromRow(row))
	}

	reaches, err := findRoomReachRecords(ctx, db, roomIDs)
	if err != nil {
		return nil, err
	}
	for _, row := range reaches {
		room := roomByID[row.RoomID]
		room.ReachRecords = append(room.ReachRecords, reachRecordFromRow(row))
	}
	return rooms, nil
}
