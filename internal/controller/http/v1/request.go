package v1

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

const realIPHeader = "X-Real-IP"

type userKey struct{}

func decodeJSON(w http.ResponseWriter, r *http.Request, into any) bool {
	err := json.NewDecoder(r.Body).Decode(into)
	if err == nil {
		return true
	}

	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, "request body too large")

		return false
	}

	writeError(w, http.StatusBadRequest, "malformed json")

	return false
}

func pickTopK(requested, fallback, limit int) (int, bool) {
	if requested <= 0 {
		return fallback, true
	}

	return requested, requested <= limit
}

func withUser(ctx context.Context, user dto.UserOut) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}

func userFrom(r *http.Request) (dto.UserOut, bool) {
	user, ok := r.Context().Value(userKey{}).(dto.UserOut)

	return user, ok
}

func userID(r *http.Request) int {
	user, _ := userFrom(r)

	return user.ID
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}

	peer := net.ParseIP(host)
	if peer == nil || (!peer.IsLoopback() && !peer.IsPrivate()) {
		return host
	}

	if forwarded := net.ParseIP(r.Header.Get(realIPHeader)); forwarded != nil {
		return forwarded.String()
	}

	return host
}
