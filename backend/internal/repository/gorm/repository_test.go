package gormrepo

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
	"github.com/traP-jp/h26_07/backend/internal/testutil"
)

func TestRepositoryWritesFindAndList(t *testing.T) {
	ctx := context.Background()
	db := newRepositoryTestDB(t)
	repo := NewRepository(db)

	createdAt := time.Date(2026, 6, 27, 12, 0, 0, 0, time.UTC)
	now := createdAt
	db.Config.NowFunc = func() time.Time { return now }
	roomID := mustRoomID("11111111-1111-1111-1111-111111111111")
	room := model.NewRoom(roomID, "123456", model.RoomSettings{
		Name:        "first game",
		Description: "description",
		Admins:      []model.UserID{"owner"},
	})

	if err := repo.CreateRoom(ctx, room); err != nil {
		t.Fatalf("failed to create room: %v", err)
	}
	if err := repo.CreateUsers(ctx, roomID, []model.UserID{"owner", "alice"}); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateAdmins(ctx, roomID, []model.UserID{"owner"}); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateParticipant(ctx, roomID, model.Participant{UserID: "alice", JoinedAt: createdAt.Add(time.Minute)}); err != nil {
		t.Fatalf("failed to persist participant: %v", err)
	}
	room.Cards = []model.Card{testCard("22222222-2222-2222-2222-222222222222", "alice")}
	room.State = model.RoomStatePlaying
	now = createdAt.Add(time.Minute)
	if err := repo.UpdateRoomState(ctx, roomID, room.State, room.PickState); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateCards(ctx, roomID, room.Cards); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateCardCells(ctx, room.Cards); err != nil {
		t.Fatal(err)
	}
	room.BingoRecords = []model.BingoRecord{{
		RecordID:  mustRecordID("33333333-3333-3333-3333-333333333333"),
		UserID:    "alice",
		Line:      0,
		Order:     1,
		CreatedAt: createdAt.Add(2 * time.Minute),
	}}
	room.ReachRecords = []model.ReachRecord{{
		RecordID:      mustRecordID("44444444-4444-4444-4444-444444444444"),
		UserID:        "alice",
		Line:          1,
		LastCellIndex: 4,
		CreatedAt:     createdAt.Add(3 * time.Minute),
	}, {
		RecordID:      mustRecordID("77777777-7777-7777-7777-777777777777"),
		UserID:        "bob",
		Line:          2,
		LastCellIndex: 9,
		CreatedAt:     createdAt.Add(4 * time.Minute),
	}}
	message := model.Message{
		MessageID: mustMessageID("55555555-5555-5555-5555-555555555555"),
		Content:   "hello",
		Author:    "alice",
		CreatedAt: createdAt.Add(5 * time.Minute),
	}
	if err := repo.CreatePickedBall(ctx, roomID, 1, 1, createdAt.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateBingoRecords(ctx, roomID, room.Cards, room.BingoRecords); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreatePickedBall(ctx, roomID, 2, 2, createdAt.Add(4*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateReachRecords(ctx, roomID, room.ReachRecords); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateMessage(ctx, roomID, message); err != nil {
		t.Fatal(err)
	}

	loaded := readRoomData(t, ctx, repo, roomID)
	rooms, err := repo.GetRooms(ctx)
	if err != nil {
		t.Fatalf("failed to list rooms: %v", err)
	}
	if len(rooms) != 1 || rooms[0].RoomID != roomID {
		t.Fatalf("unexpected rooms: %+v", rooms)
	}
	listed := rooms[0]
	if !reflect.DeepEqual(listed.Settings, loaded.Settings) ||
		!reflect.DeepEqual(listed.Participants, loaded.Participants) ||
		!reflect.DeepEqual(listed.BingoRecords, loaded.BingoRecords) ||
		!reflect.DeepEqual(listed.ReachRecords, loaded.ReachRecords) {
		t.Fatalf("room listing did not load the same members and records: %+v", listed)
	}

	if loaded.RoomID != roomID || loaded.RoomCode != "123456" {
		t.Fatalf("unexpected loaded room identity: %+v", loaded)
	}
	if loaded.Settings.Name != "first game" || len(loaded.Settings.Admins) != 1 || loaded.Settings.Admins[0] != "owner" {
		t.Fatalf("unexpected loaded settings: %+v", loaded.Settings)
	}
	if len(loaded.Participants) != 1 || loaded.Participants[0].UserID != "alice" {
		t.Fatalf("unexpected loaded participants: %+v", loaded.Participants)
	}
	if len(loaded.Cards) != 1 {
		t.Fatalf("expected 1 card, got %d", len(loaded.Cards))
	}
	if loaded.Cards[0].OwnerUserID != "alice" {
		t.Fatalf("unexpected loaded card owner: %+v", loaded.Cards[0])
	}
	if loaded.Cards[0].CardNumber != model.CardNumber("000000000000000000000000000000000222") {
		t.Fatalf("unexpected loaded card number: %+v", loaded.Cards[0])
	}
	if loaded.Cards[0].Cells[0].Number == nil || *loaded.Cards[0].Cells[0].Number != 1 {
		t.Fatalf("unexpected loaded first card cell: %+v", loaded.Cards[0].Cells[0])
	}
	if loaded.Cards[0].Cells[12].Number != nil || loaded.Cards[0].Cells[12].CellState != model.CardCellStateOpen {
		t.Fatalf("unexpected loaded free card cell: %+v", loaded.Cards[0].Cells[12])
	}
	if len(loaded.PickedBalls) != 2 || loaded.PickedBalls[0] != 1 || loaded.PickedBalls[1] != 2 {
		t.Fatalf("unexpected loaded picked balls: %+v", loaded.PickedBalls)
	}
	if len(loaded.BingoRecords) != 1 || loaded.BingoRecords[0].Order != 1 {
		t.Fatalf("unexpected loaded bingo records: %+v", loaded.BingoRecords)
	}
	if len(loaded.ReachRecords) != 2 ||
		loaded.ReachRecords[0].UserID != "alice" ||
		loaded.ReachRecords[0].LastCellIndex != 4 ||
		loaded.ReachRecords[1].UserID != "bob" ||
		loaded.ReachRecords[1].LastCellIndex != 9 {
		t.Fatalf("unexpected loaded reach records: %+v", loaded.ReachRecords)
	}
	if len(loaded.Messages) != 1 || loaded.Messages[0].Content != "hello" || loaded.Messages[0].Author != "alice" {
		t.Fatalf("unexpected loaded messages: %+v", loaded.Messages)
	}
	if !room.CreatedAt.Equal(createdAt) || !room.UpdatedAt.Equal(createdAt) ||
		!loaded.CreatedAt.Equal(createdAt) || !loaded.UpdatedAt.Equal(now) {
		t.Fatalf("unexpected GORM timestamps: created=%v updated=%v", loaded.CreatedAt, loaded.UpdatedAt)
	}

	previousAdmins := loaded.Settings.Admins
	room.Settings.Name = "updated game"
	room.Settings.Description = ""
	room.Settings.Admins = []model.UserID{"alice", "bob"}
	now = createdAt.Add(10 * time.Minute)
	if err := repo.UpdateRoomSettings(ctx, roomID, room.Settings); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteAdmins(ctx, roomID, previousAdmins); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateAdmins(ctx, roomID, room.Settings.Admins); err != nil {
		t.Fatal(err)
	}

	updated := readRoomData(t, ctx, repo, roomID)
	if !updated.CreatedAt.Equal(createdAt) || !updated.UpdatedAt.Equal(now) {
		t.Fatalf("expected settings update to advance only UpdatedAt: created=%v updated=%v", updated.CreatedAt, updated.UpdatedAt)
	}
	if updated.Settings.Name != "updated game" || updated.Settings.Description != "" ||
		!slices.Equal(updated.Settings.Admins, room.Settings.Admins) {
		t.Fatalf("unexpected updated settings: %+v", updated.Settings)
	}
	if !reflect.DeepEqual(updated.Participants, loaded.Participants) ||
		!reflect.DeepEqual(updated.Cards, loaded.Cards) ||
		!reflect.DeepEqual(updated.BingoRecords, loaded.BingoRecords) ||
		!reflect.DeepEqual(updated.ReachRecords, loaded.ReachRecords) {
		t.Fatalf("expected settings update to preserve game data: %+v", updated)
	}
	if len(updated.Messages) != 1 || updated.Messages[0].MessageID != message.MessageID {
		t.Fatalf("expected room update to preserve message history: %+v", updated.Messages)
	}
	if !slices.Equal(updated.PickedBalls, loaded.PickedBalls) {
		t.Fatalf("unexpected updated picked balls: %+v", updated.PickedBalls)
	}

	now = createdAt.Add(time.Hour)
	second := model.NewRoom(
		mustRoomID("66666666-6666-6666-6666-666666666666"),
		"654321",
		model.RoomSettings{
			Name:        "second game",
			Description: "",
			Admins:      []model.UserID{"owner"},
		},
	)
	if err := repo.CreateRoom(ctx, second); err != nil {
		t.Fatalf("failed to save second room: %v", err)
	}

	rooms, err = repo.GetRooms(ctx)
	if err != nil {
		t.Fatalf("failed to list rooms: %v", err)
	}
	if len(rooms) != 2 {
		t.Fatalf("expected 2 rooms, got %d", len(rooms))
	}
	if rooms[0].RoomID != second.RoomID || rooms[1].RoomID != roomID {
		t.Fatalf("unexpected room order: %+v", rooms)
	}
}

func TestGetRoomNotFound(t *testing.T) {
	repo := NewRepository(newRepositoryTestDB(t))

	_, err := repo.GetRoom(context.Background(), mustRoomID("77777777-7777-7777-7777-777777777777"))
	if !errors.Is(err, model.ErrRoomNotFound) {
		t.Fatalf("expected model.ErrRoomNotFound, got %v", err)
	}
}

func TestCreateCardsRejectsDuplicateCardNumbers(t *testing.T) {
	ctx := context.Background()
	repo := NewRepository(newRepositoryTestDB(t))
	room := model.NewRoom(mustRoomID("99999999-9999-9999-9999-999999999999"), "999999", model.RoomSettings{
		Name:        "duplicate card number game",
		Description: "",
		Admins:      []model.UserID{"owner"},
	})

	room.Cards = []model.Card{
		testCard("22222222-2222-2222-2222-222222222222", "alice"),
		testCard("33333333-3333-3333-3333-333333333333", "bob"),
	}

	if err := repo.CreateRoom(ctx, room); err != nil {
		t.Fatalf("failed to create room: %v", err)
	}
	room.State = model.RoomStatePlaying
	err := repo.CreateCards(ctx, room.RoomID, room.Cards)
	if !errors.Is(err, repository.ErrInvalidRoomAggregate) {
		t.Fatalf("expected repository.ErrInvalidRoomAggregate, got %v", err)
	}
}

func TestTransactionRunnerRollsBackRepositoryChanges(t *testing.T) {
	ctx := context.Background()
	db := newRepositoryTestDB(t)
	repo := NewRepository(db)
	runner := NewTransaction(db, func(r *Repository) *Repository { return r })

	room := model.NewRoom(
		mustRoomID("88888888-8888-8888-8888-888888888888"),
		"888888",
		model.RoomSettings{
			Name:        "rollback game",
			Description: "",
			Admins:      []model.UserID{"owner"},
		},
	)
	rollbackErr := errors.New("rollback")

	err := runner(ctx, func(repo *Repository) error {
		if err := repo.CreateRoom(ctx, room); err != nil {
			return err
		}
		if _, err := repo.GetRoom(ctx, room.RoomID); err != nil {
			return fmt.Errorf("expected room to be visible inside transaction: %w", err)
		}
		return rollbackErr
	})
	if !errors.Is(err, rollbackErr) {
		t.Fatalf("expected rollback error, got %v", err)
	}

	_, err = repo.GetRoom(ctx, room.RoomID)
	if !errors.Is(err, model.ErrRoomNotFound) {
		t.Fatalf("expected rolled back room to be absent, got %v", err)
	}
}

func readRoomData(t *testing.T, ctx context.Context, repo *Repository, roomID model.RoomID) *model.Room {
	t.Helper()
	room := mustRead(t, repo.GetRoom, ctx, roomID)
	room.Settings.Admins = mustRead(t, repo.GetAdmins, ctx, roomID)
	room.Participants = mustRead(t, repo.GetParticipants, ctx, roomID)
	room.Cards = mustRead(t, repo.GetCards, ctx, roomID)
	room.PickedBalls = mustRead(t, repo.GetPickedBalls, ctx, roomID)
	room.BingoRecords = mustRead(t, repo.GetBingoRecords, ctx, roomID)
	room.ReachRecords = mustRead(t, repo.GetReachRecords, ctx, roomID)
	room.Messages = mustRead(t, repo.GetMessages, ctx, roomID)
	return room
}

func mustRead[T any](t *testing.T, read func(context.Context, model.RoomID) (T, error), ctx context.Context, roomID model.RoomID) T {
	t.Helper()
	value, err := read(ctx, roomID)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func newRepositoryTestDB(t *testing.T) *gorm.DB { return testutil.NewRoomDB(t) }

func testCard(cardID string, ownerUserID model.UserID) model.Card {
	var cells [25]model.CardCell
	for i := range cells {
		cell := model.CardCell{
			Index:     model.CellIndex(i),
			CellState: model.CardCellStateClosed,
		}
		if i == 12 {
			cell.CellState = model.CardCellStateOpen
		} else {
			number := model.BallNumber(i + 1)
			cell.Number = &number
		}
		cells[i] = cell
	}

	return model.Card{
		CardID:      model.CardID(uuid.MustParse(cardID)),
		CardNumber:  "000000000000000000000000000000000222",
		OwnerUserID: ownerUserID,
		Cells:       cells,
	}
}

func mustRoomID(value string) model.RoomID {
	return model.RoomID(uuid.MustParse(value))
}

func mustRecordID(value string) model.RecordID {
	return model.RecordID(uuid.MustParse(value))
}

func mustMessageID(value string) model.MessageID {
	return model.MessageID(uuid.MustParse(value))
}

func TestNewRoomQRCodeVisibility(t *testing.T) {
	ctx := t.Context()
	repo := NewRepository(newRepositoryTestDB(t))
	room := model.NewRoom(mustRoomID("11111111-1111-1111-1111-111111111111"), "123456", model.RoomSettings{Name: "test"})
	if err := repo.CreateRoom(ctx, room); err != nil {
		t.Fatal(err)
	}
	for i, visible := range []bool{false, true, false} {
		if i > 0 {
			if err := repo.UpdateRoomQRCode(ctx, room.RoomID, visible); err != nil {
				t.Fatal(err)
			}
		}
		loaded, err := repo.GetRoom(ctx, room.RoomID)
		if err != nil {
			t.Fatal(err)
		}
		if loaded.QrCodeVisible != visible {
			t.Fatalf("QR コード表示 = %v, 期待値 = %v", loaded.QrCodeVisible, visible)
		}
	}
}
