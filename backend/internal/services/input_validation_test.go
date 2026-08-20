package services

import (
	"errors"
	"testing"
)

func TestRegisterRejectsUsernameInvalidAfterTrim(t *testing.T) {
	service := NewAuthService(nil, "test-secret", 0)

	_, err := service.Register(RegisterInput{
		Username: "  a  ",
		Email:    "a@example.com",
		Password: "secret",
	})
	if !errors.Is(err, ErrInvalidRegisterInput) {
		t.Fatalf("Register() error = %v, want %v", err, ErrInvalidRegisterInput)
	}
}

func TestCreateRoomRejectsNameEmptyAfterTrim(t *testing.T) {
	service := NewRoomService(nil, nil)

	_, err := service.CreateRoom(1, CreateRoomInput{Name: "   "})
	if !errors.Is(err, ErrInvalidRoomInput) {
		t.Fatalf("CreateRoom() error = %v, want %v", err, ErrInvalidRoomInput)
	}
}
