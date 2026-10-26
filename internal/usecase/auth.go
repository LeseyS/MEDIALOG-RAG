package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

const (
	sessionTokenBytes   = 32
	issuedPasswordBytes = 18
)

func (uc *UseCase) Login(ctx context.Context, in dto.CredentialsIn, settings dto.AuthSettingsIn) (dto.SessionOut, error) {
	email := domain.NormalizeEmail(in.Email)

	if !domain.ValidEmail(email) || len(in.Password) > domain.MaxPasswordBytes {
		uc.passwords.CompareAbsent(in.Password)

		return dto.SessionOut{}, domain.ErrInvalidCredentials
	}

	user, err := uc.postgres.UserByEmail(ctx, email)
	if err != nil {
		uc.passwords.CompareAbsent(in.Password)

		if !errors.Is(err, domain.ErrNotFound) {
			return dto.SessionOut{}, fmt.Errorf("postgres.UserByEmail: %w", err)
		}

		return dto.SessionOut{}, domain.ErrInvalidCredentials
	}

	if err := uc.passwords.Compare(user.PasswordHash, in.Password); err != nil || user.Disabled {
		return dto.SessionOut{}, domain.ErrInvalidCredentials
	}

	return uc.startSession(ctx, user, settings.SessionTTL)
}

func (uc *UseCase) ChangePassword(ctx context.Context, in dto.PasswordChangeIn, settings dto.AuthSettingsIn) (dto.SessionOut, error) {
	user, err := uc.postgres.UserByEmail(ctx, domain.NormalizeEmail(in.Email))
	if err != nil {
		return dto.SessionOut{}, fmt.Errorf("postgres.UserByEmail: %w", err)
	}

	if len(in.Current) > domain.MaxPasswordBytes || uc.passwords.Compare(user.PasswordHash, in.Current) != nil {
		return dto.SessionOut{}, domain.ErrInvalidCredentials
	}

	if err := checkPassword(in.Next, settings.MinPasswordLength); err != nil {
		return dto.SessionOut{}, err
	}

	hash, err := uc.passwords.Hash(in.Next)
	if err != nil {
		return dto.SessionOut{}, fmt.Errorf("passwords.Hash: %w", err)
	}

	var session dto.SessionOut

	err = uc.postgres.InTransaction(ctx, func(ctx context.Context) error {
		if _, err := uc.postgres.SetUserPassword(ctx, user.Email, hash); err != nil {
			return fmt.Errorf("postgres.SetUserPassword: %w", err)
		}

		if err := uc.postgres.DeleteUserSessions(ctx, user.ID); err != nil {
			return fmt.Errorf("postgres.DeleteUserSessions: %w", err)
		}

		session, err = uc.startSession(ctx, user, settings.SessionTTL)

		return err
	})
	if err != nil {
		return dto.SessionOut{}, fmt.Errorf("postgres.InTransaction: %w", err)
	}

	return session, nil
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
	token, err := randomToken(sessionTokenBytes)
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

func checkPassword(password string, minLength int) error {
	if len([]rune(password)) < minLength {
		return domain.ErrPasswordTooShort
	}

	if len(password) > domain.MaxPasswordBytes {
		return domain.ErrPasswordTooLong
	}

	return nil
}

func randomToken(size int) (string, error) {
	raw := make([]byte, size)

	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("read random: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
