package dto

import "time"

type CredentialsIn struct {
	Email    string
	Password string
}

type AuthSettingsIn struct {
	AllowedEmailDomains []string
	MinPasswordLength   int
	SessionTTL          time.Duration
}

type UserOut struct {
	ID    int
	Email string
}

type SessionOut struct {
	Token     string
	ExpiresAt time.Time
	User      UserOut
}

type CredentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserResponse struct {
	Email string `json:"email"`
}
