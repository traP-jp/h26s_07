package model

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMessageRuneLimit(t *testing.T) {
	for _, content := range []string{strings.Repeat("あ", 500), strings.Repeat("🎉", 500), strings.Repeat("a", 500)} {
		if _, err := NewMessage(RoomStateWaiting, true, "admin", content, time.Now(), MessageID(uuid.New())); err != nil {
			t.Fatal(err)
		}
	}
	for _, content := range []string{"", strings.Repeat("あ", 501), strings.Repeat("🎉", 501)} {
		if _, err := NewMessage(RoomStateWaiting, true, "admin", content, time.Now(), MessageID(uuid.New())); err == nil {
			t.Fatal("invalid content accepted")
		}
	}
}

func TestFinishGamePickCanceled(t *testing.T) {
	for _, picking := range []bool{false, true} {
		room := NewRoom(RoomID(uuid.New()), "123456", RoomSettings{Name: "test", Admins: []UserID{"admin"}})
		room.State = RoomStatePlaying
		if picking {
			room.PickState = RoomPickStatePicking
		}
		result, err := room.FinishGame("admin")
		if err != nil {
			t.Fatal(err)
		}
		if result.PickCanceled != picking || room.State != RoomStateFinished || room.PickState != RoomPickStateIdle {
			t.Fatalf("unexpected finish: %+v", result)
		}
	}
}
