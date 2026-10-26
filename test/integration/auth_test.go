//go:build integration

package test

import (
	"context"
	"fmt"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/password"
	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

const probePhrase = "длинный пароль"

var liveAuthSettings = dto.AuthSettingsIn{
	MinPasswordLength: 10,
	SessionTTL:        time.Hour,
}

func uniqueEmail(name string) string {
	return fmt.Sprintf("%s+%d@clinic.ru", name, time.Now().UnixNano())
}

func (s *Suite) createUser(ctx context.Context, name string) domain.User {
	hash, err := password.New(4).Hash(probePhrase)
	s.Require().NoError(err)

	user, err := s.repo.CreateUser(ctx, uniqueEmail(name), hash)
	s.Require().NoError(err)

	return user
}

func (s *Suite) TestLoginOpensAndLogoutClosesASession() {
	s.inRolledBackTX(func(ctx context.Context) {
		user := s.createUser(ctx, "ivanov")

		session, err := s.useCase.Login(ctx, dto.CredentialsIn{Email: user.Email, Password: probePhrase}, liveAuthSettings)
		s.Require().NoError(err)
		s.NotEmpty(session.Token)

		current, err := s.useCase.UserBySession(ctx, session.Token)
		s.NoError(err)
		s.Equal(user.Email, current.Email)

		s.NoError(s.useCase.Logout(ctx, session.Token))

		_, err = s.useCase.UserBySession(ctx, session.Token)
		s.ErrorIs(err, domain.ErrUnauthorized)
	})
}

func (s *Suite) TestExpiredSessionDoesNotAuthenticate() {
	s.inRolledBackTX(func(ctx context.Context) {
		user := s.createUser(ctx, "expired")

		settings := liveAuthSettings
		settings.SessionTTL = -time.Minute

		session, err := s.useCase.Login(ctx, dto.CredentialsIn{Email: user.Email, Password: probePhrase}, settings)
		s.Require().NoError(err)

		_, err = s.useCase.UserBySession(ctx, session.Token)
		s.ErrorIs(err, domain.ErrUnauthorized)
	})
}

func (s *Suite) TestRuntimeRoleChangesOwnPasswordAndNothingElse() {
	s.inRolledBackTX(func(ctx context.Context) {
		user := s.createUser(ctx, "changer")

		old, err := s.useCase.Login(ctx, dto.CredentialsIn{Email: user.Email, Password: probePhrase}, liveAuthSettings)
		s.Require().NoError(err)

		fresh, err := s.useCase.ChangePassword(ctx, dto.PasswordChangeIn{
			Email:   user.Email,
			Current: probePhrase,
			Next:    "новый длинный пароль",
		}, liveAuthSettings)
		s.Require().NoError(err)

		_, err = s.useCase.UserBySession(ctx, old.Token)
		s.ErrorIs(err, domain.ErrUnauthorized, "старые сессии закрываются при смене пароля")

		_, err = s.useCase.UserBySession(ctx, fresh.Token)
		s.NoError(err)

		_, err = s.useCase.Login(ctx, dto.CredentialsIn{Email: user.Email, Password: "новый длинный пароль"}, liveAuthSettings)
		s.NoError(err)
	})

	s.inRolledBackTX(func(ctx context.Context) {
		user := s.createUser(ctx, "blocked")

		_, err := transaction.TryExtractTX(ctx).Exec(ctx, `update users set disabled_at = now() where id = $1`, user.ID)
		s.Error(err)
		s.Contains(err.Error(), "permission denied", "отключать учётки может только администратор под ролью prep")
	})
}
