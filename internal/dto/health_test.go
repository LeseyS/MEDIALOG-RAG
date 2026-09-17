package dto_test

import (
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func TestHealthStatusFollowsDependencies(t *testing.T) {
	tests := []struct {
		name string
		in   dto.HealthOut
		want string
	}{
		{
			name: "both alive",
			in:   dto.HealthOut{Postgres: true, Embedder: true},
			want: dto.StatusOK,
		},
		{
			name: "embedder is down but search still works",
			in:   dto.HealthOut{Postgres: true, EmbedderError: "connection refused"},
			want: dto.StatusDegraded,
		},
		{
			name: "postgres is down",
			in:   dto.HealthOut{Embedder: true, PostgresError: "connection refused"},
			want: dto.StatusDown,
		},
		{
			name: "everything is down",
			in:   dto.HealthOut{},
			want: dto.StatusDown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := dto.NewHealthResponse(tt.in)

			if got.Status != tt.want {
				t.Errorf("status = %q, want %q", got.Status, tt.want)
			}

			if got.Postgres.Error != tt.in.PostgresError {
				t.Errorf("postgres error = %q, want %q", got.Postgres.Error, tt.in.PostgresError)
			}

			if got.Embedder.Error != tt.in.EmbedderError {
				t.Errorf("embedder error = %q, want %q", got.Embedder.Error, tt.in.EmbedderError)
			}
		})
	}
}
