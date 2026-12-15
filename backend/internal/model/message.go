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

func NewMessage(user UserID, content string, now time.Time, messageID MessageID) (Message, error) {
	if content == "" || utf8.RuneCountInString(content) > 500 {
		return Message{}, ErrMessageInvalid
	}
	return Message{
		MessageID: messageID,
		Content:   content,
		Author:    user,
		CreatedAt: now,
	}, nil
}
