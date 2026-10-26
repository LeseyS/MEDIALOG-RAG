package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

func TestAddUserIssuesAPassword(t *testing.T) {
	tests := []struct {
		name  string
		email string
		want  error
	}{
		{name: "valid email is normalized", email: "  Petrov@Clinic.RU "},
		{name: "not an email", email: "petrov", want: domain.ErrInvalidEmail},
		{name: "existing account", email: "ivanov@clinic.ru", want: domain.ErrEmailTaken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := fakeWithUser(false)

			issued, err := newAuthUseCase(fake, &fakePasswords{}).AddUser(context.Background(), tt.email)
			if tt.want != nil {
				if !errors.Is(err, tt.want) {
					t.Fatalf("error = %v, want %v", err, tt.want)
				}

				return
			}

			if err != nil {
				t.Fatalf("want success, got %v", err)
			}

			if issued.Email != "petrov@clinic.ru" || len(issued.Password) < 20 {
				t.Errorf("issued = %+v, want the normalized email and a long random password", issued)
			}

			if fake.users["petrov@clinic.ru"].PasswordHash != "hash:"+issued.Password {
				t.Error("stored hash does not belong to the issued password")
			}
		})
	}
}

func TestResetPasswordClosesSessions(t *testing.T) {
	fake := fakeWithUser(false)
	fake.sessions["old"] = domain.Session{TokenHash: "old", UserID: 1, ExpiresAt: time.Now().Add(time.Hour)}

	issued, err := newAuthUseCase(fake, &fakePasswords{}).ResetPassword(context.Background(), "IVANOV@clinic.ru")
	if err != nil {
		t.Fatalf("want success, got %v", err)
	}

	if fake.users["ivanov@clinic.ru"].PasswordHash != "hash:"+issued.Password {
		t.Error("password was not replaced")
	}

	if len(fake.sessions) != 0 {
		t.Error("sessions must be closed after a reset")
	}

	if _, err := newAuthUseCase(fake, &fakePasswords{}).ResetPassword(context.Background(), "nobody@clinic.ru"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown email: error = %v, want %v", err, domain.ErrNotFound)
	}
}

func TestSetUserDisabled(t *testing.T) {
	tests := []struct {
		name         string
		disabled     bool
		wantSessions int
	}{
		{name: "disabling closes sessions", disabled: true, wantSessions: 0},
		{name: "enabling keeps sessions", disabled: false, wantSessions: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := fakeWithUser(!tt.disabled)
			fake.sessions["live"] = domain.Session{TokenHash: "live", UserID: 1, ExpiresAt: time.Now().Add(time.Hour)}

			if err := newAuthUseCase(fake, &fakePasswords{}).SetUserDisabled(context.Background(), "ivanov@clinic.ru", tt.disabled); err != nil {
				t.Fatalf("want success, got %v", err)
			}

			if fake.users["ivanov@clinic.ru"].Disabled != tt.disabled {
				t.Errorf("disabled = %v, want %v", fake.users["ivanov@clinic.ru"].Disabled, tt.disabled)
			}

			if len(fake.sessions) != tt.wantSessions {
				t.Errorf("sessions = %d, want %d", len(fake.sessions), tt.wantSessions)
			}
		})
	}
}
