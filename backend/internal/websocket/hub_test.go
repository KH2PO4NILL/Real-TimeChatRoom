package websocket

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/redis/go-redis/v9"
)

func TestSendToRoomFullyRemovesSlowClient(t *testing.T) {
	redisClient := redis.NewClient(&redis.Options{
		Addr:       "unused",
		MaxRetries: -1,
		Dialer: func(context.Context, string, string) (net.Conn, error) {
			return nil, errors.New("redis unavailable in unit test")
		},
	})
	t.Cleanup(func() { _ = redisClient.Close() })

	hub := NewHub(redisClient)
	client := &Client{
		send:   make(chan []byte, 1),
		roomID: 1,
		userID: 2,
	}
	client.send <- []byte("buffer is full")
	hub.rooms[client.roomID] = map[*Client]bool{client: true}

	hub.sendToRoom(context.Background(), BroadcastMessage{RoomID: client.roomID, Data: []byte("new message")})

	if _, ok := hub.rooms[client.roomID]; ok {
		t.Fatal("slow client room entry was not removed")
	}
	<-client.send
	if _, ok := <-client.send; ok {
		t.Fatal("slow client send channel was not closed")
	}
}
