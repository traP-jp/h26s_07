package repository

import (
	"context"

	"github.com/traP-jp/h26_07/backend/internal/model"
)

type ParticipantRepository interface {
	IsParticipant(ctx context.Context, roomID model.RoomID, user model.UserID) (bool, error)
	GetParticipants(ctx context.Context, roomID model.RoomID) ([]model.Participant, error)
	CreateParticipant(ctx context.Context, roomID model.RoomID, participant model.Participant) error
}
