package openrouter

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

type capture struct {
	path          string
	authorization string
	body          completionRequest
}

func stub(t *testing.T, status int, payload string) (*OpenRouter, *capture) {
	t.Helper()

	seen := &capture{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen.path = r.URL.Path
		seen.authorization = r.Header.Get("Authorization")

		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request: %v", err)
		}

		seen.body = completionRequest{}

		if err := json.Unmarshal(raw, &seen.body); err != nil && len(raw) > 0 {
			t.Errorf("parse request: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)

		if _, err := w.Write([]byte(payload)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))

	t.Cleanup(server.Close)

	client := New(config.LLM{
		Model:       "openai/gpt-4o-mini",
		APIKey:      "test-key",
		URL:         server.URL,
		Timeout:     5 * time.Second,
		MaxTokens:   1200,
		Temperature: 0.2,
	})

	return client, seen
}

func TestCompleteReturnsAnswerAndUsage(t *testing.T) {
	payload := `{"model":"openai/gpt-4o-mini",
		"choices":[{"message":{"role":"assistant","content":"  Откройте меню Настройка.  "}}],
		"usage":{"prompt_tokens":1200,"completion_tokens":80}}`

	client, _ := stub(t, http.StatusOK, payload)

	got, err := client.Complete(context.Background(), "системный промпт", "вопрос")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if got.Text != "Откройте меню Настройка." {
		t.Errorf("text = %q, want the trimmed answer", got.Text)
	}

	if got.Model != "openai/gpt-4o-mini" {
		t.Errorf("model = %q", got.Model)
	}

	if got.PromptTokens != 1200 || got.CompletionTokens != 80 {
		t.Errorf("usage = %d / %d, want 1200 / 80", got.PromptTokens, got.CompletionTokens)
	}
}

func TestCompleteSendsRequestTheServiceExpects(t *testing.T) {
	client, seen := stub(t, http.StatusOK, `{"choices":[{"message":{"content":"ответ"}}]}`)

	if _, err := client.Complete(context.Background(), "системный промпт", "вопрос пользователя"); err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if seen.path != "/chat/completions" {
		t.Errorf("path = %q, want /chat/completions", seen.path)
	}

	if seen.authorization != "Bearer test-key" {
		t.Errorf("authorization = %q", seen.authorization)
	}

	if len(seen.body.Messages) != 2 {
		t.Fatalf("messages = %d, want 2", len(seen.body.Messages))
	}

	if seen.body.Messages[0].Role != roleSystem || seen.body.Messages[0].Content != "системный промпт" {
		t.Errorf("first message = %+v", seen.body.Messages[0])
	}

	if seen.body.Messages[1].Role != roleUser || seen.body.Messages[1].Content != "вопрос пользователя" {
		t.Errorf("second message = %+v", seen.body.Messages[1])
	}

	if seen.body.Model != "openai/gpt-4o-mini" || seen.body.MaxTokens != 1200 || seen.body.Temperature != 0.2 {
		t.Errorf("request = %+v", seen.body)
	}
}

func TestCompleteSwitchesReasoningOff(t *testing.T) {
	client, seen := stub(t, http.StatusOK, `{"choices":[{"message":{"content":"ответ"}}]}`)

	if _, err := client.Complete(context.Background(), "system", "user"); err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if seen.body.Reasoning == nil || seen.body.Reasoning.Enabled {
		t.Errorf("reasoning = %+v, want it switched off", seen.body.Reasoning)
	}

	client.cfg.Reasoning = true

	if _, err := client.Complete(context.Background(), "system", "user"); err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if seen.body.Reasoning != nil {
		t.Errorf("reasoning = %+v, want the model default", seen.body.Reasoning)
	}
}

func TestCompleteReadsCostAndReasoningTokens(t *testing.T) {
	payload := `{"model":"deepseek/deepseek-v4-flash-0731",
		"choices":[{"message":{"content":"ответ"},"finish_reason":"stop"}],
		"usage":{"prompt_tokens":8609,"completion_tokens":288,"cost":0.00020289,
		"completion_tokens_details":{"reasoning_tokens":17}}}`

	client, _ := stub(t, http.StatusOK, payload)

	got, err := client.Complete(context.Background(), "system", "user")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if got.Cost != 0.00020289 {
		t.Errorf("cost = %v", got.Cost)
	}

	if got.ReasoningTokens != 17 {
		t.Errorf("reasoning tokens = %d, want 17", got.ReasoningTokens)
	}

	if got.Truncated {
		t.Error("truncated = true, want false")
	}
}

func TestCompleteTellsWhenTheTokenLimitAteTheAnswer(t *testing.T) {
	payload := `{"choices":[{"message":{"content":""},"finish_reason":"length"}],
		"usage":{"completion_tokens":1200,"completion_tokens_details":{"reasoning_tokens":1200}}}`

	client, _ := stub(t, http.StatusOK, payload)

	_, err := client.Complete(context.Background(), "system", "user")
	if !errors.Is(err, domain.ErrLLMUnavailable) {
		t.Fatalf("error = %v, want wrapped ErrLLMUnavailable", err)
	}

	for _, want := range []string{"1200 token limit", "on reasoning"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to mention %q", err, want)
		}
	}
}

func TestCompleteReturnsATruncatedAnswerWithAFlag(t *testing.T) {
	payload := `{"choices":[{"message":{"content":"ответ обрыва"},"finish_reason":"length"}]}`

	client, _ := stub(t, http.StatusOK, payload)

	got, err := client.Complete(context.Background(), "system", "user")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if !got.Truncated {
		t.Error("truncated = false, want true")
	}

	if got.Text != "ответ обрыва" {
		t.Errorf("text = %q, want what the model managed to write", got.Text)
	}
}

func TestCompleteReportsFailuresAsUnavailable(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		payload string
		want    string
	}{
		{
			name:    "rate limit carries the reason",
			status:  http.StatusTooManyRequests,
			payload: `{"error":{"message":"rate limit exceeded","code":429}}`,
			want:    "rate limit exceeded",
		},
		{
			name:    "server error without a body",
			status:  http.StatusBadGateway,
			payload: ``,
			want:    "openrouter status 502",
		},
		{
			name:    "no choices",
			status:  http.StatusOK,
			payload: `{"choices":[]}`,
			want:    "no choices",
		},
		{
			name:    "empty answer",
			status:  http.StatusOK,
			payload: `{"choices":[{"message":{"content":"   "}}]}`,
			want:    "empty answer",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := stub(t, tt.status, tt.payload)

			_, err := client.Complete(context.Background(), "system", "user")
			if !errors.Is(err, domain.ErrLLMUnavailable) {
				t.Fatalf("error = %v, want wrapped ErrLLMUnavailable", err)
			}

			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %q, want it to mention %q", err, tt.want)
			}
		})
	}
}

func TestCompleteReportsUnreachableService(t *testing.T) {
	client := New(config.LLM{URL: "http://127.0.0.1:9", Timeout: time.Second, Model: "any"})

	_, err := client.Complete(context.Background(), "system", "user")
	if !errors.Is(err, domain.ErrLLMUnavailable) {
		t.Errorf("error = %v, want wrapped ErrLLMUnavailable", err)
	}
}
