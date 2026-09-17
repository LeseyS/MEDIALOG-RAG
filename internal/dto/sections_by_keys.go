package dto

import "github.com/LeseyS/MEDIALOG-RAG/internal/domain"

type SectionsByKeysOut struct {
	Key         string
	Title       string
	Breadcrumbs []string
	Markdown    string
	SourcePath  string
	ChmLink     string
	Version     string
	Images      []domain.Image
}
