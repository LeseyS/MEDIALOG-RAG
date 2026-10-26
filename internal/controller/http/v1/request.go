package v1

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

const realIPHeader = "X-Real-IP"

func decodeJSON(w http.ResponseWriter, r *http.Request, into any) bool {
	err := json.NewDecoder(r.Body).Decode(into)
	if err == nil {
		return true
	}

	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		render.JSON(w, dto.ErrorResponse{Error: "request body too large"}, http.StatusRequestEntityTooLarge)

		return false
	}

	render.JSON(w, dto.ErrorResponse{Error: "malformed json"}, http.StatusBadRequest)

	return false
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
