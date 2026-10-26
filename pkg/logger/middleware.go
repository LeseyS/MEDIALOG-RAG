package logger

import (
	"context"
	"net/http"

	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/pkg/router"
)

type requestErrorKey struct{}

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error

		ww := router.WriterWrapper(w)
		next.ServeHTTP(ww, r.WithContext(context.WithValue(r.Context(), requestErrorKey{}, &err)))

		event := log.Info()
		if err != nil {
			event = log.Error().Err(err)
		}

		event.
			Int("code", ww.Code()).
			Str("method", r.Method+" "+router.ExtractPath(r.Context())).
			Send()
	})
}

func SetError(ctx context.Context, err error) {
	if target, ok := ctx.Value(requestErrorKey{}).(*error); ok {
		*target = err
	}
}
