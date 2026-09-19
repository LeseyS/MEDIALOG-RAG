package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

const sessionTokenBytes = 32

func (uc *UseCase) Register(ctx context.Context, in dto.CredentialsIn, settings dto.AuthSettingsIn) (dto.SessionOut, error) {
	email := normalizeEmail(in.Email)

	if err := validateEmail(email, settings.AllowedEmailDomains); err != nil {
		return dto.SessionOut{}, err
	}

	if len([]rune(in.Password)) < settings.MinPasswordLength {
		return dto.SessionOut{}, domain.ErrPasswordTooShort
	}

	hash, err := uc.passwords.Hash(in.Password)
	if err != nil {
		return dto.SessionOut{}, fmt.Errorf("passwords.Hash: %w", err)
	}

	user, err := uc.postgres.CreateUser(ctx, email, hash)
	if err != nil {
		return dto.SessionOut{}, fmt.Errorf("postgres.CreateUser: %w", err)
	}

	return uc.startSession(ctx, user, settings.SessionTTL)
}

func (uc *UseCase) Login(ctx context.Context, in dto.CredentialsIn, settings dto.AuthSettingsIn) (dto.SessionOut, error) {
	user, err := uc.postgres.UserByEmail(ctx, normalizeEmail(in.Email))
	if err != nil {
		return dto.SessionOut{}, domain.ErrInvalidCredentials
	}

	if user.Disabled {
		return dto.SessionOut{}, domain.ErrInvalidCredentials
	}

	if err := uc.passwords.Compare(user.PasswordHash, in.Password); err != nil {
		return dto.SessionOut{}, domain.ErrInvalidCredentials
	}

	return uc.startSession(ctx, user, settings.SessionTTL)
}

func (uc *UseCase) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}

	if err := uc.postgres.DeleteSession(ctx, hashToken(token)); err != nil {
		return fmt.Errorf("postgres.DeleteSession: %w", err)
	}

	return nil
}

func (uc *UseCase) UserBySession(ctx context.Context, token string) (dto.UserOut, error) {
	if token == "" {
		return dto.UserOut{}, domain.ErrUnauthorized
	}

	user, err := uc.postgres.UserBySession(ctx, hashToken(token))
	if err != nil {
		if errors.Is(err, domain.ErrUnauthorized) {
			return dto.UserOut{}, domain.ErrUnauthorized
		}

		return dto.UserOut{}, fmt.Errorf("postgres.UserBySession: %w", err)
	}

	if user.Disabled {
		return dto.UserOut{}, domain.ErrUnauthorized
	}

	return dto.UserOut{ID: user.ID, Email: user.Email}, nil
}

func (uc *UseCase) startSession(ctx context.Context, user domain.User, ttl time.Duration) (dto.SessionOut, error) {
	token, err := newSessionToken()
	if err != nil {
		return dto.SessionOut{}, err
	}

	expires := time.Now().Add(ttl)

	session := domain.Session{
		TokenHash: hashToken(token),
		UserID:    user.ID,
		ExpiresAt: expires,
	}

	if err := uc.postgres.CreateSession(ctx, session); err != nil {
		return dto.SessionOut{}, fmt.Errorf("postgres.CreateSession: %w", err)
	}

	return dto.SessionOut{
		Token:     token,
		ExpiresAt: expires,
		User:      dto.UserOut{ID: user.ID, Email: user.Email},
	}, nil
}

func newSessionToken() (string, error) {
	raw := make([]byte, sessionTokenBytes)

	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("read random: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateEmail(email string, allowedDomains []string) error {
	at := strings.LastIndex(email, "@")
	if at <= 0 || at == len(email)-1 || strings.Contains(email, " ") {
		return domain.ErrInvalidCredentials
	}

	if len(allowedDomains) == 0 {
		return nil
	}

	if !slices.Contains(allowedDomains, email[at+1:]) {
		return domain.ErrEmailDomainNotAllowed
	}

	return nil
}
