package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/traP-jp/h26_07/backend/internal/openapi"
	"github.com/traP-jp/h26_07/backend/internal/testutil"
)

func TestStrictRoomUnexpectedError(t *testing.T) {
	db := testutil.NewRoomDB(t)
	e, err := New(testConfig(), db)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/rooms", nil)
	req.Header.Set("X-Forwarded-User", "alice")
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("unexpected status %d: %s", rec.Code, rec.Body.String())
	}
	var body openapi.Error
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Message != http.StatusText(http.StatusInternalServerError) {
		t.Fatalf("unexpected error response: %+v", body)
	}
}

func TestStrictRoomRoutes(t *testing.T) {
	e, err := New(testConfig(), testutil.NewRoomDB(t))
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path, user, body string, wantStatus int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-Forwarded-User", user)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != wantStatus {
			t.Fatalf("%s %s returned %d, want %d: %s", method, path, rec.Code, wantStatus, rec.Body.String())
		}
		return rec
	}
	decode := func(rec *httptest.ResponseRecorder, value any) {
		t.Helper()
		if err := json.NewDecoder(rec.Body).Decode(value); err != nil {
			t.Fatal(err)
		}
	}

	var user openapi.User
	decode(request(http.MethodGet, "/api/me", " alice ", "", http.StatusOK), &user)
	if user.UserID != "alice" {
		t.Fatalf("unexpected authenticated user: %+v", user)
	}

	var room openapi.Room
	decode(request(http.MethodPost, "/api/rooms", "admin", `{"settings":{"name":"Strict bingo","description":""}}`, http.StatusOK), &room)
	roomPath := "/api/rooms/" + room.RoomID.String()
	request(http.MethodGet, roomPath+"/ws?mode=participant", "", "", http.StatusUnauthorized)
	request(http.MethodGet, roomPath, "alice", "", http.StatusForbidden)
	request(http.MethodPost, roomPath+"/participants", " alice ", "", http.StatusNoContent)
	request(http.MethodGet, roomPath, "alice", "", http.StatusOK)

	var message openapi.Message
	decode(request(http.MethodPost, roomPath+"/chats", " alice ", `{"content":"hello"}`, http.StatusOK), &message)
	var history []openapi.Message
	decode(request(http.MethodGet, roomPath+"/chats", "alice", "", http.StatusOK), &history)
	if message.Author.UserID != "alice" || message.Content != "hello" || len(history) != 1 || history[0].MessageID != message.MessageID {
		t.Fatalf("unexpected message or chat history: %+v %+v", message, history)
	}

	for _, tc := range []struct {
		method, path string
	}{
		{http.MethodPost, "/api/rooms"},
		{http.MethodPost, roomPath + "/chats"},
		{http.MethodPut, roomPath + "/settings"},
		{http.MethodPost, "/api/rooms/not-a-uuid/chats"},
		{http.MethodGet, "/api/rooms/not-a-uuid"},
	} {
		request(tc.method, tc.path, "admin", "{", http.StatusBadRequest)
	}

	request(http.MethodPut, roomPath+"/settings", "admin", `{"settings":{"name":"Updated","description":""}}`, http.StatusOK)
	request(http.MethodPost, roomPath+"/control/start", "alice", "", http.StatusForbidden)
	request(http.MethodPost, roomPath+"/control/start", "admin", "", http.StatusNoContent)
	request(http.MethodPost, roomPath+"/control/qrcode/hide", "admin", "", http.StatusNoContent)
	request(http.MethodPost, roomPath+"/control/qrcode/show", "admin", "", http.StatusNoContent)
	request(http.MethodPost, roomPath+"/control/pick/finish", "admin", "", http.StatusConflict)
	request(http.MethodPost, roomPath+"/control/pick/start", "admin", "", http.StatusNoContent)
	request(http.MethodPost, roomPath+"/control/pick/cancel", "admin", "", http.StatusNoContent)
	request(http.MethodPost, roomPath+"/control/pick/start", "admin", "", http.StatusNoContent)
	request(http.MethodPost, roomPath+"/control/pick/finish", "admin", "", http.StatusNoContent)
	request(http.MethodPost, roomPath+"/control/finish", "admin", "", http.StatusNoContent)

	var rooms []openapi.Room
	decode(request(http.MethodGet, "/api/rooms", "alice", "", http.StatusOK), &rooms)
	if len(rooms) != 1 ||
		rooms[0].RoomID != room.RoomID || rooms[0].State != openapi.RoomState("finished") || rooms[0].Settings.Name != "Updated" {
		t.Fatalf("unexpected room list: %+v", rooms)
	}

	server := httptest.NewServer(e)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+roomPath+"/ws?mode=participant", &websocket.DialOptions{
		HTTPHeader: http.Header{"X-Forwarded-User": {"alice"}},
	})
	if err != nil {
		t.Fatalf("upgrade WebSocket: %v", err)
	}
	defer conn.CloseNow()
	_, payload, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read WebSocket initialization: %v", err)
	}
	var event struct{ Type string }
	if err := json.Unmarshal(payload, &event); err != nil || event.Type != "Initialized" {
		t.Fatalf("unexpected WebSocket event: %s, %v", payload, err)
	}
}

func TestOpenAPIRequestValidation(t *testing.T) {
	e, err := New(testConfig(), testutil.NewRoomDB(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, body string }{
		{"設定なし", `{}`},
		{"説明なし", `{"settings":{"name":"test"}}`},
		{"管理者なし", `{"settings":{"name":"test","description":"","adminUserIds":[]}}`},
		{"空のID", `{"settings":{"name":"test","description":"","adminUserIds":[""]}}`},
		{"同じIDを二度指定", `{"settings":{"name":"test","description":"","adminUserIds":["alice","alice"]}}`},
		{"未定義の項目", `{"settings":{"name":"test","description":"","extra":true}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, route := range []struct{ method, path string }{
				{http.MethodPost, "/api/rooms"},
				{http.MethodPut, "/api/rooms/11111111-1111-4111-8111-111111111111/settings"},
			} {
				req := httptest.NewRequest(route.method, route.path, strings.NewReader(tc.body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("X-Forwarded-User", "alice")
				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, req)
				if rec.Code != http.StatusBadRequest || strings.Contains(rec.Body.String(), "alice") {
					t.Fatalf("%s %d: %s", route.method, rec.Code, rec.Body.String())
				}
			}
		})
	}
	req := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("認証前に検証が実行された: %d", rec.Code)
	}
}
