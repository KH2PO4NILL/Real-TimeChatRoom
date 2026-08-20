package websocket

import (
	"time"

	"chatroom/internal/services"
)

const (
	MessageTypeChat       = "chat"
	MessageTypeError      = "error"
	MessageTypeUserJoined = "user_joined"
	MessageTypeUserLeft   = "user_left"
)

type InboundMessage struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

type OutboundMessage struct {
	Type     string                    `json:"type"`
	RoomID   uint                      `json:"room_id,omitempty"`
	Message  *services.MessageResponse `json:"message,omitempty"`
	UserID   uint                      `json:"user_id,omitempty"`
	Username string                    `json:"username,omitempty"`
	Error    string                    `json:"error,omitempty"`
	SentAt   time.Time                 `json:"sent_at"`
}

type BroadcastMessage struct {
	RoomID uint
	Data   []byte
}
