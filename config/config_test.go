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
			name:   "valid config with llm disabled",
			mutate: func(*config.Config) {},
		},
		{
			name: "valid config with llm enabled",
			mutate: func(c *config.Config) {
				c.LLM = config.LLM{Enabled: true, Model: "some/model", APIKey: "key"}
			},
		},
		{
			name:    "zero embedding dimension",
			mutate:  func(c *config.Config) { c.Embedder.Dim = 0 },
			wantErr: true,
		},
		{
			name:    "top k exceeds candidate limit",
			mutate:  func(c *config.Config) { c.Search.TopK = 100 },
			wantErr: true,
		},
		{
			name:    "top k is not positive",
			mutate:  func(c *config.Config) { c.Search.TopK = 0 },
			wantErr: true,
		},
		{
			name: "llm enabled without model",
			mutate: func(c *config.Config) {
				c.LLM = config.LLM{Enabled: true, APIKey: "key"}
			},
			wantErr: true,
		},
		{
			name: "llm enabled without api key",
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
