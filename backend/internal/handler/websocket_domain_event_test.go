package handler

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/traP-jp/h26_07/backend/internal/event"
	"github.com/traP-jp/h26_07/backend/internal/model"
	"github.com/traP-jp/h26_07/backend/internal/openapi"
)

func TestDomainEventDelivery(t *testing.T) {
	room := model.NewRoom(model.RoomID(uuid.New()), "123456", model.RoomSettings{Name: "test"})
	card, err := model.MakeRandomCard("alice")
	if err != nil {
		t.Fatal(err)
	}
	message := model.Message{Author: "alice", MessageID: model.MessageID(uuid.New()), Content: "hello"}
	for _, tc := range []struct {
		mode  openapi.WebSocketMode
		name  string
		value event.Event
	}{
		{openapi.Participant, "GameStarted", event.ParticipantGameStarted{Room: room, Card: card}},
		{openapi.Display, "GameStarted", event.DisplayGameStarted{}},
		{openapi.Participant, "PickStarted", event.ParticipantPickStarted{}},
		{openapi.Display, "PickStarted", event.DisplayPickStarted{}},
		{openapi.Participant, "PickCanceled", event.ParticipantPickCanceled{}},
		{openapi.Display, "PickCanceled", event.DisplayPickCanceled{}},
		{openapi.Participant, "PickFinished", event.ParticipantPickFinished{Room: room, Card: card, PickedBall: 1}},
		{openapi.Display, "PickFinished", event.DisplayPickFinished{PickedBall: 1}},
		{openapi.Participant, "AllPicked", event.ParticipantAllPicked{}},
		{openapi.Display, "AllPicked", event.DisplayAllPicked{}},
		{openapi.Participant, "GameFinished", event.ParticipantGameFinished{Room: room, Card: card}},
		{openapi.Display, "GameFinished", event.DisplayGameFinished{}},
		{openapi.Participant, "GameSettingsUpdated", event.ParticipantGameSettingsUpdated{Settings: room.Settings}},
		{openapi.Display, "GameSettingsUpdated", event.DisplayGameSettingsUpdated{Settings: room.Settings}},
		{openapi.Display, "ParticipantJoined", event.DisplayParticipantJoined{UserID: "alice"}},
		{openapi.Display, "ShowQRCode", event.DisplayShowQRCode{}},
		{openapi.Display, "HideQRCode", event.DisplayHideQRCode{}},
		{openapi.Display, "MessageCreated", event.DisplayMessageCreated{Message: message}},
		{openapi.Participant, "MessageCreated", event.ParticipantMessageCreated{Message: message}},
	} {
		t.Run(string(tc.mode)+"/"+tc.name, func(t *testing.T) {
			for _, mode := range []openapi.WebSocketMode{openapi.Display, openapi.Participant} {
				payload, ok, err := marshalWebSocketEventForMode(mode, tc.value)
				if err != nil || ok != (tc.mode == mode) {
					t.Fatalf("配信先 %s: ok=%v err=%v", mode, ok, err)
				}
				if !ok {
					continue
				}
				var value struct {
					Type string
					Body struct {
						Message openapi.Message
						Card    *openapi.Card
					}
				}
				if err := json.Unmarshal(payload, &value); err != nil || value.Type != tc.name {
					t.Fatalf("イベント変換に失敗: %s %v", payload, err)
				}
				if tc.name == "MessageCreated" && value.Body.Message.MessageID != uuid.UUID(message.MessageID) {
					t.Fatal("メッセージ ID が一致しない")
				}
				if tc.name == "PickFinished" {
					if mode == openapi.Display && value.Body.Card != nil {
						t.Fatal("表示画面に個人カードが含まれている")
					}
					if mode == openapi.Participant && (value.Body.Card == nil || value.Body.Card.CardID != uuid.UUID(card.CardID)) {
						t.Fatal("参加者カードが一致しない")
					}
				}
			}
		})
	}
}
