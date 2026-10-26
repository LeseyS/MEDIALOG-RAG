package config_test

import (
	"testing"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/httpserver"
)

func validConfig() config.Config {
	return config.Config{
		HTTPServer: httpserver.Config{
			ReadTimeout:  20 * time.Second,
			WriteTimeout: 90 * time.Second,
		},
		Embedder: config.Embedder{Dim: 1024},
		Search:   config.Search{CandidateLimit: 50, TopK: 5, RRFConstant: 60, TasksTopK: 10, TasksMinScore: 0.45, MaxQueryChars: 2000},
		LLM:      config.LLM{Enabled: false},
		Auth: config.Auth{
			MinPasswordLength:     10,
			SessionTTL:            168 * time.Hour,
			MaxLoginAttempts:      5,
			MaxLoginAttemptsPerIP: 30,
		},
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
				c.LLM = config.LLM{Enabled: true, Model: "some/model", APIKey: "key", Timeout: 60 * time.Second}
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
			name:    "query length limit is not positive",
			mutate:  func(c *config.Config) { c.Search.MaxQueryChars = 0 },
			wantErr: true,
		},
		{
			name:    "ip login limit is not positive",
			mutate:  func(c *config.Config) { c.Auth.MaxLoginAttemptsPerIP = 0 },
			wantErr: true,
		},
		{
			name:    "tasks top k is not positive",
			mutate:  func(c *config.Config) { c.Search.TasksTopK = 0 },
			wantErr: true,
		},
		{
			name:    "tasks top k exceeds candidate limit",
			mutate:  func(c *config.Config) { c.Search.TasksTopK = 51 },
			wantErr: true,
		},
		{
			name:    "tasks min score above one",
			mutate:  func(c *config.Config) { c.Search.TasksMinScore = 1.5 },
			wantErr: true,
		},
		{
			name:   "negative tasks min score is a valid cosine",
			mutate: func(c *config.Config) { c.Search.TasksMinScore = -0.2 },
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
		{
			name: "llm may answer longer than the server is willing to write",
			mutate: func(c *config.Config) {
				c.LLM = config.LLM{Enabled: true, Model: "some/model", APIKey: "key", Timeout: 120 * time.Second}
			},
			wantErr: true,
		},
		{
			name: "long llm timeout is fine when the server waits longer",
			mutate: func(c *config.Config) {
				c.LLM = config.LLM{Enabled: true, Model: "some/model", APIKey: "key", Timeout: 120 * time.Second}
				c.HTTPServer.WriteTimeout = 150 * time.Second
			},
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

func TestValidateRejectsWeakAuthSettings(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*config.Config)
	}{
		{name: "password limit below eight", mutate: func(c *config.Config) { c.Auth.MinPasswordLength = 6 }},
		{name: "session never expires", mutate: func(c *config.Config) { c.Auth.SessionTTL = 0 }},
		{name: "login attempts unlimited", mutate: func(c *config.Config) { c.Auth.MaxLoginAttempts = 0 }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			tt.mutate(&cfg)

			if err := cfg.Validate(); err == nil {
				t.Error("want an error, got none")
			}
		})
	}
}

func TestValidateRejectsEmptyCORSOrigin(t *testing.T) {
	cfg := validConfig()
	cfg.CORS.AllowedOrigins = []string{"http://localhost:3000", ""}

	if err := cfg.Validate(); err == nil {
		t.Error("want an error, got none")
	}
}
