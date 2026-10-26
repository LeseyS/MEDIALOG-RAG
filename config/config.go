package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/pkg/httpserver"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/logger"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/postgres"
	"github.com/joho/godotenv"
)

type Config struct {
	Logger     logger.Config
	Postgres   postgres.Config
	HTTPServer httpserver.Config

	CORS     CORS
	Auth     Auth
	Embedder Embedder
	Search   Search
	LLM      LLM
	Help     Help
}

type CORS struct {
	AllowedOrigins []string `envconfig:"CORS_ALLOWED_ORIGINS"`
}

type Auth struct {
	MinPasswordLength     int           `default:"10"    envconfig:"AUTH_MIN_PASSWORD_LENGTH"`
	SessionTTL            time.Duration `default:"168h"  envconfig:"AUTH_SESSION_TTL"`
	CookieSecure          bool          `default:"false" envconfig:"AUTH_COOKIE_SECURE"`
	MaxLoginAttempts      int           `default:"5"     envconfig:"AUTH_MAX_LOGIN_ATTEMPTS"`
	MaxLoginAttemptsPerIP int           `default:"30"    envconfig:"AUTH_MAX_LOGIN_ATTEMPTS_PER_IP"`
	LoginWindow           time.Duration `default:"15m"   envconfig:"AUTH_LOGIN_WINDOW"`
	BcryptCost            int           `default:"12"    envconfig:"AUTH_BCRYPT_COST"`
}

type Embedder struct {
	URL     string        `default:"http://localhost:8081" envconfig:"EMBEDDER_URL"`
	Timeout time.Duration `default:"10s"                   envconfig:"EMBEDDER_TIMEOUT"`
	Dim     int           `default:"1024"                  envconfig:"EMBEDDER_DIM"`
}

type Search struct {
	CandidateLimit  int     `default:"50"   envconfig:"SEARCH_CANDIDATE_LIMIT"`
	TopK            int     `default:"5"    envconfig:"SEARCH_TOP_K"`
	RRFConstant     float64 `default:"60"   envconfig:"SEARCH_RRF_CONSTANT"`
	StoreQueries    bool    `default:"true" envconfig:"SEARCH_STORE_QUERIES"`
	StoreAnswers    bool    `default:"false" envconfig:"SEARCH_STORE_ANSWERS"`
	Rewrite         bool    `default:"false" envconfig:"SEARCH_REWRITE"`
	RewriteVariants int     `default:"3"     envconfig:"SEARCH_REWRITE_VARIANTS"`
	RewriteWeight   float64 `default:"0.5"   envconfig:"SEARCH_REWRITE_WEIGHT"`
	TasksTopK       int     `default:"10"    envconfig:"SEARCH_TASKS_TOP_K"`
	MaxQueryChars   int     `default:"2000"  envconfig:"SEARCH_MAX_QUERY_CHARS"`
	TasksMinScore   float64 `default:"0.45"  envconfig:"SEARCH_TASKS_MIN_SCORE"`
}

type LLM struct {
	Enabled      bool          `default:"false"                          envconfig:"LLM_ENABLED"`
	Model        string        `envconfig:"LLM_MODEL"`
	APIKey       string        `envconfig:"OPENROUTER_API_KEY"`
	URL          string        `default:"https://openrouter.ai/api/v1"   envconfig:"OPENROUTER_URL"`
	Timeout      time.Duration `default:"60s"                            envconfig:"LLM_TIMEOUT"`
	MaxSections  int           `default:"5"                              envconfig:"LLM_MAX_SECTIONS"`
	MaxTokens    int           `default:"1200"                           envconfig:"LLM_MAX_TOKENS"`
	ContextChars int           `default:"6000"                           envconfig:"LLM_CONTEXT_CHARS"`
	Reasoning    bool          `default:"false"                          envconfig:"LLM_REASONING"`
	Temperature  float64       `default:"0.2"                            envconfig:"LLM_TEMPERATURE"`
}

type Help struct {
	CHMFile   string `default:"MEDIALOG.chm" envconfig:"HELP_CHM_FILE"`
	ImagesDir string `default:"data/images"  envconfig:"HELP_IMAGES_DIR"`
	SourceDir string `default:"data/help"    envconfig:"HELP_SOURCE_DIR"`
}

func New() (Config, error) {
	var cfg Config

	if err := godotenv.Load(); err != nil {
		log.Info().Msg("No .env file found")
	}

	if err := envconfig.Process("", &cfg); err != nil {
		return Config{}, fmt.Errorf("process env: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("validate config: %w", err)
	}

	return cfg, nil
}

func (c Config) Validate() error {
	for _, origin := range c.CORS.AllowedOrigins {
		if origin == "" {
			return errors.New("cors allowed origins contain an empty value")
		}
	}

	if c.Auth.MinPasswordLength < 8 {
		return errors.New("auth min password length must be at least 8")
	}

	if c.Auth.SessionTTL <= 0 {
		return errors.New("auth session ttl must be positive")
	}

	if c.Auth.MaxLoginAttempts <= 0 || c.Auth.MaxLoginAttemptsPerIP <= 0 {
		return errors.New("auth max login attempts must be positive")
	}

	if c.Embedder.Dim <= 0 {
		return errors.New("embedder dim must be positive")
	}

	if c.Search.TopK <= 0 {
		return errors.New("search top k must be positive")
	}

	if c.Search.CandidateLimit < c.Search.TopK {
		return errors.New("search candidate limit must not be less than top k")
	}

	if c.Search.TasksTopK <= 0 || c.Search.TasksTopK > c.Search.CandidateLimit {
		return errors.New("search tasks top k must be positive and not above the candidate limit")
	}

	if c.Search.MaxQueryChars <= 0 {
		return errors.New("search max query chars must be positive")
	}

	if c.Search.TasksMinScore < -1 || c.Search.TasksMinScore > 1 {
		return errors.New("search tasks min score must be between -1 and 1")
	}

	if c.LLM.Enabled && c.LLM.Model == "" {
		return errors.New("llm enabled but model is empty")
	}

	if c.LLM.Enabled && c.LLM.APIKey == "" {
		return errors.New("llm enabled but openrouter api key is empty")
	}

	if c.LLM.Enabled && c.HTTPServer.WriteTimeout <= c.LLM.Timeout {
		return errors.New("http write timeout must exceed llm timeout")
	}

	return nil
}
