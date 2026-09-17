package dto

import "github.com/LeseyS/MEDIALOG-RAG/internal/domain"

type SearchSettingsIn struct {
	CandidateLimit int
	TopK           int
	RRFConstant    float64
}

type SearchSectionsOut struct {
	Key         string
	Title       string
	Breadcrumbs []string
	Markdown    string
	SourcePath  string
	ChmLink     string
	Version     string
	Images      []domain.Image
	Score       float64
}
