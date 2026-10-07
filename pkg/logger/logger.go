package logger

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type Config struct {
	Level         string `default:"info"       envconfig:"LOGGER_LEVEL"`
	PrettyConsole bool   `default:"false"      envconfig:"LOGGER_PRETTY_CONSOLE"`
	LokiURL       string `                     envconfig:"LOGGER_LOKI_URL"`
	LokiLabels    string `default:"app=rag-ai" envconfig:"LOGGER_LOKI_LABELS"`
}

func Init(ctx context.Context, c Config) (func(), error) {
	zerolog.TimeFieldFormat = time.RFC3339
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	if level, err := zerolog.ParseLevel(c.Level); err == nil && level != zerolog.NoLevel {
		zerolog.SetGlobalLevel(level)
	}

	var console io.Writer = os.Stderr
	if c.PrettyConsole {
		console = zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: "15:04:05"}
	}

	writers := []io.Writer{console}
	stop := func() {}

	if c.LokiURL != "" {
		loki, err := NewLokiWriter(ctx, c.LokiURL, c.LokiLabels)
		if err != nil {
			return nil, fmt.Errorf("loki writer: %w", err)
		}

		writers = append(writers, loki)
		stop = loki.Close
	}

	log.Logger = zerolog.New(zerolog.MultiLevelWriter(writers...)).With().Timestamp().Logger()

	log.Info().Bool("loki", c.LokiURL != "").Msg("logger initialized")

	return stop, nil
}
