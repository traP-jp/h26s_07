package repository

import (
	"context"
	"time"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type PickedBallRepository interface {
	GetPickedBalls(ctx context.Context, roomID model.RoomID) ([]model.BallNumber, error)
	CreatePickedBall(ctx context.Context, roomID model.RoomID, ball model.BallNumber, order int, pickedAt time.Time) error
}
