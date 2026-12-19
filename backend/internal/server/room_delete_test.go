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
	"github.com/traP-jp/h26_07/backend/internal/handler"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
	"github.com/traP-jp/h26_07/backend/internal/repository/gorm"
	"github.com/traP-jp/h26_07/backend/internal/service"
	"github.com/traP-jp/h26_07/backend/internal/testutil"
	"gorm.io/gorm"
)

func seedDeleteRoom(t *testing.T, db *gorm.DB) (*service.Services, *model.Room) {
	t.Helper()
	ctx := t.Context()
	tx := gormrepo.NewTransaction(db, func(r *gormrepo.Repository) repository.Repository { return r })
	svc := service.NewServices(tx, handler.NewWebSocketHub())
	room, err := svc.CreateRoom(ctx, model.RoomSettings{Name: "game"}, "owner")
	if err != nil {
		t.Fatal(err)
	}
	id := room.RoomID
	if err := svc.PostParticipants(ctx, id, "player"); err != nil {
		t.Fatal(err)
	}
	if err := svc.StartGame(ctx, id, "owner"); err != nil {
		t.Fatal(err)
	}
	if err := svc.StartPick(ctx, id, "owner"); err != nil {
		t.Fatal(err)
	}
	if err := svc.FinishPick(ctx, id, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PostMessage(ctx, id, "player", "hello"); err != nil {
		t.Fatal(err)
	}
	snapshot, err := svc.GetParticipantSnapshot(ctx, id, "player")
	if err != nil {
		t.Fatal(err)
	}
	return svc, snapshot
}

func TestDeleteRoom(t *testing.T) {
	db := testutil.NewRoomDB(t)
	e, err := New(testConfig(), db)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	svc, target := seedDeleteRoom(t, db)
	_, other := seedDeleteRoom(t, db)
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
	const failRoomDelete = "CREATE TRIGGER fail_room_delete BEFORE DELETE ON rooms " +
		"BEGIN SELECT RAISE(ABORT, 'test rollback'); END"
	if err := db.Exec(failRoomDelete).Error; err != nil {
		t.Fatal(err)
	}
	request(target.RoomID.String(), "owner", http.StatusInternalServerError)
	reloaded, err := svc.GetParticipantSnapshot(ctx, target.RoomID, "player")
	if err != nil || !reflect.DeepEqual(reloaded, target) {
		t.Fatalf("failed delete changed the room: %v", err)
	}
	if err := db.Exec("DROP TRIGGER fail_room_delete").Error; err != nil {
		t.Fatal(err)
	}
	request(target.RoomID.String(), "owner", http.StatusNoContent)
	request(target.RoomID.String(), "owner", http.StatusNotFound)
	for _, row := range []any{
		&dbmodel.Room{}, &dbmodel.RoomCardCell{}, &dbmodel.RoomCard{},
		&dbmodel.RoomParticipant{}, &dbmodel.RoomAdmin{}, &dbmodel.RoomUser{},
		&dbmodel.RoomPickedBall{}, &dbmodel.RoomMessage{}, &dbmodel.RoomReachRecord{},
		&dbmodel.RoomBingoRecord{},
	} {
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
	reloaded, err = svc.GetParticipantSnapshot(ctx, other.RoomID, "player")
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
	e, err := New(testConfig(), db)
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: e}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, room := seedDeleteRoom(t, db)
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
