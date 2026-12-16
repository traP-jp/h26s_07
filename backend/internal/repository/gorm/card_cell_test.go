package gormrepo

import (
	"context"
	"testing"

	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
)

func TestUpdateCardCells(t *testing.T) {
	ctx := context.Background()
	db := newRepositoryTestDB(t)
	repo := NewRepository(db)
	roomID := mustRoomID("11111111-1111-1111-1111-111111111111")
	room := model.NewRoom(roomID, "123456", model.RoomSettings{Name: "test", Admins: []model.UserID{"owner"}})
	if err := repo.CreateRoom(ctx, room); err != nil {
		t.Fatal(err)
	}
	cards := []model.Card{
		testCard("22222222-2222-2222-2222-222222222222", "owner"),
		testCard("33333333-3333-3333-3333-333333333333", "alice"),
	}
	cards[1].CardNumber = "000000000000000000000000000000000333"
	if err := repo.CreateCards(ctx, roomID, cards); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateCardCells(ctx, cards); err != nil {
		t.Fatal(err)
	}
	updates := []repository.CardCellUpdate{
		{CardID: cards[0].CardID, Cell: model.CardCell{Index: 0, CellState: model.CardCellStateOpen}},
		{CardID: cards[1].CardID, Cell: model.CardCell{Index: 1, CellState: model.CardCellStateReach}},
	}
	if err := repo.UpdateCardCells(ctx, updates); err != nil {
		t.Fatal(err)
	}
	loaded, err := repo.GetCards(ctx, roomID)
	if err != nil {
		t.Fatal(err)
	}
	states := make(map[model.CardID][2]model.CardCellState, len(loaded))
	for _, card := range loaded {
		states[card.CardID] = [2]model.CardCellState{card.Cells[0].CellState, card.Cells[1].CellState}
	}
	if states[cards[0].CardID][0] != model.CardCellStateOpen || states[cards[1].CardID][1] != model.CardCellStateReach {
		t.Fatalf("batched update did not persist expected cells: %v", states)
	}
}

func TestUpdateCardCellsEmpty(t *testing.T) {
	if err := NewRepository(newRepositoryTestDB(t)).UpdateCardCells(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
}
