package v1

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

const sessionCookie = "session"

type userKey struct{}

type attempts struct {
	mu     sync.Mutex
	seen   map[string][]time.Time
	limit  int
	window time.Duration
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeCredentials(w, r)
	if !ok {
		return
	}

	session, err := h.useCase.Register(r.Context(), dto.CredentialsIn(request), h.authSettings())
	if err != nil {
		renderAuthError(w, r, err)

		return
	}

	h.setSessionCookie(w, session)

	render.JSON(w, dto.UserResponse{Email: session.User.Email}, http.StatusOK)
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeCredentials(w, r)
	if !ok {
		return
	}

	if !h.attempts.allow(request.Email) {
		render.JSON(w, dto.ErrorResponse{Error: domain.ErrTooManyAttempts.Error()}, http.StatusTooManyRequests)

		return
	}

	session, err := h.useCase.Login(r.Context(), dto.CredentialsIn(request), h.authSettings())
	if err != nil {
		h.attempts.fail(request.Email)
		renderAuthError(w, r, err)

		return
	}

	h.attempts.reset(request.Email)
	h.setSessionCookie(w, session)

	render.JSON(w, dto.UserResponse{Email: session.User.Email}, http.StatusOK)
}

func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if err := h.useCase.Logout(r.Context(), cookie.Value); err != nil {
			_ = render.Error(r.Context(), err, "v1.Logout")
		}
	}

	h.clearSessionCookie(w)

	w.WriteHeader(http.StatusOK)
}

func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFrom(r.Context())
	if !ok {
		render.JSON(w, dto.ErrorResponse{Error: domain.ErrUnauthorized.Error()}, http.StatusUnauthorized)

		return
	}

	render.JSON(w, dto.UserResponse{Email: user.Email}, http.StatusOK)
}

func (h *Handlers) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			render.JSON(w, dto.ErrorResponse{Error: domain.ErrUnauthorized.Error()}, http.StatusUnauthorized)

			return
		}

		user, err := h.useCase.UserBySession(r.Context(), cookie.Value)
		if err != nil {
			if !errors.Is(err, domain.ErrUnauthorized) {
				_ = render.Error(r.Context(), err, "v1.Authenticate")
			}

			h.clearSessionCookie(w)
			render.JSON(w, dto.ErrorResponse{Error: domain.ErrUnauthorized.Error()}, http.StatusUnauthorized)

			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	})
}

func UserFrom(ctx context.Context) (dto.UserOut, bool) {
	user, ok := ctx.Value(userKey{}).(dto.UserOut)

	return user, ok
}

func (h *Handlers) authSettings() dto.AuthSettingsIn {
	return dto.AuthSettingsIn{
		AllowedEmailDomains: h.auth.AllowedEmailDomains,
		MinPasswordLength:   h.auth.MinPasswordLength,
		SessionTTL:          h.auth.SessionTTL,
	}
}

func (h *Handlers) setSessionCookie(w http.ResponseWriter, session dto.SessionOut) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    session.Token,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   h.auth.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handlers) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.auth.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func decodeCredentials(w http.ResponseWriter, r *http.Request) (dto.CredentialsRequest, bool) {
	var request dto.CredentialsRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		render.JSON(w, dto.ErrorResponse{Error: "malformed json"}, http.StatusBadRequest)

		return dto.CredentialsRequest{}, false
	}

	return request, true
}

func renderAuthError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrEmailTaken),
		errors.Is(err, domain.ErrEmailDomainNotAllowed),
		errors.Is(err, domain.ErrPasswordTooShort):
		render.JSON(w, dto.ErrorResponse{Error: unwrapSentinel(err)}, http.StatusBadRequest)
	case errors.Is(err, domain.ErrInvalidCredentials):
		render.JSON(w, dto.ErrorResponse{Error: domain.ErrInvalidCredentials.Error()}, http.StatusUnauthorized)
	default:
		_ = render.Error(r.Context(), err, "v1.Auth")

		render.JSON(w, dto.ErrorResponse{Error: "auth failed"}, http.StatusInternalServerError)
	}
}

func unwrapSentinel(err error) string {
	for _, sentinel := range []error{domain.ErrEmailTaken, domain.ErrEmailDomainNotAllowed, domain.ErrPasswordTooShort} {
		if errors.Is(err, sentinel) {
			return sentinel.Error()
		}
	}

	return err.Error()
}

func newAttempts(limit int, window time.Duration) *attempts {
	return &attempts{seen: make(map[string][]time.Time), limit: limit, window: window}
}

func (a *attempts) allow(key string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	return len(a.recent(key)) < a.limit
}

func (a *attempts) fail(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.seen[key] = append(a.recent(key), time.Now())
}

func (a *attempts) reset(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	delete(a.seen, key)
}

func (a *attempts) recent(key string) []time.Time {
	kept := a.seen[key][:0]

	for _, at := range a.seen[key] {
		if time.Since(at) < a.window {
			kept = append(kept, at)
		}
	}

	a.seen[key] = kept

	return kept
}
