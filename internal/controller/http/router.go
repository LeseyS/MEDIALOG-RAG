package http

import (
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/config"
	v1 "github.com/LeseyS/MEDIALOG-RAG/internal/controller/http/v1"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/logger"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/metrics"
)

func Router(r *chi.Mux, uc *usecase.UseCase, cfg config.Config, m *metrics.HTTPServer) {
	handlers := v1.New(uc, cfg)

	r.Route("/api", func(r chi.Router) {
		r.Use(logger.Middleware)
		r.Use(metrics.NewMiddleware(m))

		if len(cfg.CORS.AllowedOrigins) > 0 {
			r.Use(crossOrigin(cfg.CORS))
		}

		r.Route("/v1", func(r chi.Router) {
			r.Get("/health", handlers.Health)

			r.Post("/auth/register", handlers.Register)
			r.Post("/auth/login", handlers.Login)
			r.Post("/auth/logout", handlers.Logout)

			r.Group(func(r chi.Router) {
				r.Use(handlers.Authenticate)

				r.Get("/auth/me", handlers.Me)
				r.Post("/search", handlers.SearchSections)
				r.Post("/answer", handlers.Answer)
				r.Post("/tasks/search", handlers.SearchTasks)
				r.Post("/feedback", handlers.Feedback)
				r.Get("/images/{id}", handlers.ImageByID)
				r.Get("/help/*", handlers.HelpPage)
				r.Get("/history", handlers.History)
				r.Get("/history/{id}", handlers.HistoryEntry)
			})
		})
	})
}

func crossOrigin(cfg config.CORS) func(http.Handler) http.Handler {
	if slices.Contains(cfg.AllowedOrigins, "*") {
		log.Warn().Msg("controller: cors allows any origin")
	}

	return cors.Handler(cors.Options{
		AllowedOrigins:   cfg.AllowedOrigins,
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodOptions},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	})
}
