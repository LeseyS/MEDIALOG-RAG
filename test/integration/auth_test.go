//go:build integration

package test

import (
	"context"
	"fmt"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

var liveAuthSettings = dto.AuthSettingsIn{
	MinPasswordLength: 10,
	SessionTTL:        time.Hour,
}

func uniqueEmail(name string) string {
	return fmt.Sprintf("%s+%d@clinic.ru", name, time.Now().UnixNano())
}

func (s *Suite) TestRegisteredUserCanOpenAndCloseASession() {
	s.inRolledBackTX(func(ctx context.Context) {
		session, err := s.useCase.Register(ctx,
			dto.CredentialsIn{Email: uniqueEmail("ivanov"), Password: "длинный пароль"}, liveAuthSettings)
		s.NoError(err)
		s.NotEmpty(session.Token)

		user, err := s.useCase.UserBySession(ctx, session.Token)
		s.NoError(err)
		s.Equal(session.User.Email, user.Email)
		s.Positive(user.ID)

		s.NoError(s.useCase.Logout(ctx, session.Token))

		_, err = s.useCase.UserBySession(ctx, session.Token)
		s.ErrorIs(err, domain.ErrUnauthorized)
	})
}

func (s *Suite) TestSecondRegistrationWithTheSameEmailIsRejected() {
	s.inRolledBackTX(func(ctx context.Context) {
		credentials := dto.CredentialsIn{Email: uniqueEmail("petrov"), Password: "длинный пароль"}

		_, err := s.useCase.Register(ctx, credentials, liveAuthSettings)
		s.NoError(err)

		_, err = s.useCase.Register(ctx, credentials, liveAuthSettings)
		s.ErrorIs(err, domain.ErrEmailTaken)
	})
}

func (s *Suite) TestPasswordIsNotStoredInPlainText() {
	s.inRolledBackTX(func(ctx context.Context) {
		email := uniqueEmail("sidorov")

		_, err := s.useCase.Register(ctx,
			dto.CredentialsIn{Email: email, Password: "длинный пароль"}, liveAuthSettings)
		s.NoError(err)

		user, err := s.repo.UserByEmail(ctx, email)
		s.NoError(err)
		s.NotEqual("длинный пароль", user.PasswordHash)
		s.True(len(user.PasswordHash) > 50, "хеш bcrypt длиннее полусотни символов")
	})
}

func (s *Suite) TestExpiredSessionDoesNotAuthenticate() {
	s.inRolledBackTX(func(ctx context.Context) {
		settings := liveAuthSettings
		settings.SessionTTL = -time.Minute

		session, err := s.useCase.Register(ctx,
			dto.CredentialsIn{Email: uniqueEmail("expired"), Password: "длинный пароль"}, settings)
		s.NoError(err)

		_, err = s.useCase.UserBySession(ctx, session.Token)
		s.ErrorIs(err, domain.ErrUnauthorized)
	})
}

func (s *Suite) TestHistoryShowsOnlyOwnQuestions() {
	s.inRolledBackTX(func(ctx context.Context) {
		first, err := s.useCase.Register(ctx,
			dto.CredentialsIn{Email: uniqueEmail("first"), Password: "длинный пароль"}, liveAuthSettings)
		s.NoError(err)

		second, err := s.useCase.Register(ctx,
			dto.CredentialsIn{Email: uniqueEmail("second"), Password: "длинный пароль"}, liveAuthSettings)
		s.NoError(err)

		for _, entry := range []domain.QueryLog{
			{Kind: domain.QueryKindAnswer, Query: "вопрос первого", UserID: first.User.ID, Answer: "ответ"},
			{Kind: domain.QueryKindAnswer, Query: "второй вопрос первого", UserID: first.User.ID},
			{Kind: domain.QueryKindAnswer, Query: "вопрос второго", UserID: second.User.ID},
			{Kind: domain.QueryKindSearch, Query: "поиск первого", UserID: first.User.ID},
		} {
			_, err := s.repo.SaveQuery(ctx, entry)
			s.NoError(err)
		}

		items, err := s.useCase.History(ctx, first.User.ID, 50)
		s.NoError(err)
		s.Len(items, 2, "только вопросы к ассистенту и только свои")
		s.Equal("второй вопрос первого", items[0].Query, "новые сверху")
		s.Equal("ответ", items[1].Answer)

		entry, err := s.useCase.HistoryEntry(ctx, items[1].QueryID, first.User.ID)
		s.NoError(err)
		s.Equal("вопрос первого", entry.Query)

		_, err = s.useCase.HistoryEntry(ctx, items[1].QueryID, second.User.ID)
		s.ErrorIs(err, domain.ErrNotFound, "чужой вопрос не отдаётся")
	})
}
