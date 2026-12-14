package repository

import (
	"context"
	"time"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type PickedBallReader interface {
	GetPickedBalls(ctx context.Context, roomID model.RoomID) ([]model.BallNumber, error)
}

type PickedBallRepository interface {
	PickedBallReader
	CreatePickedBall(ctx context.Context, roomID model.RoomID, ball model.BallNumber, order int, pickedAt time.Time) error
}
