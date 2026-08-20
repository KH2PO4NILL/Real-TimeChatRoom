package handlers

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"chatroom/internal/services"
	chatws "chatroom/internal/websocket"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type WSHandler struct {
	authSvc        *services.AuthService
	roomSvc        *services.RoomService
	messageSvc     *services.MessageService
	hub            *chatws.Hub
	readBuffer     int
	writeBuffer    int
	allowedOrigins map[string]struct{}
}

func NewWSHandler(authSvc *services.AuthService, roomSvc *services.RoomService, messageSvc *services.MessageService, hub *chatws.Hub, readBuffer, writeBuffer int, allowedOrigins []string) *WSHandler {
	origins := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		if normalized := normalizeOrigin(origin); normalized != "" {
			origins[normalized] = struct{}{}
		}
	}

	return &WSHandler{
		authSvc:        authSvc,
		roomSvc:        roomSvc,
		messageSvc:     messageSvc,
		hub:            hub,
		readBuffer:     readBuffer,
		writeBuffer:    writeBuffer,
		allowedOrigins: origins,
	}
}

func (h *WSHandler) Connect(c *gin.Context) {
	roomID, err := strconv.ParseUint(c.Param("roomID"), 10, 64)
	if err != nil || roomID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid roomID"})
		return
	}

	token, err := websocketToken(c.Request)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	claims, err := h.authSvc.ParseToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
		return
	}

	if err := h.roomSvc.RequireMember(uint(roomID), claims.UserID); err != nil {
		handleRoomError(c, err)
		return
	}

	upgrader := websocket.Upgrader{
		ReadBufferSize:  h.readBuffer,
		WriteBufferSize: h.writeBuffer,
		Subprotocols:    []string{"access_token"},
		CheckOrigin:     h.checkOrigin,
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	client := chatws.NewClient(h.hub, conn, uint(roomID), claims.UserID, claims.Username, h.messageSvc)
	client.Start()
}

func websocketToken(r *http.Request) (string, error) {
	if token := bearerToken(r.Header.Get("Authorization")); token != "" {
		return token, nil
	}

	protocols := websocket.Subprotocols(r)
	for i := 0; i+1 < len(protocols); i++ {
		if strings.EqualFold(protocols[i], "access_token") && strings.TrimSpace(protocols[i+1]) != "" {
			return strings.TrimSpace(protocols[i+1]), nil
		}
	}

	return "", errors.New("websocket authorization is required")
}

func bearerToken(header string) string {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
}

func (h *WSHandler) checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}

	normalized := normalizeOrigin(origin)
	if _, ok := h.allowedOrigins[normalized]; ok {
		return true
	}

	parsed, err := url.Parse(normalized)
	return err == nil && parsed.Host != "" && strings.EqualFold(parsed.Host, r.Host)
}

func normalizeOrigin(origin string) string {
	return strings.TrimRight(strings.TrimSpace(origin), "/")
}
