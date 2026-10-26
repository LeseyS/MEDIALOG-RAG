package v1

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/logger"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

const sessionCookie = "session"

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var request dto.CredentialsRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	account := "email:" + domain.NormalizeEmail(request.Email)

	if !h.ipAttempts.take(clientIP(r)) || !h.accountAttempts.take(account) {
		renderError(w, r, domain.ErrTooManyAttempts)

		return
	}

	session, err := h.useCase.Login(r.Context(), dto.CredentialsIn(request), h.authSettings())
	if err != nil {
		renderError(w, r, err)

		return
	}

	h.accountAttempts.forget(account)
	h.setSessionCookie(w, session.Token, session.ExpiresAt)

	render.JSON(w, dto.UserResponse{Email: session.User.Email}, http.StatusOK)
}

func (h *Handlers) ChangePassword(w http.ResponseWriter, r *http.Request) {
	user, ok := userFrom(r)
	if !ok {
		renderError(w, r, domain.ErrUnauthorized)

		return
	}

	var request dto.PasswordChangeRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	account := "user:" + strconv.Itoa(user.ID)

	if !h.accountAttempts.take(account) {
		renderError(w, r, domain.ErrTooManyAttempts)

		return
	}

	session, err := h.useCase.ChangePassword(r.Context(), dto.PasswordChangeIn{
		Email:   user.Email,
		Current: request.Current,
		Next:    request.Next,
	}, h.authSettings())
	if err != nil {
		renderError(w, r, err)

		return
	}

	h.accountAttempts.forget(account)
	h.setSessionCookie(w, session.Token, session.ExpiresAt)

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if err := h.useCase.Logout(r.Context(), cookie.Value); err != nil {
			logger.SetError(r.Context(), err)
		}
	}

	h.clearSessionCookie(w)

	w.WriteHeader(http.StatusOK)
}

func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := userFrom(r)
	if !ok {
		renderError(w, r, domain.ErrUnauthorized)

		return
	}

	render.JSON(w, dto.UserResponse{Email: user.Email}, http.StatusOK)
}

func (h *Handlers) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			renderError(w, r, domain.ErrUnauthorized)

			return
		}

		user, err := h.useCase.UserBySession(r.Context(), cookie.Value)
		if err != nil {
			if errors.Is(err, domain.ErrUnauthorized) {
				h.clearSessionCookie(w)
			}

			renderError(w, r, err)

			return
		}

		next.ServeHTTP(w, r.WithContext(withUser(r.Context(), user)))
	})
}

func (h *Handlers) authSettings() dto.AuthSettingsIn {
	return dto.AuthSettingsIn{
		MinPasswordLength: h.auth.MinPasswordLength,
		SessionTTL:        h.auth.SessionTTL,
	}
}

func (h *Handlers) setSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   h.auth.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handlers) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.auth.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}
