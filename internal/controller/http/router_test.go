package http_test

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"go.yaml.in/yaml/v3"

	"github.com/LeseyS/MEDIALOG-RAG/config"
	controller "github.com/LeseyS/MEDIALOG-RAG/internal/controller/http"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/router"
)

const specPath = "../../../openapi.yaml"

func registeredRoutes(t *testing.T) []string {
	t.Helper()

	mux := router.New()
	controller.Router(mux, nil, config.Config{}, nil)

	var routes []string

	walk := func(method string, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		route = strings.TrimSuffix(route, "/")
		route = strings.TrimSuffix(route, "*") + wildcardName(route)

		routes = append(routes, method+" "+route)

		return nil
	}

	if err := chi.Walk(mux, walk); err != nil {
		t.Fatalf("walk routes: %v", err)
	}

	slices.Sort(routes)

	return routes
}

func wildcardName(route string) string {
	if !strings.HasSuffix(route, "*") {
		return ""
	}

	return "{path}"
}

func documentedRoutes(t *testing.T) []string {
	t.Helper()

	raw, err := os.ReadFile(filepath.Clean(specPath))
	if err != nil {
		t.Fatalf("read spec: %v", err)
	}

	var spec struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}

	if err := yaml.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("parse spec: %v", err)
	}

	var routes []string

	for path, operations := range spec.Paths {
		for method := range operations {
			routes = append(routes, strings.ToUpper(method)+" "+path)
		}
	}

	slices.Sort(routes)

	return routes
}

func TestSpecCoversEveryRoute(t *testing.T) {
	registered := registeredRoutes(t)
	documented := documentedRoutes(t)

	for _, route := range registered {
		if !slices.Contains(documented, route) {
			t.Errorf("route %q is missing from openapi.yaml", route)
		}
	}

	for _, route := range documented {
		if !slices.Contains(registered, route) {
			t.Errorf("openapi.yaml documents %q, but the router does not serve it", route)
		}
	}
}
