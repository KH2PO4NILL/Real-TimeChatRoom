package services

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"chatroom/internal/models"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var ErrRoomNotFound = errors.New("room not found")
var ErrNotRoomMember = errors.New("user has not joined this room")
var ErrInvalidRoomInput = errors.New("invalid room input")

type RoomService struct {
	db    *gorm.DB
	redis *redis.Client
}

type CreateRoomInput struct {
	Name        string `json:"name" binding:"required,min=1,max=80"`
	Description string `json:"description" binding:"max=255"`
}

type RoomResponse struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedBy   uint      `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewRoomService(db *gorm.DB, redisClient *redis.Client) *RoomService {
	return &RoomService{db: db, redis: redisClient}
}

func (s *RoomService) CreateRoom(userID uint, input CreateRoomInput) (*RoomResponse, error) {
	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)
	if utf8.RuneCountInString(name) == 0 || utf8.RuneCountInString(name) > 80 || utf8.RuneCountInString(description) > 255 {
		return nil, ErrInvalidRoomInput
	}

	room := models.Room{
		Name:        name,
		Description: description,
		CreatedBy:   userID,
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&room).Error; err != nil {
			return err
		}
		member := models.RoomMember{RoomID: room.ID, UserID: userID}
		return tx.Create(&member).Error
	})
	if err != nil {
		return nil, err
	}

	res := roomToResponse(room)
	return &res, nil
}

func (s *RoomService) ListRooms() ([]RoomResponse, error) {
	var rooms []models.Room
	if err := s.db.Order("created_at DESC").Find(&rooms).Error; err != nil {
		return nil, err
	}

	responses := make([]RoomResponse, 0, len(rooms))
	for _, room := range rooms {
		responses = append(responses, roomToResponse(room))
	}
	return responses, nil
}

func (s *RoomService) GetRoom(roomID uint) (*RoomResponse, error) {
	room, err := s.findRoom(roomID)
	if err != nil {
		return nil, err
	}
	res := roomToResponse(*room)
	return &res, nil
}

func (s *RoomService) JoinRoom(roomID, userID uint) error {
	if _, err := s.findRoom(roomID); err != nil {
		return err
	}

	member := models.RoomMember{RoomID: roomID, UserID: userID}
	return s.db.FirstOrCreate(&member, models.RoomMember{RoomID: roomID, UserID: userID}).Error
}

func (s *RoomService) IsMember(roomID, userID uint) (bool, error) {
	var count int64
	if err := s.db.Model(&models.RoomMember{}).
		Where("room_id = ? AND user_id = ?", roomID, userID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *RoomService) RequireMember(roomID, userID uint) error {
	if _, err := s.findRoom(roomID); err != nil {
		return err
	}

	ok, err := s.IsMember(roomID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotRoomMember
	}
	return nil
}

func (s *RoomService) OnlineUsers(ctx context.Context, roomID, requesterID uint) ([]UserResponse, error) {
	if err := s.RequireMember(roomID, requesterID); err != nil {
		return nil, err
	}

	ids, err := s.redis.SMembers(ctx, roomOnlineUsersKey(roomID)).Result()
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []UserResponse{}, nil
	}

	userIDs := make([]uint, 0, len(ids))
	for _, id := range ids {
		parsed, err := strconv.ParseUint(id, 10, 64)
		if err == nil {
			userIDs = append(userIDs, uint(parsed))
		}
	}
	if len(userIDs) == 0 {
		return []UserResponse{}, nil
	}

	var users []models.User
	if err := s.db.Where("id IN ?", userIDs).Find(&users).Error; err != nil {
		return nil, err
	}

	responses := make([]UserResponse, 0, len(users))
	for _, user := range users {
		responses = append(responses, userToResponse(user))
	}
	return responses, nil
}

func (s *RoomService) findRoom(roomID uint) (*models.Room, error) {
	var room models.Room
	if err := s.db.First(&room, roomID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRoomNotFound
		}
		return nil, err
	}
	return &room, nil
}

func roomToResponse(room models.Room) RoomResponse {
	return RoomResponse{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		CreatedBy:   room.CreatedBy,
		CreatedAt:   room.CreatedAt,
		UpdatedAt:   room.UpdatedAt,
	}
}

func roomOnlineUsersKey(roomID uint) string {
	return "chat:room:" + strconv.FormatUint(uint64(roomID), 10) + ":online_users"
}
