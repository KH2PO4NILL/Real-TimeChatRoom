package websocket

import (
	"encoding/json"
	"log"
	"time"

	"chatroom/internal/services"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 8192
)

type Client struct {
	hub        *Hub
	conn       *websocket.Conn
	send       chan []byte
	roomID     uint
	userID     uint
	username   string
	messageSvc *services.MessageService
}

func NewClient(hub *Hub, conn *websocket.Conn, roomID, userID uint, username string, messageSvc *services.MessageService) *Client {
	return &Client{
		hub:        hub,
		conn:       conn,
		send:       make(chan []byte, 256),
		roomID:     roomID,
		userID:     userID,
		username:   username,
		messageSvc: messageSvc,
	}
}

func (c *Client) Start() {
	c.hub.Register(c)
	go c.writePump()
	go c.readPump()
}

func (c *Client) readPump() {
	defer func() {
		c.hub.Unregister(c)
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		var inbound InboundMessage
		if err := c.conn.ReadJSON(&inbound); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("websocket read error: %v", err)
			}
			break
		}

		if inbound.Type == "" {
			inbound.Type = MessageTypeChat
		}
		if inbound.Type != MessageTypeChat {
			c.sendError("unsupported message type")
			continue
		}

		message, err := c.messageSvc.SaveMessage(c.roomID, c.userID, inbound.Content)
		if err != nil {
			c.sendError(err.Error())
			continue
		}

		payload, err := json.Marshal(OutboundMessage{
			Type:    MessageTypeChat,
			RoomID:  c.roomID,
			Message: message,
			SentAt:  nowUTC(),
		})
		if err != nil {
			c.sendError("failed to encode message")
			continue
		}

		c.hub.Broadcast(BroadcastMessage{RoomID: c.roomID, Data: payload})
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) sendError(message string) {
	payload, err := json.Marshal(OutboundMessage{Type: MessageTypeError, Error: message, SentAt: nowUTC()})
	if err != nil {
		return
	}
	select {
	case c.send <- payload:
	default:
	}
}

func nowUTC() time.Time {
	return time.Now().UTC()
}
