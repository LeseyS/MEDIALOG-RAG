package domain

import "time"

type User struct {
	ID           int
	Email        string
	PasswordHash string
	Disabled     bool
}

type Session struct {
	TokenHash string
	UserID    int
	ExpiresAt time.Time
}

type HistoryEntry struct {
	QueryID   int
	Query     string
	Answer    string
	Degraded  bool
	Reason    string
	CreatedAt time.Time
}
