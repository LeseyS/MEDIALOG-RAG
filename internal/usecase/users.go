package usecase

import (
	"context"
	"fmt"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) AddUser(ctx context.Context, email string) (dto.IssuedPasswordOut, error) {
	email = domain.NormalizeEmail(email)
	if !domain.ValidEmail(email) {
		return dto.IssuedPasswordOut{}, domain.ErrInvalidEmail
	}

	password, hash, err := uc.issuePassword()
	if err != nil {
		return dto.IssuedPasswordOut{}, err
	}

	if _, err := uc.postgres.CreateUser(ctx, email, hash); err != nil {
		return dto.IssuedPasswordOut{}, fmt.Errorf("postgres.CreateUser: %w", err)
	}

	return dto.IssuedPasswordOut{Email: email, Password: password}, nil
}

func (uc *UseCase) ResetPassword(ctx context.Context, email string) (dto.IssuedPasswordOut, error) {
	email = domain.NormalizeEmail(email)

	password, hash, err := uc.issuePassword()
	if err != nil {
		return dto.IssuedPasswordOut{}, err
	}

	err = uc.postgres.InTransaction(ctx, func(ctx context.Context) error {
		id, err := uc.postgres.SetUserPassword(ctx, email, hash)
		if err != nil {
			return fmt.Errorf("postgres.SetUserPassword: %w", err)
		}

		if err := uc.postgres.DeleteUserSessions(ctx, id); err != nil {
			return fmt.Errorf("postgres.DeleteUserSessions: %w", err)
		}

		return nil
	})
	if err != nil {
		return dto.IssuedPasswordOut{}, fmt.Errorf("postgres.InTransaction: %w", err)
	}

	return dto.IssuedPasswordOut{Email: email, Password: password}, nil
}

func (uc *UseCase) SetUserDisabled(ctx context.Context, email string, disabled bool) error {
	email = domain.NormalizeEmail(email)

	err := uc.postgres.InTransaction(ctx, func(ctx context.Context) error {
		id, err := uc.postgres.SetUserDisabled(ctx, email, disabled)
		if err != nil {
			return fmt.Errorf("postgres.SetUserDisabled: %w", err)
		}

		if !disabled {
			return nil
		}

		if err := uc.postgres.DeleteUserSessions(ctx, id); err != nil {
			return fmt.Errorf("postgres.DeleteUserSessions: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("postgres.InTransaction: %w", err)
	}

	return nil
}

func (uc *UseCase) ListUsers(ctx context.Context) ([]dto.UserOut, error) {
	users, err := uc.postgres.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres.ListUsers: %w", err)
	}

	out := make([]dto.UserOut, 0, len(users))
	for _, user := range users {
		out = append(out, dto.UserOut{ID: user.ID, Email: user.Email, Disabled: user.Disabled, CreatedAt: user.CreatedAt})
	}

	return out, nil
}

func (uc *UseCase) issuePassword() (string, string, error) {
	password, err := randomToken(issuedPasswordBytes)
	if err != nil {
		return "", "", err
	}

	hash, err := uc.passwords.Hash(password)
	if err != nil {
		return "", "", fmt.Errorf("passwords.Hash: %w", err)
	}

	return password, hash, nil
}
