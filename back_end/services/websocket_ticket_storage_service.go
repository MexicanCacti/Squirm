package services

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"sync"
	"time"
)

var (
	ErrInvalidTicket = errors.New("invalid websocket ticket")
	ErrExpiredTicket = errors.New("expired websocket ticket")
)

type WebSocketTicket struct {
	UserID     int64
	ChatroomID int64
	ExpiresAt  time.Time
}

type WebSocketTicketStorage struct {
	mu      sync.Mutex
	tickets map[string]WebSocketTicket
}

func NewWebSocketTicketStorage() *WebSocketTicketStorage {
	return &WebSocketTicketStorage{tickets: make(map[string]WebSocketTicket)}
}

func (storage *WebSocketTicketStorage) GenerateTicket(userID int64, chatroomID int64) (string, error) {
	if userID <= 0 || chatroomID <= 0 {
		return "", errors.New("invalid user/chatroomID")
	}

	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	ticket := base64.RawURLEncoding.EncodeToString(randomBytes)

	storage.tickets[ticket] = WebSocketTicket{
		UserID:     userID,
		ChatroomID: chatroomID,
		ExpiresAt:  time.Now().Add(30 * time.Second),
	}

	return ticket, nil
}

// Note: register a lambda to periodically remove tickets?

func (storage *WebSocketTicketStorage) ConsumeTicket(ticket string, chatroomID int64) (int64, error) {
	storage.mu.Lock()
	defer storage.mu.Unlock()

	stored, exists := storage.tickets[ticket]

	if !exists {
		return 0, ErrInvalidTicket
	}

	delete(storage.tickets, ticket)

	if time.Now().After(stored.ExpiresAt) {
		return 0, ErrExpiredTicket
	}

	if stored.ChatroomID != chatroomID {
		return 0, ErrInvalidTicket
	}

	return stored.UserID, nil
}
