package service

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/testutil"
)

func TestRoomReadScope(t *testing.T) {
	ctx := context.Background()
	db := testutil.NewRoomDB(t)
	s, _, _, id := testServiceWithDB(t, db)
	mustSucceed(t, s.PostParticipants(ctx, id, "bob"))
	_, err := s.PostMessage(ctx, id, "alice", "hello")
	mustSucceed(t, err)

	// 返却時にデータを捨てただけでは検出できないため、実際に取得した行数も調べる。
	reads := map[string]int64{}
	mustSucceed(t, db.Callback().Query().After("gorm:query").Register("test:room_reads", func(tx *gorm.DB) {
		reads[tx.Statement.Table] += tx.RowsAffected
	}))
	forbid := func(tables ...string) {
		t.Helper()
		for _, table := range tables {
			if _, ok := reads[table]; ok {
				t.Fatalf("不要なテーブル %s を取得した: %v", table, reads)
			}
		}
	}

	_, err = s.GetParticipantSnapshot(ctx, id, "alice")
	mustSucceed(t, err)
	forbid("room_cards", "room_card_cells", "room_messages")
	mustSucceed(t, s.StartGame(ctx, id, "admin"))
	clear(reads)
	snapshot, err := s.GetParticipantSnapshot(ctx, id, "alice")
	mustSucceed(t, err)
	if len(snapshot.Cards) != 1 ||
		snapshot.Cards[0].OwnerUserID != "alice" || reads["room_cards"] != 1 ||
		reads["room_card_cells"] != model.CardCellCount || reads["room_participants"] != 1 {
		t.Fatalf("参加者の取得範囲が不正: %v", reads)
	}
	forbid("room_messages")

	clear(reads)
	display, err := s.GetDisplaySnapshot(ctx, id)
	mustSucceed(t, err)
	if len(display.Participants) != 2 {
		t.Fatal("参加者一覧が不完全")
	}
	forbid("room_cards", "room_card_cells", "room_messages")

	clear(reads)
	detail, err := s.GetRoomDetail(ctx, id, "admin")
	mustSucceed(t, err)
	if len(detail.Participants) != 2 {
		t.Fatal("ルーム詳細の参加者一覧が不完全")
	}
	forbid("room_cards", "room_card_cells", "room_messages", "room_picked_balls")

	clear(reads)
	_, err = s.GetParticipantSnapshot(ctx, id, "admin")
	if !errors.Is(err, model.ErrRoomForbidden) {
		t.Fatalf("未参加の管理者が接続できた: %v", err)
	}
	_, err = s.GetRoomDetail(ctx, id, "unknown")
	if !errors.Is(err, model.ErrRoomForbidden) {
		t.Fatalf("未参加者の詳細取得: %v", err)
	}
	forbid("room_cards", "room_card_cells", "room_messages", "room_picked_balls", "room_bingo_records", "room_reach_records")

	clear(reads)
	mustSucceed(t, s.StartPick(ctx, id, "admin"))
	forbid("room_participants", "room_cards", "room_card_cells", "room_messages")
}
