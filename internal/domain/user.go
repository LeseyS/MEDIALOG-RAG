package domain

import (
	"strings"
	"time"
)

const (
	MaxPasswordBytes = 72
	MaxEmailLength   = 254
)

type User struct {
	ID           int
	Email        string
	PasswordHash string
	Disabled     bool
	CreatedAt    time.Time
}

type Session struct {
	TokenHash string
	UserID    int
	ExpiresAt time.Time
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func ValidEmail(email string) bool {
	at := strings.LastIndex(email, "@")

	return at > 0 && at < len(email)-1 && len(email) <= MaxEmailLength && !strings.ContainsAny(email, " \t\r\n")
}
