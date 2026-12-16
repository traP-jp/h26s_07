package gormrepo

import (
	"context"
	"errors"
	"testing"

	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
	"github.com/traP-jp/h26_07/backend/internal/testutil"
)

func TestCreateRoomEnforcesRoomCodeUniqueness(t *testing.T) {
	ctx := context.Background()
	repo := NewRepository(testutil.NewRoomDB(t))
	first := model.NewRoom(mustRoomID("11111111-1111-1111-1111-111111111111"), "123456", model.RoomSettings{Name: "first"})
	second := model.NewRoom(mustRoomID("22222222-2222-2222-2222-222222222222"), "123456", model.RoomSettings{Name: "second"})
	if err := repo.CreateRoom(ctx, first); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateRoom(ctx, second); !errors.Is(err, repository.ErrRoomCodeConflict) {
		t.Fatalf("expected room code conflict, got %v", err)
	}
	if err := repo.UpdateRoomState(ctx, first.RoomID, model.RoomStateFinished, model.RoomPickStateIdle); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateRoom(ctx, second); !errors.Is(err, repository.ErrRoomCodeConflict) {
		t.Fatalf("finished room should retain its code: %v", err)
	}
}
