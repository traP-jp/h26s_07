package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
	"github.com/traP-jp/h26_07/backend/internal/dbmodel"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
	"github.com/traP-jp/h26_07/backend/internal/testutil"
)

func TestDeleteRoom(t *testing.T) {
	db := testutil.NewRoomDB(t)
	repo := repository.NewGormRoomRepository(db)
	e := New(testConfig(), db)
	ctx := t.Context()
	now := time.Now()

	createRoom := func(code model.RoomCode) *model.Room {
		t.Helper()
		room := model.NewRoom(model.RoomID(uuid.New()), code, model.RoomSettings{Name: "game", Admins: []model.UserID{"owner"}}, now)
		if err := room.Join("player", now); err != nil {
			t.Fatal(err)
		}
		card, err := model.MakeRandomCard("player")
		if err != nil {
			t.Fatal(err)
		}
		room.Cards = []model.Card{card}
		room.State = model.RoomStatePlaying
		room.PickedBalls = []model.BallNumber{1, 2}
		room.ReachRecords = []model.ReachRecord{{RecordID: model.RecordID(uuid.New()), UserID: "player", PickBall: 1, CreatedAt: now}}
		room.BingoRecords = []model.BingoRecord{{RecordID: model.RecordID(uuid.New()), UserID: "player", PickBall: 2, Order: 1, CreatedAt: now}}
		room.Messages = []model.Message{{MessageID: model.MessageID(uuid.New()), Author: "player", Content: "hello", CreatedAt: now}}
		if err := repo.Save(ctx, room); err != nil {
			t.Fatal(err)
		}
		stored, err := repo.FindByID(ctx, room.RoomID)
		if err != nil {
			t.Fatal(err)
		}
		return stored
	}
	target := createRoom("123456")
	other := createRoom("654321")
	request := func(id, actor string, want int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodDelete, "/api/rooms/"+id, nil)
		req.Header.Set("X-Forwarded-User", actor)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("delete as %s: got %d (%s), want %d", actor, rec.Code, rec.Body.String(), want)
		}
	}
	request("invalid", "owner", http.StatusBadRequest)
	request(target.RoomID.String(), "player", http.StatusForbidden)
	if err := db.Exec("CREATE TRIGGER fail_room_delete BEFORE DELETE ON rooms BEGIN SELECT RAISE(ABORT, 'test rollback'); END").Error; err != nil {
		t.Fatal(err)
	}
	request(target.RoomID.String(), "owner", http.StatusInternalServerError)
	reloaded, err := repo.FindByID(ctx, target.RoomID)
	if err != nil || !reflect.DeepEqual(reloaded, target) {
		t.Fatalf("failed delete changed the room: %v", err)
	}
	if err := db.Exec("DROP TRIGGER fail_room_delete").Error; err != nil {
		t.Fatal(err)
	}
	request(target.RoomID.String(), "owner", http.StatusNoContent)
	request(target.RoomID.String(), "owner", http.StatusNotFound)
	for _, row := range dbmodel.Models() {
		query := db.Model(row)
		if _, isCell := row.(*dbmodel.RoomCardCell); isCell {
			query = query.Where("card_id = ?", uuid.UUID(target.Cards[0].CardID).String())
		} else {
			query = query.Where("room_id = ?", target.RoomID.String())
		}
		var remaining int64
		if err := query.Count(&remaining).Error; err != nil || remaining != 0 {
			t.Fatalf("%T: %d rows remain, error %v", row, remaining, err)
		}
	}
	reloaded, err = repo.FindByID(ctx, other.RoomID)
	if err != nil || !reflect.DeepEqual(reloaded, other) {
		t.Fatalf("deleting one room changed another: %v", err)
	}
}

func TestDeleteClosesRoomSockets(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if errors.Is(err, syscall.EPERM) {
		t.Skip("sandbox does not allow listening sockets")
	}
	if err != nil {
		t.Fatal(err)
	}
	db := testutil.NewRoomDB(t)
	e := New(testConfig(), db)
	server := &http.Server{Handler: e}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	room := model.NewRoom(model.RoomID(uuid.New()), "123456", model.RoomSettings{Name: "game", Admins: []model.UserID{"owner"}}, time.Now())
	if err := room.Join("player", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := repository.NewGormRoomRepository(db).Save(ctx, room); err != nil {
		t.Fatal(err)
	}
	path := "/api/rooms/" + room.RoomID.String()
	dial := func(mode string) *websocket.Conn {
		t.Helper()
		conn, _, err := websocket.Dial(ctx, "ws://"+listener.Addr().String()+path+"/ws?mode="+mode, &websocket.DialOptions{
			HTTPHeader: http.Header{"X-Forwarded-User": {"player"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.CloseNow() })
		return conn
	}
	sockets := []*websocket.Conn{dial("display"), dial("participant")}
	for _, conn := range sockets {
		if _, _, err := conn.Read(ctx); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(http.MethodDelete, path, nil)
	req.Header.Set("X-Forwarded-User", "owner")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code)
	}
	// 削除時に接続中だった画面と、切断中で後から接続する画面を確認する。
	sockets = append(sockets, dial("display"))
	for _, conn := range sockets {
		if _, _, err := conn.Read(ctx); websocket.CloseStatus(err) != 4004 {
			t.Fatalf("expected terminal close code 4004, got %v", err)
		}
	}
}
