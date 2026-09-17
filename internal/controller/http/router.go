package http

import (
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
	"github.com/go-chi/chi/v5"

	"github.com/LeseyS/MEDIALOG-RAG/config"
	v1 "github.com/LeseyS/MEDIALOG-RAG/internal/controller/http/v1"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/logger"
)

func Router(r *chi.Mux, uc *usecase.UseCase, search config.Search, help config.Help) {
	handlers := v1.New(uc, search, help)

	r.Route("/api", func(r chi.Router) {
		r.Use(logger.Middleware)

		r.Route("/v1", func(r chi.Router) {
			r.Post("/search", handlers.SearchSections)
			r.Get("/images/{id}", handlers.ImageByID)
			r.Get("/health", handlers.Health)
		})
	})
}
