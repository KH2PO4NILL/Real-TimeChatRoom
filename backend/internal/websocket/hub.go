package websocket

import (
	"context"
	"encoding/json"
	"log"
	"strconv"

	"github.com/redis/go-redis/v9"
)

type Hub struct {
	rooms      map[uint]map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan BroadcastMessage
	redis      *redis.Client
}

func NewHub(redisClient *redis.Client) *Hub {
	return &Hub{
		rooms:      make(map[uint]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan BroadcastMessage),
		redis:      redisClient,
	}
}

func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case client := <-h.register:
			h.addClient(ctx, client)
		case client := <-h.unregister:
			h.removeClient(ctx, client)
		case message := <-h.broadcast:
			h.sendToRoom(ctx, message)
		}
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) Broadcast(message BroadcastMessage) {
	h.broadcast <- message
}

func (h *Hub) addClient(ctx context.Context, client *Client) {
	if h.rooms[client.roomID] == nil {
		h.rooms[client.roomID] = make(map[*Client]bool)
	}
	h.rooms[client.roomID][client] = true
	if err := h.markOnline(ctx, client); err != nil {
		log.Printf("failed to mark user online: %v", err)
	}

	h.broadcastUserEvent(ctx, client, MessageTypeUserJoined)
}

func (h *Hub) removeClient(ctx context.Context, client *Client) {
	clients, ok := h.rooms[client.roomID]
	if !ok {
		return
	}
	if _, ok := clients[client]; !ok {
		return
	}

	delete(clients, client)
	close(client.send)
	if len(clients) == 0 {
		delete(h.rooms, client.roomID)
	}

	if err := h.markOffline(ctx, client); err != nil {
		log.Printf("failed to mark user offline: %v", err)
	}

	h.broadcastUserEvent(ctx, client, MessageTypeUserLeft)
}

func (h *Hub) sendToRoom(ctx context.Context, message BroadcastMessage) {
	clients := h.rooms[message.RoomID]
	staleClients := make([]*Client, 0)
	for client := range clients {
		select {
		case client.send <- message.Data:
		default:
			staleClients = append(staleClients, client)
		}
	}

	for _, client := range staleClients {
		h.removeClient(ctx, client)
	}
}

func (h *Hub) broadcastUserEvent(ctx context.Context, client *Client, eventType string) {
	payload, err := json.Marshal(OutboundMessage{
		Type:     eventType,
		RoomID:   client.roomID,
		UserID:   client.userID,
		Username: client.username,
		SentAt:   nowUTC(),
	})
	if err != nil {
		return
	}
	h.sendToRoom(ctx, BroadcastMessage{RoomID: client.roomID, Data: payload})
}

func (h *Hub) markOnline(ctx context.Context, client *Client) error {
	countKey := userConnectionCountKey(client.roomID, client.userID)
	count, err := h.redis.Incr(ctx, countKey).Result()
	if err != nil {
		return err
	}
	if count == 1 {
		return h.redis.SAdd(ctx, roomOnlineUsersKey(client.roomID), client.userID).Err()
	}
	return nil
}

func (h *Hub) markOffline(ctx context.Context, client *Client) error {
	countKey := userConnectionCountKey(client.roomID, client.userID)
	count, err := h.redis.Decr(ctx, countKey).Result()
	if err != nil {
		return err
	}
	if count <= 0 {
		pipe := h.redis.TxPipeline()
		pipe.Del(ctx, countKey)
		pipe.SRem(ctx, roomOnlineUsersKey(client.roomID), client.userID)
		_, err = pipe.Exec(ctx)
		return err
	}
	return nil
}

func roomOnlineUsersKey(roomID uint) string {
	return "chat:room:" + strconv.FormatUint(uint64(roomID), 10) + ":online_users"
}

func userConnectionCountKey(roomID, userID uint) string {
	return "chat:room:" + strconv.FormatUint(uint64(roomID), 10) + ":user:" + strconv.FormatUint(uint64(userID), 10) + ":conn_count"
}
