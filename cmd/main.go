package main

import (
	"context"

	"github.com/LeseyS/MEDIALOG-RAG/internal/app"
	"github.com/rs/zerolog/log"
)

func main() {
	ctx := context.Background()
	err := app.Run(ctx)
	if err != nil {
		log.Fatal().Err(err).Msg("app: error")
	}
}
