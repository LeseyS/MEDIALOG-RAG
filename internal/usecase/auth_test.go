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

const ivanovPhrase = "длинный пароль"

var authSettings = dto.AuthSettingsIn{
	MinPasswordLength: 10,
	SessionTTL:        time.Hour,
}

func newAuthUseCase(fake *fakePostgres, passwords *fakePasswords) *usecase.UseCase {
	return usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, passwords)
}

func fakeWithUser(disabled bool) *fakePostgres {
	fake := newFake()
	fake.users["ivanov@clinic.ru"] = domain.User{
		ID:           1,
		Email:        "ivanov@clinic.ru",
		PasswordHash: "hash:" + ivanovPhrase,
		Disabled:     disabled,
	}

	return fake
}

func TestLoginOpensASessionForTheNormalizedEmail(t *testing.T) {
	fake := fakeWithUser(false)

	session, err := newAuthUseCase(fake, &fakePasswords{}).Login(context.Background(),
		dto.CredentialsIn{Email: "  Ivanov@Clinic.RU ", Password: ivanovPhrase}, authSettings)
	if err != nil {
		t.Fatalf("want a session, got %v", err)
	}

	if session.User.Email != "ivanov@clinic.ru" || session.Token == "" {
		t.Errorf("session = %+v, want a token for the normalized email", session)
	}

	if len(fake.sessions) != 1 {
		t.Errorf("stored %d sessions, want 1", len(fake.sessions))
	}
}

func TestLoginHidesWhetherTheEmailExists(t *testing.T) {
	tests := []struct {
		name       string
		in         dto.CredentialsIn
		wantAbsent int
	}{
		{name: "wrong password", in: dto.CredentialsIn{Email: "ivanov@clinic.ru", Password: "другой пароль"}},
		{name: "unknown email", in: dto.CredentialsIn{Email: "petrov@clinic.ru", Password: ivanovPhrase}, wantAbsent: 1},
		{name: "not an email", in: dto.CredentialsIn{Email: "ivanov", Password: ivanovPhrase}, wantAbsent: 1},
		{name: "password above the bcrypt limit", in: dto.CredentialsIn{Email: "ivanov@clinic.ru", Password: strings.Repeat("x", 73)}, wantAbsent: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			passwords := &fakePasswords{}

			_, err := newAuthUseCase(fakeWithUser(false), passwords).Login(context.Background(), tt.in, authSettings)
			if !errors.Is(err, domain.ErrInvalidCredentials) {
				t.Errorf("error = %v, want the same error for every case", err)
			}

			if passwords.absent != tt.wantAbsent {
				t.Errorf("absent comparisons = %d, want %d so the timing does not tell the cases apart", passwords.absent, tt.wantAbsent)
			}
		})
	}
}

func TestLoginRefusesDisabledUser(t *testing.T) {
	_, err := newAuthUseCase(fakeWithUser(true), &fakePasswords{}).Login(context.Background(),
		dto.CredentialsIn{Email: "ivanov@clinic.ru", Password: ivanovPhrase}, authSettings)

	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("error = %v, want %v", err, domain.ErrInvalidCredentials)
	}
}

func TestSessionLifecycle(t *testing.T) {
	uc := newAuthUseCase(fakeWithUser(false), &fakePasswords{})

	session, err := uc.Login(context.Background(), dto.CredentialsIn{Email: "ivanov@clinic.ru", Password: ivanovPhrase}, authSettings)
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	user, err := uc.UserBySession(context.Background(), session.Token)
	if err != nil || user.Email != "ivanov@clinic.ru" {
		t.Fatalf("user = %+v, err = %v, want the session to work", user, err)
	}

	if err := uc.Logout(context.Background(), session.Token); err != nil {
		t.Fatalf("logout: %v", err)
	}

	if _, err := uc.UserBySession(context.Background(), session.Token); !errors.Is(err, domain.ErrUnauthorized) {
		t.Errorf("error after logout = %v, want %v", err, domain.ErrUnauthorized)
	}
}

func TestSessionRejectsUnknownAndEmptyTokens(t *testing.T) {
	uc := newAuthUseCase(newFake(), &fakePasswords{})

	for _, token := range []string{"", "no-such-token"} {
		if _, err := uc.UserBySession(context.Background(), token); !errors.Is(err, domain.ErrUnauthorized) {
			t.Errorf("token %q: error = %v, want %v", token, err, domain.ErrUnauthorized)
		}
	}
}

func TestChangePassword(t *testing.T) {
	tests := []struct {
		name    string
		current string
		next    string
		want    error
	}{
		{name: "wrong current password", current: "другой пароль", next: "новый длинный пароль", want: domain.ErrInvalidCredentials},
		{name: "new password too short", current: ivanovPhrase, next: "короткий", want: domain.ErrPasswordTooShort},
		{name: "new password above the bcrypt limit", current: ivanovPhrase, next: strings.Repeat("x", 73), want: domain.ErrPasswordTooLong},
		{name: "valid change", current: ivanovPhrase, next: "новый длинный пароль"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := fakeWithUser(false)
			fake.sessions["old"] = domain.Session{TokenHash: "old", UserID: 1, ExpiresAt: time.Now().Add(time.Hour)}

			session, err := newAuthUseCase(fake, &fakePasswords{}).ChangePassword(context.Background(),
				dto.PasswordChangeIn{Email: "ivanov@clinic.ru", Current: tt.current, Next: tt.next}, authSettings)

			if tt.want != nil {
				if !errors.Is(err, tt.want) {
					t.Fatalf("error = %v, want %v", err, tt.want)
				}

				if fake.users["ivanov@clinic.ru"].PasswordHash != "hash:"+ivanovPhrase {
					t.Error("password must stay unchanged on error")
				}

				return
			}

			if err != nil {
				t.Fatalf("want success, got %v", err)
			}

			if fake.users["ivanov@clinic.ru"].PasswordHash != "hash:"+tt.next {
				t.Error("password hash was not replaced")
			}

			if _, ok := fake.sessions["old"]; ok {
				t.Error("old sessions must be closed after a password change")
			}

			if session.Token == "" || len(fake.sessions) != 1 {
				t.Errorf("want exactly one fresh session, got %d", len(fake.sessions))
			}
		})
	}
}
