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
	Embedder Embedder
	Search   Search
	LLM      LLM
	Help     Help
}

type CORS struct {
	AllowedOrigins []string `envconfig:"CORS_ALLOWED_ORIGINS"`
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
	LogQueries      bool    `default:"true" envconfig:"SEARCH_LOG_QUERIES"`
	StoreQueries    bool    `default:"true" envconfig:"SEARCH_STORE_QUERIES"`
	StoreAnswers    bool    `default:"false" envconfig:"SEARCH_STORE_ANSWERS"`
	Rewrite         bool    `default:"false" envconfig:"SEARCH_REWRITE"`
	RewriteVariants int     `default:"3"     envconfig:"SEARCH_REWRITE_VARIANTS"`
	RewriteWeight   float64 `default:"0.5"   envconfig:"SEARCH_REWRITE_WEIGHT"`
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

	if c.Embedder.Dim <= 0 {
		return errors.New("embedder dim must be positive")
	}

	if c.Search.TopK <= 0 {
		return errors.New("search top k must be positive")
	}

	if c.Search.CandidateLimit < c.Search.TopK {
		return errors.New("search candidate limit must not be less than top k")
	}

	if c.LLM.Enabled && c.LLM.Model == "" {
		return errors.New("llm enabled but model is empty")
	}

	if c.LLM.Enabled && c.LLM.APIKey == "" {
		return errors.New("llm enabled but openrouter api key is empty")
	}

	return nil
}
