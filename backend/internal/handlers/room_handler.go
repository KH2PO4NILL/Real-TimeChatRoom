package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"chatroom/internal/middleware"
	"chatroom/internal/services"

	"github.com/gin-gonic/gin"
)

type RoomHandler struct {
	roomSvc    *services.RoomService
	messageSvc *services.MessageService
}

func NewRoomHandler(roomSvc *services.RoomService, messageSvc *services.MessageService) *RoomHandler {
	return &RoomHandler{roomSvc: roomSvc, messageSvc: messageSvc}
}

func (h *RoomHandler) CreateRoom(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var input services.CreateRoomInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	room, err := h.roomSvc.CreateRoom(userID, input)
	if err != nil {
		if errors.Is(err, services.ErrInvalidRoomInput) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create room"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": room})
}

func (h *RoomHandler) ListRooms(c *gin.Context) {
	rooms, err := h.roomSvc.ListRooms()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list rooms"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rooms})
}

func (h *RoomHandler) GetRoom(c *gin.Context) {
	roomID, ok := parseUintParam(c, "roomID")
	if !ok {
		return
	}

	room, err := h.roomSvc.GetRoom(roomID)
	if err != nil {
		handleRoomError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": room})
}

func (h *RoomHandler) JoinRoom(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	roomID, ok := parseUintParam(c, "roomID")
	if !ok {
		return
	}

	if err := h.roomSvc.JoinRoom(roomID, userID); err != nil {
		handleRoomError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"joined": true}})
}

func (h *RoomHandler) History(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	roomID, ok := parseUintParam(c, "roomID")
	if !ok {
		return
	}

	limit := parseIntQuery(c, "limit", 50)
	beforeID := uint(parseIntQuery(c, "before_id", 0))

	messages, err := h.messageSvc.History(roomID, userID, limit, beforeID)
	if err != nil {
		handleRoomError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": messages})
}

func (h *RoomHandler) OnlineUsers(c *gin.Context) {
	userID, ok := middleware.CurrentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	roomID, ok := parseUintParam(c, "roomID")
	if !ok {
		return
	}

	users, err := h.roomSvc.OnlineUsers(c.Request.Context(), roomID, userID)
	if err != nil {
		handleRoomError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": users})
}

func parseUintParam(c *gin.Context, name string) (uint, bool) {
	parsed, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || parsed == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid " + name})
		return 0, false
	}
	return uint(parsed), true
}

func parseIntQuery(c *gin.Context, name string, fallback int) int {
	value := c.Query(name)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func handleRoomError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrRoomNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrNotRoomMember):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrEmptyMessage), errors.Is(err, services.ErrMessageTooLong):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "request failed"})
	}
}
