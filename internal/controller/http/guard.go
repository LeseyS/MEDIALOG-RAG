package http

import (
	"mime"
	"net/http"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/render"
)

const (
	maxBodyBytes = 64 << 10
	jsonType     = "application/json"
)

func guardWrites(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)

			return
		}

		if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			render.JSON(w, dto.ErrorResponse{Error: "cross-site request"}, http.StatusForbidden)

			return
		}

		if r.ContentLength != 0 {
			mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || mediaType != jsonType {
				render.JSON(w, dto.ErrorResponse{Error: "content type must be application/json"}, http.StatusUnsupportedMediaType)

				return
			}
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

		next.ServeHTTP(w, r)
	})
}
