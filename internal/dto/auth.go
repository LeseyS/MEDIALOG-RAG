package dto

import "time"

type CredentialsIn struct {
	Email    string
	Password string
}

type AuthSettingsIn struct {
	MinPasswordLength int
	SessionTTL        time.Duration
}

type PasswordChangeIn struct {
	Email   string
	Current string
	Next    string
}

type IssuedPasswordOut struct {
	Email    string
	Password string
}

type UserListOut struct {
	Email     string
	Disabled  bool
	CreatedAt time.Time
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

type PasswordChangeRequest struct {
	Current string `json:"current_password"`
	Next    string `json:"new_password"`
}

type UserResponse struct {
	Email string `json:"email"`
}
