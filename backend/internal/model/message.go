package model

import (
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type MessageID uuid.UUID

type Message struct {
	MessageID MessageID
	Content   string
	Author    UserID
	CreatedAt time.Time
}

func NewMessage(state RoomState, isMember bool, user UserID, content string, now time.Time, messageID MessageID) (Message, error) {
	if !isMember {
		return Message{}, ErrRoomMessageNotAllowed
	}
	if state == RoomStateFinished {
		return Message{}, ErrRoomMessageNotPostable
	}
	if content == "" || utf8.RuneCountInString(content) > 500 {
		return Message{}, ErrMessageInvalid
	}
	message := Message{
		MessageID: messageID,
		Content:   content,
		Author:    user,
		CreatedAt: now,
	}

	return message, nil
}
