package services

import (
	"errors"
	"strings"
	"time"

	"chatroom/internal/models"

	"gorm.io/gorm"
)

var ErrEmptyMessage = errors.New("message content cannot be empty")
var ErrMessageTooLong = errors.New("message content is too long")

type MessageService struct {
	db          *gorm.DB
	roomSvc     *RoomService
	maxContents int
}

type MessageResponse struct {
	ID        uint      `json:"id"`
	RoomID    uint      `json:"room_id"`
	UserID    uint      `json:"user_id"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func NewMessageService(db *gorm.DB, roomSvc *RoomService) *MessageService {
	return &MessageService{db: db, roomSvc: roomSvc, maxContents: 1000}
}

func (s *MessageService) SaveMessage(roomID, userID uint, content string) (*MessageResponse, error) {
	if err := s.roomSvc.RequireMember(roomID, userID); err != nil {
		return nil, err
	}

	content = strings.TrimSpace(content)
	if content == "" {
		return nil, ErrEmptyMessage
	}
	if len([]rune(content)) > s.maxContents {
		return nil, ErrMessageTooLong
	}

	message := models.Message{RoomID: roomID, UserID: userID, Content: content}
	if err := s.db.Create(&message).Error; err != nil {
		return nil, err
	}

	var saved models.Message
	if err := s.db.Preload("User").First(&saved, message.ID).Error; err != nil {
		return nil, err
	}

	res := messageToResponse(saved)
	return &res, nil
}

func (s *MessageService) History(roomID, userID uint, limit int, beforeID uint) ([]MessageResponse, error) {
	if err := s.roomSvc.RequireMember(roomID, userID); err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	query := s.db.Preload("User").Where("room_id = ?", roomID).Order("id DESC").Limit(limit)
	if beforeID > 0 {
		query = query.Where("id < ?", beforeID)
	}

	var messages []models.Message
	if err := query.Find(&messages).Error; err != nil {
		return nil, err
	}

	responses := make([]MessageResponse, 0, len(messages))
	for i := len(messages) - 1; i >= 0; i-- {
		responses = append(responses, messageToResponse(messages[i]))
	}
	return responses, nil
}

func messageToResponse(message models.Message) MessageResponse {
	return MessageResponse{
		ID:        message.ID,
		RoomID:    message.RoomID,
		UserID:    message.UserID,
		Username:  message.User.Username,
		Content:   message.Content,
		CreatedAt: message.CreatedAt,
	}
}
