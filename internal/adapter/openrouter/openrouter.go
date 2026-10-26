package openrouter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

const (
	completionsPath     = "chat/completions"
	errorDetailMaxBytes = 4096

	roleSystem = "system"
	roleUser   = "user"

	finishLength = "length"
)

type OpenRouter struct {
	client *http.Client
	cfg    config.LLM
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type reasoningOption struct {
	Enabled bool `json:"enabled"`
}

type completionRequest struct {
	Model       string           `json:"model"`
	Messages    []message        `json:"messages"`
	Temperature float64          `json:"temperature"`
	MaxTokens   int              `json:"max_tokens"`
	Reasoning   *reasoningOption `json:"reasoning,omitempty"`
}

type completionResponse struct {
	Model   string `json:"model"`
	Choices []struct {
		Message      message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens           int     `json:"prompt_tokens"`
		CompletionTokens       int     `json:"completion_tokens"`
		Cost                   float64 `json:"cost"`
		CompletionTokenDetails struct {
			ReasoningTokens int `json:"reasoning_tokens"`
		} `json:"completion_tokens_details"`
	} `json:"usage"`
}

func New(cfg config.LLM) *OpenRouter {
	return &OpenRouter{
		client: &http.Client{Timeout: cfg.Timeout},
		cfg:    cfg,
	}
}

func (o *OpenRouter) Complete(ctx context.Context, system, user string) (domain.Completion, error) {
	endpoint, err := url.JoinPath(o.cfg.URL, completionsPath)
	if err != nil {
		return domain.Completion{}, fmt.Errorf("build openrouter url: %w", err)
	}

	request := completionRequest{
		Model: o.cfg.Model,
		Messages: []message{
			{Role: roleSystem, Content: system},
			{Role: roleUser, Content: user},
		},
		Temperature: o.cfg.Temperature,
		MaxTokens:   o.cfg.MaxTokens,
	}

	if !o.cfg.Reasoning {
		request.Reasoning = &reasoningOption{Enabled: false}
	}

	body, err := json.Marshal(request)
	if err != nil {
		return domain.Completion{}, fmt.Errorf("marshal completion request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return domain.Completion{}, fmt.Errorf("create completion request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+o.cfg.APIKey)

	resp, err := o.client.Do(req)
	if err != nil {
		return domain.Completion{}, fmt.Errorf("call openrouter: %w: %w", domain.ErrLLMUnavailable, err)
	}

	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		return domain.Completion{}, statusError(resp.StatusCode, resp.Body)
	}

	var response completionResponse

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return domain.Completion{}, fmt.Errorf("decode completion response: %w", err)
	}

	if len(response.Choices) == 0 {
		return domain.Completion{}, fmt.Errorf("openrouter returned no choices: %w", domain.ErrLLMUnavailable)
	}

	choice := response.Choices[0]
	truncated := choice.FinishReason == finishLength

	text := strings.TrimSpace(choice.Message.Content)
	if text == "" {
		if truncated {
			return domain.Completion{}, fmt.Errorf(
				"openrouter spent the whole %d token limit before answering, %d of them on reasoning: %w",
				o.cfg.MaxTokens, response.Usage.CompletionTokenDetails.ReasoningTokens, domain.ErrLLMUnavailable)
		}

		return domain.Completion{}, fmt.Errorf("openrouter returned an empty answer: %w", domain.ErrLLMUnavailable)
	}

	return domain.Completion{
		Text:             text,
		Model:            response.Model,
		PromptTokens:     response.Usage.PromptTokens,
		CompletionTokens: response.Usage.CompletionTokens,
		ReasoningTokens:  response.Usage.CompletionTokenDetails.ReasoningTokens,
		Cost:             response.Usage.Cost,
		Truncated:        truncated,
	}, nil
}

func statusError(status int, body io.Reader) error {
	detail := errorDetail(body)
	if detail == "" {
		return fmt.Errorf("openrouter status %d: %w", status, domain.ErrLLMUnavailable)
	}

	return fmt.Errorf("openrouter status %d: %s: %w", status, detail, domain.ErrLLMUnavailable)
}

func errorDetail(body io.Reader) string {
	raw, err := io.ReadAll(io.LimitReader(body, errorDetailMaxBytes))
	if err != nil {
		return ""
	}

	var payload struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(raw, &payload); err == nil && payload.Error.Message != "" {
		return payload.Error.Message
	}

	return strings.TrimSpace(string(raw))
}
