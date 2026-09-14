package config_test

import (
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/config"
)

func validConfig() config.Config {
	return config.Config{
		Embedder: config.Embedder{Dim: 1024},
		Search:   config.Search{CandidateLimit: 50, TopK: 5, RRFConstant: 60},
		LLM:      config.LLM{Enabled: false},
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*config.Config)
		wantErr bool
	}{
		{
			name:   "валидный конфиг с выключенной LLM",
			mutate: func(*config.Config) {},
		},
		{
			name: "валидный конфиг с включённой LLM",
			mutate: func(c *config.Config) {
				c.LLM = config.LLM{Enabled: true, Model: "some/model", APIKey: "key"}
			},
		},
		{
			name:    "нулевая размерность вектора",
			mutate:  func(c *config.Config) { c.Embedder.Dim = 0 },
			wantErr: true,
		},
		{
			name:    "top k больше числа кандидатов",
			mutate:  func(c *config.Config) { c.Search.TopK = 100 },
			wantErr: true,
		},
		{
			name:    "top k не положителен",
			mutate:  func(c *config.Config) { c.Search.TopK = 0 },
			wantErr: true,
		},
		{
			name: "LLM включена без модели",
			mutate: func(c *config.Config) {
				c.LLM = config.LLM{Enabled: true, APIKey: "key"}
			},
			wantErr: true,
		},
		{
			name: "LLM включена без ключа",
			mutate: func(c *config.Config) {
				c.LLM = config.LLM{Enabled: true, Model: "some/model"}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			tt.mutate(&cfg)

			err := cfg.Validate()
			if tt.wantErr && err == nil {
				t.Fatal("want error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("want no error, got %v", err)
			}
		})
	}
}
