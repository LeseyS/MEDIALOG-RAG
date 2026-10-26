package v1

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

const sessionCookie = "session"

type userKey struct{}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var request dto.CredentialsRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	emailKey := "email:" + domain.NormalizeEmail(request.Email)

	if !h.loginsByIP.take("ip:"+clientIP(r)) || !h.loginsByEmail.take(emailKey) {
		renderTooManyAttempts(w)

		return
	}

	session, err := h.useCase.Login(r.Context(), dto.CredentialsIn(request), h.authSettings())
	if err != nil {
		renderAuthError(w, r, err)

		return
	}

	h.loginsByEmail.forget(emailKey)
	h.setSessionCookie(w, session)

	render.JSON(w, dto.UserResponse{Email: session.User.Email}, http.StatusOK)
}

func (h *Handlers) ChangePassword(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFrom(r.Context())
	if !ok {
		render.JSON(w, dto.ErrorResponse{Error: domain.ErrUnauthorized.Error()}, http.StatusUnauthorized)

		return
	}

	var request dto.PasswordChangeRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	key := "user:" + strconv.Itoa(user.ID)

	if !h.loginsByEmail.take(key) {
		renderTooManyAttempts(w)

		return
	}

	session, err := h.useCase.ChangePassword(r.Context(), dto.PasswordChangeIn{
		Email:   user.Email,
		Current: request.Current,
		Next:    request.Next,
	}, h.authSettings())
	if err != nil {
		renderAuthError(w, r, err)

		return
	}

	h.loginsByEmail.forget(key)
	h.setSessionCookie(w, session)

	w.WriteHeader(http.StatusNoContent)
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
		MinPasswordLength: h.auth.MinPasswordLength,
		SessionTTL:        h.auth.SessionTTL,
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

func renderTooManyAttempts(w http.ResponseWriter) {
	render.JSON(w, dto.ErrorResponse{Error: domain.ErrTooManyAttempts.Error()}, http.StatusTooManyRequests)
}

func renderAuthError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrPasswordTooShort):
		render.JSON(w, dto.ErrorResponse{Error: domain.ErrPasswordTooShort.Error()}, http.StatusBadRequest)
	case errors.Is(err, domain.ErrPasswordTooLong):
		render.JSON(w, dto.ErrorResponse{Error: domain.ErrPasswordTooLong.Error()}, http.StatusBadRequest)
	case errors.Is(err, domain.ErrInvalidCredentials):
		render.JSON(w, dto.ErrorResponse{Error: domain.ErrInvalidCredentials.Error()}, http.StatusUnauthorized)
	default:
		_ = render.Error(r.Context(), err, "v1.Auth")

		render.JSON(w, dto.ErrorResponse{Error: "auth failed"}, http.StatusInternalServerError)
	}
}
