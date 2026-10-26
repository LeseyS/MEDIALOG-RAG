package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
)

const (
	lokiPushPath      = "loki/api/v1/push"
	lokiBatchSize     = 500
	lokiQueueSize     = 10000
	lokiFlushInterval = time.Second
	lokiTimeout       = 5 * time.Second
	lokiErrorMaxBytes = 512
)

var errLokiNoLabels = errors.New("loki labels are empty")

type LokiWriter struct {
	url     string
	labels  map[string]string
	client  *http.Client
	queue   chan lokiEntry
	done    chan struct{}
	wg      sync.WaitGroup
	dropped atomic.Int64
	failing bool
}

type lokiEntry struct {
	ts    time.Time
	level string
	msg   string
}

type lokiPushRequest struct {
	Streams []lokiStream `json:"streams"`
}

type lokiStream struct {
	Stream map[string]string `json:"stream"`
	Values [][2]string       `json:"values"`
}

func NewLokiWriter(ctx context.Context, baseURL, labelsRaw string) (*LokiWriter, error) {
	endpoint, err := url.JoinPath(baseURL, lokiPushPath)
	if err != nil {
		return nil, fmt.Errorf("build loki url: %w", err)
	}

	labels := parseLabels(labelsRaw)
	if len(labels) == 0 {
		return nil, errLokiNoLabels
	}

	w := &LokiWriter{
		url:    endpoint,
		labels: labels,
		client: &http.Client{Timeout: lokiTimeout},
		queue:  make(chan lokiEntry, lokiQueueSize),
		done:   make(chan struct{}),
	}

	w.wg.Add(1)

	go w.run(context.WithoutCancel(ctx))

	return w, nil
}

func (w *LokiWriter) Write(p []byte) (int, error) {
	return w.WriteLevel(zerolog.NoLevel, p)
}

func (w *LokiWriter) WriteLevel(level zerolog.Level, p []byte) (int, error) {
	entry := lokiEntry{
		ts:    time.Now(),
		level: levelLabel(level),
		msg:   strings.TrimSuffix(string(p), "\n"),
	}

	select {
	case w.queue <- entry:
	default:
		w.dropped.Add(1)
	}

	return len(p), nil
}

func (w *LokiWriter) Close() {
	close(w.done)
	w.wg.Wait()
}

func (w *LokiWriter) run(ctx context.Context) {
	defer w.wg.Done()

	ticker := time.NewTicker(lokiFlushInterval)
	defer ticker.Stop()

	batch := make([]lokiEntry, 0, lokiBatchSize)

	for {
		select {
		case entry := <-w.queue:
			batch = w.add(ctx, batch, entry)
		case <-ticker.C:
			batch = w.flush(ctx, batch)
		case <-w.done:
			w.drain(ctx, batch)

			return
		}
	}
}

func (w *LokiWriter) drain(ctx context.Context, batch []lokiEntry) {
	for {
		select {
		case entry := <-w.queue:
			batch = w.add(ctx, batch, entry)
			if w.failing {
				return
			}
		default:
			w.flush(ctx, batch)

			return
		}
	}
}

func (w *LokiWriter) add(ctx context.Context, batch []lokiEntry, entry lokiEntry) []lokiEntry {
	batch = append(batch, entry)
	if len(batch) >= lokiBatchSize {
		return w.flush(ctx, batch)
	}

	return batch
}

func (w *LokiWriter) flush(ctx context.Context, batch []lokiEntry) []lokiEntry {
	if dropped := w.dropped.Swap(0); dropped > 0 {
		fmt.Fprintf(os.Stderr, "loki: queue is full, dropped %d lines\n", dropped)
	}

	if len(batch) == 0 {
		return batch
	}

	err := w.send(ctx, batch)

	switch {
	case err != nil && !w.failing:
		fmt.Fprintf(os.Stderr, "loki: push failed, lines are lost until it recovers: %v\n", err)
	case err == nil && w.failing:
		fmt.Fprintln(os.Stderr, "loki: push recovered")
	}

	w.failing = err != nil

	return batch[:0]
}

func (w *LokiWriter) send(ctx context.Context, entries []lokiEntry) error {
	body, err := json.Marshal(w.request(entries))
	if err != nil {
		return fmt.Errorf("marshal loki request: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, lokiTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create loki request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("call loki: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode/100 != 2 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, lokiErrorMaxBytes))

		return fmt.Errorf("loki status %d: %s", resp.StatusCode, strings.TrimSpace(string(detail)))
	}

	return nil
}

func (w *LokiWriter) request(entries []lokiEntry) lokiPushRequest {
	streams := map[string]int{}
	request := lokiPushRequest{}

	for _, e := range entries {
		i, ok := streams[e.level]
		if !ok {
			i = len(request.Streams)
			streams[e.level] = i
			request.Streams = append(request.Streams, lokiStream{Stream: w.streamLabels(e.level)})
		}

		request.Streams[i].Values = append(request.Streams[i].Values, [2]string{
			strconv.FormatInt(e.ts.UnixNano(), 10),
			e.msg,
		})
	}

	return request
}

func (w *LokiWriter) streamLabels(level string) map[string]string {
	labels := make(map[string]string, len(w.labels)+1)
	for k, v := range w.labels {
		labels[k] = v
	}

	labels["level"] = level

	return labels
}

func parseLabels(raw string) map[string]string {
	labels := make(map[string]string)

	for _, pair := range strings.Split(raw, ",") {
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) != 2 {
			continue
		}

		key, value := strings.TrimSpace(kv[0]), strings.TrimSpace(kv[1])
		if key != "" && value != "" {
			labels[key] = value
		}
	}

	return labels
}

func levelLabel(level zerolog.Level) string {
	if level == zerolog.NoLevel {
		return "unknown"
	}

	return level.String()
}
