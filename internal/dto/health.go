package dto

type HealthOut struct {
	Postgres      bool
	PostgresError string
	Embedder      bool
	EmbedderError string
	Model         string
	Device        string
	Dimension     int
}

type HealthResponse struct {
	Status    string            `json:"status"`
	Postgres  ComponentResponse `json:"postgres"`
	Embedder  ComponentResponse `json:"embedder"`
	Model     string            `json:"model,omitempty"`
	Device    string            `json:"device,omitempty"`
	Dimension int               `json:"dimension,omitempty"`
}

type ComponentResponse struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

const (
	StatusOK       = "ok"
	StatusDegraded = "degraded"
	StatusDown     = "down"
)

func NewHealthResponse(health HealthOut) HealthResponse {
	status := StatusOK

	switch {
	case !health.Postgres:
		status = StatusDown
	case !health.Embedder:
		status = StatusDegraded
	}

	return HealthResponse{
		Status:    status,
		Postgres:  ComponentResponse{OK: health.Postgres, Error: health.PostgresError},
		Embedder:  ComponentResponse{OK: health.Embedder, Error: health.EmbedderError},
		Model:     health.Model,
		Device:    health.Device,
		Dimension: health.Dimension,
	}
}
