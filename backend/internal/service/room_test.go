package service

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/repository"
	"github.com/traP-jp/h26_07/backend/internal/repository/gorm"
	"github.com/traP-jp/h26_07/backend/internal/testutil"
)

type testEvents struct {
	events []any
	fail   bool
	check  func()
}

func (e *testEvents) SendRoom(_ context.Context, _ model.RoomID, event event.Event) error {
	if e.check != nil {
		e.check()
	}
	e.events = append(e.events, event)
	if e.fail {
		return errors.New("broadcast failed")
	}
	return nil
}
func (e *testEvents) SendParticipant(ctx context.Context, id model.RoomID, _ model.UserID, event event.Event) error {
	return e.SendRoom(ctx, id, event)
}

type testServices struct {
	*Services
	repo *gormrepo.Repository
}

func testService(t *testing.T) (*testServices, *gormrepo.Repository, *testEvents, model.RoomID) {
	t.Helper()
	return testServiceWithDB(t, testutil.NewRoomDB(t))
}

func testServiceWithDB(t *testing.T, db *gorm.DB) (*testServices, *gormrepo.Repository, *testEvents, model.RoomID) {
	t.Helper()
	// SQLite の共有メモリ DB では書き込みを単一接続で実行する。並行トランザクションは MariaDB で検証する。
	pool, err := db.DB()
	mustSucceed(t, err)
	pool.SetMaxOpenConns(1)
	repo := gormrepo.NewRepository(db)
	events := &testEvents{}
	service := NewServices(Transactions{
		Room:        gormrepo.NewTransaction(db, func(r *gormrepo.Repository) RoomStore { return r }),
		Message:     gormrepo.NewTransaction(db, func(r *gormrepo.Repository) MessageStore { return r }),
		Participant: gormrepo.NewTransaction(db, func(r *gormrepo.Repository) ParticipantStore { return r }),
		Game:        gormrepo.NewTransaction(db, func(r *gormrepo.Repository) GameStore { return r }),
		Pick:        gormrepo.NewTransaction(db, func(r *gormrepo.Repository) PickStore { return r }),
		Settings:    gormrepo.NewTransaction(db, func(r *gormrepo.Repository) SettingsStore { return r }),
		QRCode:      gormrepo.NewTransaction(db, func(r *gormrepo.Repository) QRCodeStore { return r }),
		Query:       gormrepo.NewTransaction(db, func(r *gormrepo.Repository) QueryStore { return r }),
	}, events)
	room, err := service.CreateRoom(context.Background(), model.RoomSettings{Name: "test"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := service.PostParticipants(context.Background(), room.RoomID, "alice"); err != nil {
		t.Fatal(err)
	}
	events.events = nil
	return &testServices{service, repo}, repo, events, room.RoomID
}

func TestListRoomsSummarizesEachRoom(t *testing.T) {
	s, repo, _, firstID := testService(t)
	ctx := context.Background()
	mustSucceed(t, s.PostParticipants(ctx, firstID, "bob"))
	mustSucceed(t, s.StartGame(ctx, firstID, "admin"))
	first, err := s.readAllForTest(ctx, firstID)
	mustSucceed(t, err)
	second, err := s.CreateRoom(ctx, model.RoomSettings{Name: "second"}, "admin")
	mustSucceed(t, err)
	mustSucceed(t, s.PostParticipants(ctx, second.RoomID, "alice"))

	now := time.Date(2026, 6, 27, 12, 0, 0, 0, time.UTC)
	mustSucceed(t, repo.CreateBingoRecords(ctx, firstID, first.Cards, []model.BingoRecord{
		{RecordID: model.RecordID(uuid.New()), UserID: "alice", Line: 0, Order: 1, CreatedAt: now},
		{RecordID: model.RecordID(uuid.New()), UserID: "alice", Line: 1, Order: 2, CreatedAt: now.Add(time.Minute)},
	}))
	mustSucceed(t, repo.CreateReachRecords(ctx, firstID, []model.ReachRecord{
		{RecordID: model.RecordID(uuid.New()), UserID: "alice", CreatedAt: now},
		{RecordID: model.RecordID(uuid.New()), UserID: "bob", CreatedAt: now},
	}))
	mustSucceed(t, repo.CreateReachRecords(ctx, second.RoomID, []model.ReachRecord{
		{RecordID: model.RecordID(uuid.New()), UserID: "alice", CreatedAt: now},
	}))

	rooms, err := s.ListRooms(ctx)
	mustSucceed(t, err)
	if len(rooms) != 2 || rooms[0].RoomID != second.RoomID || rooms[1].RoomID != firstID {
		t.Fatalf("unexpected room order: %+v", rooms)
	}
	if len(rooms[0].BingoSummaries) != 0 || len(rooms[0].ReachSummaries) != 1 || rooms[0].ReachSummaries[0].UserID != "alice" {
		t.Fatalf("unexpected second room results: %+v", rooms[0])
	}
	bingos := rooms[1].BingoSummaries
	if len(bingos) != 1 || bingos[0].UserID != "alice" || !slices.Equal(bingos[0].BingoOrders, []model.BingoOrder{1, 2}) || !bingos[0].CreatedAt.Equal(now) {
		t.Fatalf("unexpected first room bingos: %+v", bingos)
	}
	if reaches := rooms[1].ReachSummaries; len(reaches) != 1 || reaches[0].UserID != "bob" {
		t.Fatalf("unexpected first room reaches: %+v", reaches)
	}
}

func TestJoinBroadcastsParticipantOnce(t *testing.T) {
	s, _, events, id := testService(t)
	ctx := context.Background()
	mustSucceed(t, s.PostParticipants(ctx, id, "bob"))
	if len(events.events) != 1 {
		t.Fatalf("got %d events, want 1", len(events.events))
	}
	display, ok := events.events[0].(event.DisplayParticipantJoined)
	if !ok || display.UserID != "bob" {
		t.Fatalf("unexpected display event: %#v", events.events[0])
	}
	events.events = nil
	mustSucceed(t, s.PostParticipants(ctx, id, "bob"))
	if len(events.events) != 0 {
		t.Fatal("repeat join broadcast an event")
	}
}
func mustSucceed(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentMessagesAndPicks(t *testing.T) {
	s, _, _, id := testService(t)
	ctx := context.Background()
	mustSucceed(t, s.StartGame(ctx, id, "admin"))
	before, err := s.readAllForTest(ctx, id)
	mustSucceed(t, err)
	var wg sync.WaitGroup
	errs := make(chan error, 301)
	for user := 0; user < 10; user++ {
		wg.Add(1)
		go func(user int) {
			defer wg.Done()
			for i := 0; i < 30; i++ {
				_, err := s.PostMessage(ctx, id, "alice", fmt.Sprintf("%d:%d", user, i))
				if err != nil {
					errs <- err
				}
			}
		}(user)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 30; i++ {
			if err := s.StartPick(ctx, id, "admin"); err != nil {
				errs <- err
				return
			}
			if err := s.FinishPick(ctx, id, "admin"); err != nil {
				errs <- err
				return
			}
		}
	}()
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	room, err := s.readAllForTest(ctx, id)
	mustSucceed(t, err)
	if len(room.Messages) != 300 || len(room.PickedBalls) != 30 || room.PickState != model.RoomPickStateIdle || len(room.Cards) != 1 || len(room.Participants) != 1 {
		t.Fatalf("lost data: messages=%d picks=%d cards=%d participants=%d state=%s", len(room.Messages), len(room.PickedBalls), len(room.Cards), len(room.Participants), room.PickState)
	}
	seen := map[string]bool{}
	for _, message := range room.Messages {
		if seen[message.Content] {
			t.Fatal("duplicate message")
		}
		seen[message.Content] = true
	}
	if room.Cards[0].CardID != before.Cards[0].CardID {
		t.Fatal("card replaced")
	}
	for i, cell := range room.Cards[0].Cells {
		if !reflect.DeepEqual(cell.Number, before.Cards[0].Cells[i].Number) {
			t.Fatal("cell number changed")
		}
		wantOpen := cell.Number == nil || slices.Contains(room.PickedBalls, *cell.Number)
		if (cell.CellState == model.CardCellStateOpen || cell.CellState == model.CardCellStateBingo) != wantOpen {
			t.Fatalf("cell %d inconsistent with picks", i)
		}
	}
}

func TestRetrySafeControlsAndEventOrder(t *testing.T) {
	s, _, events, id := testService(t)
	ctx := context.Background()
	mustSucceed(t, s.StartGame(ctx, id, "admin"))
	before, err := s.readAllForTest(ctx, id)
	mustSucceed(t, err)
	events.events = nil
	mustSucceed(t, s.StartGame(ctx, id, "admin"))
	after, err := s.readAllForTest(ctx, id)
	mustSucceed(t, err)
	if !reflect.DeepEqual(before, after) || len(events.events) != 0 {
		t.Fatal("start retry changed room")
	}
	mustSucceed(t, s.PostParticipants(ctx, id, "alice"))
	mustSucceed(t, s.CancelPick(ctx, id, "admin"))
	if err := s.FinishPick(ctx, id, "admin"); !errors.Is(err, model.ErrRoomPickNotFinishable) {
		t.Fatalf("finish idle: %v", err)
	}
	mustSucceed(t, s.StartPick(ctx, id, "admin"))
	events.events = nil
	mustSucceed(t, s.StartPick(ctx, id, "admin"))
	if len(events.events) != 2 {
		t.Fatal("start retry did not rebroadcast")
	}
	if _, ok := events.events[0].(event.DisplayPickStarted); !ok {
		t.Fatal("missing display start")
	}
	if _, ok := events.events[1].(event.ParticipantPickStarted); !ok {
		t.Fatal("missing participant start")
	}
	for _, control := range []func(context.Context, model.RoomID, model.UserID) error{s.StartGame, s.FinishGame, s.StartPick, s.CancelPick} {
		if err := control(ctx, id, "alice"); !errors.Is(err, model.ErrRoomForbidden) {
			t.Fatalf("permission error: %v", err)
		}
	}
	events.events = nil
	mustSucceed(t, s.FinishGame(ctx, id, "admin"))
	if len(events.events) != 4 {
		t.Fatalf("events: %d", len(events.events))
	}
	if _, ok := events.events[0].(event.DisplayPickCanceled); !ok {
		t.Fatal("missing display cancel")
	}
	if _, ok := events.events[1].(event.ParticipantPickCanceled); !ok {
		t.Fatal("missing participant cancel")
	}
	if _, ok := events.events[2].(event.ParticipantGameFinished); !ok {
		t.Fatal("missing participant finish")
	}
	if _, ok := events.events[3].(event.DisplayGameFinished); !ok {
		t.Fatal("missing display finish")
	}
	events.events = nil
	mustSucceed(t, s.FinishGame(ctx, id, "admin"))
	mustSucceed(t, s.PostParticipants(ctx, id, "alice"))
	if len(events.events) != 0 {
		t.Fatal("finish retry broadcast")
	}
}

func TestBroadcastFailureAfterCommit(t *testing.T) {
	s, _, events, id := testService(t)
	ctx := context.Background()
	events.fail = true
	events.check = func() {
		room, err := s.readAllForTest(ctx, id)
		mustSucceed(t, err)
		if len(room.Messages) != 1 {
			t.Fatal("broadcast happened before commit")
		}
	}
	message, err := s.PostMessage(ctx, id, "alice", "hello")
	mustSucceed(t, err)
	if message == nil || len(events.events) != 2 {
		t.Fatal("broadcast failure interrupted remaining events")
	}
}

func TestCreateRetriesRoomCodeCollision(t *testing.T) {
	s, _, _, _ := testService(t)
	tx := s.RoomService.tx
	attempts := 0
	s.RoomService.tx = func(ctx context.Context, run func(RoomStore) error) error {
		attempts++
		if attempts == 1 {
			return repository.ErrRoomCodeConflict
		}
		return tx(ctx, run)
	}
	_, err := s.CreateRoom(context.Background(), model.RoomSettings{Name: "second"}, "admin")
	mustSucceed(t, err)
	if attempts != 2 {
		t.Fatalf("作成回数 = %d", attempts)
	}
}

func TestRoomLockCoversBroadcastAndSnapshotRegistration(t *testing.T) {
	s, _, events, id := testService(t)
	ctx := context.Background()
	// 状態変更が待機している間に、スナップショット読み込みと購読登録を行う状況を再現する。
	unlock := s.LockRoom(id)
	snapshot, err := s.readAllForTest(ctx, id)
	mustSucceed(t, err)
	done := make(chan error, 1)
	go func() { _, err := s.PostMessage(ctx, id, "alice", "first"); done <- err }()
	registered := false
	events.check = func() {
		if !registered {
			t.Error("broadcast before registration")
		}
	}
	if len(snapshot.Messages) != 0 {
		t.Fatal("unexpected snapshot")
	}
	registered = true
	unlock()
	mustSucceed(t, <-done)
	// 配信が停止していても、別の投稿はコミットできる。
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	events.check = func() { once.Do(func() { close(entered); <-release }) }
	go func() { _, err := s.PostMessage(ctx, id, "alice", "second"); done <- err }()
	<-entered
	room, err := s.readAllForTest(ctx, id)
	mustSucceed(t, err)
	if len(room.Messages) != 2 {
		t.Fatal("broadcast before commit")
	}
	committed := make(chan struct{})
	tx := s.MessageService.tx
	s.MessageService.tx = func(ctx context.Context, run func(MessageStore) error) error {
		err := tx(ctx, run)
		close(committed)
		return err
	}
	next := make(chan error, 1)
	go func() { _, err := s.PostMessage(ctx, id, "alice", "third"); next <- err }()
	select {
	case <-committed:
	case <-time.After(3 * time.Second):
		close(release)
		t.Fatal("配信中の別投稿がコミットできない")
	}
	// 両方のイベントを配信し終えるまで、ルームのロックが保持されることを確認する。
	s.subscriptions.mu.Lock()
	entry := s.subscriptions.entries[id]
	if entry == nil {
		t.Error("room lock released during broadcast")
	} else if entry.TryLock() {
		entry.Unlock()
		t.Error("room lock not held during broadcast")
	}
	s.subscriptions.mu.Unlock()
	close(release)
	mustSucceed(t, <-done)
	mustSucceed(t, <-next)
	room, err = s.readAllForTest(ctx, id)
	mustSucceed(t, err)
	if len(room.Messages) != 3 {
		t.Fatal("mutation lost after broadcast")
	}
}

func TestTransactionFailureDoesNotBroadcast(t *testing.T) {
	s, _, events, id := testService(t)
	before, err := s.readAllForTest(context.Background(), id)
	mustSucceed(t, err)
	tx := s.MessageService.tx
	s.MessageService.tx = func(ctx context.Context, run func(MessageStore) error) error {
		return tx(ctx, func(store MessageStore) error {
			if err := run(store); err != nil {
				return err
			}
			return errors.New("transaction failed")
		})
	}
	_, err = s.PostMessage(context.Background(), id, "alice", "rolled back")
	if err == nil {
		t.Fatal("expected transaction failure")
	}
	if len(events.events) != 0 {
		t.Fatal("broadcast on rollback")
	}
	room, err := s.readAllForTest(context.Background(), id)
	mustSucceed(t, err)
	if len(room.Messages) != 0 || !room.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatal("failed mutation persisted")
	}
}
func TestRoomCodeRemainsReservedAfterFinish(t *testing.T) {
	s, repo, _, id := testService(t)
	ctx := context.Background()
	room, err := s.readAllForTest(ctx, id)
	mustSucceed(t, err)
	other := model.NewRoom(model.RoomID(uuid.New()), room.RoomCode, room.Settings)
	if err := repo.CreateRoom(ctx, other); !errors.Is(err, repository.ErrRoomCodeConflict) {
		t.Fatalf("待機中のコード重複: %v", err)
	}
	mustSucceed(t, s.StartGame(ctx, id, "admin"))
	if err := repo.CreateRoom(ctx, other); !errors.Is(err, repository.ErrRoomCodeConflict) {
		t.Fatalf("ゲーム中のコード重複: %v", err)
	}
	mustSucceed(t, s.FinishGame(ctx, id, "admin"))
	if err := repo.CreateRoom(ctx, other); !errors.Is(err, repository.ErrRoomCodeConflict) {
		t.Fatalf("終了後のコード重複: %v", err)
	}
}

func TestStartPickExhaustionPersists(t *testing.T) {
	s, repo, events, id := testService(t)
	ctx := context.Background()
	mustSucceed(t, s.StartGame(ctx, id, "admin"))
	for range 75 {
		mustSucceed(t, s.StartPick(ctx, id, "admin"))
		mustSucceed(t, s.FinishPick(ctx, id, "admin"))
	}
	room, err := s.readAllForTest(ctx, id)
	mustSucceed(t, err)
	if len(room.BingoRecords) != model.BingoLineCount || len(room.ReachRecords) != 1 {
		t.Fatalf("expected all bingo lines and one initial reach, got %d bingo records and %d reach records", len(room.BingoRecords), len(room.ReachRecords))
	}
	for _, cell := range room.Cards[0].Cells {
		if cell.CellState != model.CardCellStateBingo {
			t.Fatalf("expected cell %d to be bingo, got %s", cell.Index, cell.CellState)
		}
	}
	// Recreate an existing room whose data has all balls but still has an idle pick state.
	room.PickState = model.RoomPickStateIdle
	mustSucceed(t, repo.UpdateRoomPickState(ctx, room.RoomID, room.PickState))
	events.events = nil
	if err := s.StartPick(ctx, id, "admin"); !errors.Is(err, model.ErrNoDrawableBalls) {
		t.Fatalf("exhausted start: %v", err)
	}
	room, err = s.readAllForTest(ctx, id)
	mustSucceed(t, err)
	if room.PickState != model.RoomPickStateExhausted || len(events.events) != 0 {
		t.Fatal("exhaustion was rolled back or broadcast started")
	}
	if err := s.FinishPick(ctx, id, "alice"); !errors.Is(err, model.ErrRoomForbidden) {
		t.Fatalf("permission: %v", err)
	}
}

func TestMessageMembershipAndGameEnd(t *testing.T) {
	s, _, _, id := testService(t)
	ctx := context.Background()
	for _, user := range []model.UserID{"admin", "alice"} {
		_, err := s.PostMessage(ctx, id, user, "hello")
		mustSucceed(t, err)
	}
	if _, err := s.PostMessage(ctx, id, "bob", "hello"); !errors.Is(err, model.ErrRoomMessageNotAllowed) {
		t.Fatalf("未参加者の投稿エラー = %v", err)
	}
	if _, err := s.GetMessages(ctx, id, "bob"); !errors.Is(err, model.ErrRoomForbidden) {
		t.Fatalf("未参加者の履歴取得エラー = %v", err)
	}
	mustSucceed(t, s.StartGame(ctx, id, "admin"))
	mustSucceed(t, s.FinishGame(ctx, id, "admin"))
	if _, err := s.PostMessage(ctx, id, "alice", "hello"); !errors.Is(err, model.ErrRoomMessageNotPostable) {
		t.Fatalf("終了後の投稿エラー = %v", err)
	}
	messages, err := s.GetMessages(ctx, id, "alice")
	mustSucceed(t, err)
	if len(messages) != 2 {
		t.Fatalf("終了後の履歴件数 = %d", len(messages))
	}
}

func TestMutationRollsBackNoDrawableBalls(t *testing.T) {
	s, repo, _, id := testService(t)
	ctx := context.Background()
	before, err := repo.GetRoom(ctx, id)
	mustSucceed(t, err)
	err = s.QRCodeService.run(ctx, id, ordered, func(repo QRCodeStore, _ *eventQueue) error {
		if err := repo.UpdateRoomQRCode(ctx, id, !before.QrCodeVisible); err != nil {
			return err
		}
		return model.ErrNoDrawableBalls
	})
	if !errors.Is(err, model.ErrNoDrawableBalls) {
		t.Fatalf("更新エラー = %v", err)
	}
	after, err := repo.GetRoom(ctx, id)
	mustSucceed(t, err)
	if after.QrCodeVisible != before.QrCodeVisible {
		t.Fatal("球切れエラーで途中の更新がコミットされた")
	}
}

func TestJoinAndPostPreserveRoomTimestamp(t *testing.T) {
	s, repo, events, id := testService(t)
	ctx := context.Background()
	before, err := repo.GetRoom(ctx, id)
	mustSucceed(t, err)
	mustSucceed(t, s.PostParticipants(ctx, id, "bob"))
	mustSucceed(t, s.PostParticipants(ctx, id, "bob"))
	if len(events.events) != 1 {
		t.Fatalf("参加通知の件数 = %d", len(events.events))
	}
	_, err = s.PostMessage(ctx, id, "bob", "hello")
	mustSucceed(t, err)
	after, err := repo.GetRoom(ctx, id)
	mustSucceed(t, err)
	if !after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatal("参加・投稿でルームの更新日時が変化した")
	}
}

func (s *testServices) readAllForTest(ctx context.Context, roomID model.RoomID) (*model.Room, error) {
	room, err := s.repo.GetRoom(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if err := s.loadRoomMembers(ctx, room); err != nil {
		return nil, err
	}
	if err := loadRoomGameData(ctx, s.repo, room); err != nil {
		return nil, err
	}
	room.Messages, err = s.repo.GetMessages(ctx, roomID)
	if err != nil {
		return nil, err
	}
	return room, nil
}

func (s *testServices) loadRoomMembers(ctx context.Context, room *model.Room) error {
	var err error
	room.Settings.Admins, err = s.repo.GetAdmins(ctx, room.RoomID)
	if err != nil {
		return err
	}
	room.Participants, err = s.repo.GetParticipants(ctx, room.RoomID)
	return err
}

func TestJoinIdempotentAfterStart(t *testing.T) {
	s, repo, events, id := testService(t)
	ctx := t.Context()
	before, err := repo.GetParticipants(ctx, id)
	mustSucceed(t, err)
	for _, transition := range []func(context.Context, model.RoomID, model.UserID) error{s.StartGame, s.FinishGame} {
		mustSucceed(t, transition(ctx, id, "admin"))
		events.events = nil
		mustSucceed(t, s.PostParticipants(ctx, id, "alice"))
		if err := s.PostParticipants(ctx, id, "bob"); !errors.Is(err, model.ErrRoomNotJoinable) {
			t.Fatalf("新規参加の結果 = %v", err)
		}
		after, err := repo.GetParticipants(ctx, id)
		mustSucceed(t, err)
		if !reflect.DeepEqual(before, after) || len(events.events) != 0 {
			t.Fatal("再参加で参加者情報または通知が変化した")
		}
	}
}
