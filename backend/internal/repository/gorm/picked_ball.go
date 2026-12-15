package gormrepo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/dbmodel"
	"github.com/traP-jp/h26_07/backend/internal/model"
)

func (r *Repository) CreatePickedBall(
	ctx context.Context,
	roomID model.RoomID,
	ball model.BallNumber,
	order int,
	pickedAt time.Time,
) error {
	return gorm.G[dbmodel.RoomPickedBall](r.db).Create(ctx, &dbmodel.RoomPickedBall{
		PickedBallID: uuid.New(), RoomID: uuid.UUID(roomID), PickOrder: uint16(order),
		Number: uint8(ball), PickedAt: pickedAt,
	})
}

func (r *Repository) GetPickedBalls(ctx context.Context, roomID model.RoomID) ([]model.BallNumber, error) {
	rows, err := gorm.G[dbmodel.RoomPickedBall](r.db).
		Where("room_id = ?", uuid.UUID(roomID)).Order("pick_order ASC").Find(ctx)
	if err != nil {
		return nil, err
	}
	balls := make([]model.BallNumber, 0, len(rows))
	for _, row := range rows {
		balls = append(balls, model.BallNumber(row.Number))
	}
	return balls, nil
}
