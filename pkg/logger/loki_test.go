package logger_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"

	"github.com/LeseyS/MEDIALOG-RAG/pkg/logger"
)

type pushedStream struct {
	Stream map[string]string `json:"stream"`
	Values [][2]string       `json:"values"`
}

type lokiStub struct {
	mu      sync.Mutex
	streams []pushedStream
}

func (s *lokiStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Streams []pushedStream `json:"streams"`
	}

	if r.URL.Path != "/loki/api/v1/push" || json.NewDecoder(r.Body).Decode(&payload) != nil {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	s.mu.Lock()
	s.streams = append(s.streams, payload.Streams...)
	s.mu.Unlock()

	w.WriteHeader(http.StatusNoContent)
}

func (s *lokiStub) lines() map[string][]string {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := map[string][]string{}

	for _, stream := range s.streams {
		key := stream.Stream["app"] + "/" + stream.Stream["level"]
		for _, value := range stream.Values {
			out[key] = append(out[key], value[1])
		}
	}

	return out
}

func TestLokiWriterPushesOnClose(t *testing.T) {
	stub := &lokiStub{}
	server := httptest.NewServer(stub)
	t.Cleanup(server.Close)

	writer, err := logger.NewLokiWriter(context.Background(), server.URL, "app=rag-ai")
	require.NoError(t, err)

	log := zerolog.New(writer)
	log.Info().Msg("first")
	log.Error().Msg("second")
	log.Info().Msg("third")

	writer.Close()

	require.Equal(t, map[string][]string{
		"rag-ai/info":  {`{"level":"info","message":"first"}`, `{"level":"info","message":"third"}`},
		"rag-ai/error": {`{"level":"error","message":"second"}`},
	}, stub.lines())
}

func TestLokiWriterRejectsEmptyLabels(t *testing.T) {
	tests := []struct {
		name   string
		labels string
	}{
		{name: "empty", labels: ""},
		{name: "no value", labels: "app="},
		{name: "no pairs", labels: "app"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := logger.NewLokiWriter(context.Background(), "http://localhost:3100", tt.labels)
			require.Error(t, err)
		})
	}
}

func TestLokiWriterCloseDoesNotHangWhenLokiIsDown(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	unreachable := server.URL
	server.Close()

	writer, err := logger.NewLokiWriter(context.Background(), unreachable, "app=rag-ai")
	require.NoError(t, err)

	log := zerolog.New(writer)
	for range 20000 {
		log.Info().Msg("line")
	}

	closed := make(chan struct{})

	go func() {
		writer.Close()
		close(closed)
	}()

	select {
	case <-closed:
	case <-time.After(3 * time.Second):
		t.Fatal("close hangs while loki is down")
	}
}
