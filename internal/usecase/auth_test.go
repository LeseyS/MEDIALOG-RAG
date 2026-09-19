package usecase_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

var authSettings = dto.AuthSettingsIn{
	AllowedEmailDomains: []string{"clinic.ru"},
	MinPasswordLength:   10,
	SessionTTL:          time.Hour,
}

func newAuthUseCase(fake *fakePostgres) *usecase.UseCase {
	return usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{})
}

func TestRegisterOpensASession(t *testing.T) {
	fake := newFake()

	got, err := newAuthUseCase(fake).Register(context.Background(),
		dto.CredentialsIn{Email: "  Ivanov@Clinic.RU ", Password: "длинный пароль"}, authSettings)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if got.User.Email != "ivanov@clinic.ru" {
		t.Errorf("email = %q, want it trimmed and lowercased", got.User.Email)
	}

	if got.Token == "" {
		t.Error("token is empty")
	}

	if got.ExpiresAt.Before(time.Now()) {
		t.Errorf("expires at %v, want a future moment", got.ExpiresAt)
	}

	stored := fake.users["ivanov@clinic.ru"]
	if stored.PasswordHash == "длинный пароль" || stored.PasswordHash == "" {
		t.Errorf("password hash = %q, want the password hashed", stored.PasswordHash)
	}

	if len(fake.sessions) != 1 {
		t.Fatalf("sessions = %d, want 1", len(fake.sessions))
	}

	for tokenHash := range fake.sessions {
		if strings.Contains(tokenHash, got.Token) {
			t.Error("the raw token is stored, want only its hash")
		}
	}
}

func TestRegisterRejectsBadInput(t *testing.T) {
	tests := []struct {
		name  string
		in    dto.CredentialsIn
		setup func(*fakePostgres)
		want  error
	}{
		{
			name: "short password",
			in:   dto.CredentialsIn{Email: "ivanov@clinic.ru", Password: "короткий"},
			want: domain.ErrPasswordTooShort,
		},
		{
			name: "foreign domain",
			in:   dto.CredentialsIn{Email: "ivanov@gmail.com", Password: "длинный пароль"},
			want: domain.ErrEmailDomainNotAllowed,
		},
		{
			name: "not an email",
			in:   dto.CredentialsIn{Email: "ivanov", Password: "длинный пароль"},
			want: domain.ErrInvalidCredentials,
		},
		{
			name:  "email already taken",
			in:    dto.CredentialsIn{Email: "ivanov@clinic.ru", Password: "длинный пароль"},
			setup: func(f *fakePostgres) { f.users["ivanov@clinic.ru"] = domain.User{ID: 1, Email: "ivanov@clinic.ru"} },
			want:  domain.ErrEmailTaken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()

			if tt.setup != nil {
				tt.setup(fake)
			}

			_, err := newAuthUseCase(fake).Register(context.Background(), tt.in, authSettings)
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestLoginHidesWhetherTheEmailExists(t *testing.T) {
	fake := newFake()

	if _, err := newAuthUseCase(fake).Register(context.Background(),
		dto.CredentialsIn{Email: "ivanov@clinic.ru", Password: "длинный пароль"}, authSettings); err != nil {
		t.Fatalf("register: %v", err)
	}

	tests := []struct {
		name string
		in   dto.CredentialsIn
	}{
		{name: "wrong password", in: dto.CredentialsIn{Email: "ivanov@clinic.ru", Password: "другой пароль"}},
		{name: "unknown email", in: dto.CredentialsIn{Email: "petrov@clinic.ru", Password: "длинный пароль"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newAuthUseCase(fake).Login(context.Background(), tt.in, authSettings)
			if !errors.Is(err, domain.ErrInvalidCredentials) {
				t.Errorf("error = %v, want the same error for both cases", err)
			}
		})
	}
}

func TestLoginRefusesDisabledUser(t *testing.T) {
	fake := newFake()
	fake.users["ivanov@clinic.ru"] = domain.User{
		ID:           1,
		Email:        "ivanov@clinic.ru",
		PasswordHash: "hash:длинный пароль",
		Disabled:     true,
	}

	_, err := newAuthUseCase(fake).Login(context.Background(),
		dto.CredentialsIn{Email: "ivanov@clinic.ru", Password: "длинный пароль"}, authSettings)

	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("error = %v, want %v", err, domain.ErrInvalidCredentials)
	}
}

func TestSessionLifecycle(t *testing.T) {
	fake := newFake()
	uc := newAuthUseCase(fake)

	session, err := uc.Register(context.Background(),
		dto.CredentialsIn{Email: "ivanov@clinic.ru", Password: "длинный пароль"}, authSettings)
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	user, err := uc.UserBySession(context.Background(), session.Token)
	if err != nil {
		t.Fatalf("want the session to work, got %v", err)
	}

	if user.Email != "ivanov@clinic.ru" {
		t.Errorf("email = %q", user.Email)
	}

	if err := uc.Logout(context.Background(), session.Token); err != nil {
		t.Fatalf("logout: %v", err)
	}

	if _, err := uc.UserBySession(context.Background(), session.Token); !errors.Is(err, domain.ErrUnauthorized) {
		t.Errorf("error after logout = %v, want %v", err, domain.ErrUnauthorized)
	}
}

func TestSessionRejectsUnknownAndEmptyTokens(t *testing.T) {
	uc := newAuthUseCase(newFake())

	for _, token := range []string{"", "no-such-token"} {
		if _, err := uc.UserBySession(context.Background(), token); !errors.Is(err, domain.ErrUnauthorized) {
			t.Errorf("token %q: error = %v, want %v", token, err, domain.ErrUnauthorized)
		}
	}
}

func TestRegisterWithoutDomainAllowlistAcceptsAnyEmail(t *testing.T) {
	settings := authSettings
	settings.AllowedEmailDomains = nil

	_, err := newAuthUseCase(newFake()).Register(context.Background(),
		dto.CredentialsIn{Email: "ivanov@gmail.com", Password: "длинный пароль"}, settings)
	if err != nil {
		t.Errorf("want any domain accepted, got %v", err)
	}
}
