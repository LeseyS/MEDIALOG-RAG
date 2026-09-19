package usecase_test

import (
	"context"
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

func TestHealthReportsBothDependencies(t *testing.T) {
	info := domain.EmbedderInfo{Model: "deepvk/USER-bge-m3", Device: "mps", Dimension: 1024}

	tests := []struct {
		name         string
		pingErr      error
		healthErr    error
		wantPostgres bool
		wantEmbedder bool
	}{
		{name: "both alive", wantPostgres: true, wantEmbedder: true},
		{name: "embedder is down", healthErr: errAdapter, wantPostgres: true},
		{name: "postgres is down", pingErr: errAdapter, wantEmbedder: true},
		{name: "everything is down", pingErr: errAdapter, healthErr: errAdapter},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.pingErr = tt.pingErr

			embedder := &fakeEmbedder{info: info, healthErr: tt.healthErr}

			got := usecase.New(fake, embedder, &fakeLLM{}, &fakePasswords{}).Health(context.Background())

			if got.Postgres != tt.wantPostgres {
				t.Errorf("postgres = %t, want %t", got.Postgres, tt.wantPostgres)
			}

			if got.Embedder != tt.wantEmbedder {
				t.Errorf("embedder = %t, want %t", got.Embedder, tt.wantEmbedder)
			}

			if tt.pingErr != nil && got.PostgresError == "" {
				t.Error("postgres error is empty, want the reason")
			}

			if tt.healthErr != nil && got.EmbedderError == "" {
				t.Error("embedder error is empty, want the reason")
			}

			if got.Model != info.Model || got.Dimension != info.Dimension {
				t.Errorf("model = %q / %d, want %q / %d", got.Model, got.Dimension, info.Model, info.Dimension)
			}
		})
	}
}
