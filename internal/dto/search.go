package dto

import (
	"strconv"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

const (
	imageURLPrefix = "/api/v1/images/"
	helpURLPrefix  = "/api/v1/help/"
)

type SearchSettingsIn struct {
	CandidateLimit  int
	TopK            int
	RRFConstant     float64
	Rewrite         bool
	RewriteVariants int
	RewriteWeight   float64
	MaxQueryChars   int
}

type SectionHitOut struct {
	SectionID    int
	ChunkOrdinal int
	Key          string
	Title        string
	Breadcrumbs  []string
	Markdown     string
	SourcePath   string
	ChmLink      string
	Images       []domain.Image
	Score        float64
}

type QueryRequest struct {
	Query string `json:"query"`
	TopK  int    `json:"top_k"`
}

type SearchResponse struct {
	QueryID  int               `json:"query_id,omitempty"`
	Sections []SectionResponse `json:"sections"`
}

type SectionResponse struct {
	Key         string          `json:"key"`
	Title       string          `json:"title"`
	Breadcrumbs []string        `json:"breadcrumbs"`
	Markdown    string          `json:"markdown"`
	ChmLink     string          `json:"chm_link"`
	WebLink     string          `json:"web_link"`
	Score       float64         `json:"score"`
	Images      []ImageResponse `json:"images"`
}

type ImageResponse struct {
	ID      int    `json:"id"`
	URL     string `json:"url"`
	Caption string `json:"caption"`
	File    string `json:"file"`
	Icon    bool   `json:"icon"`
}

type ImageOut struct {
	ID       int
	ImageKey string
	Caption  string
}

func NewSearchResponse(sections []SectionHitOut) SearchResponse {
	return SearchResponse{Sections: newSectionsResponse(sections)}
}

func newSectionsResponse(sections []SectionHitOut) []SectionResponse {
	out := make([]SectionResponse, 0, len(sections))

	for _, section := range sections {
		out = append(out, SectionResponse{
			Key:         section.Key,
			Title:       section.Title,
			Breadcrumbs: section.Breadcrumbs,
			Markdown:    section.Markdown,
			ChmLink:     section.ChmLink,
			WebLink:     helpURLPrefix + section.SourcePath,
			Score:       section.Score,
			Images:      newImagesResponse(section.Images),
		})
	}

	return out
}

func newImagesResponse(images []domain.Image) []ImageResponse {
	out := make([]ImageResponse, 0, len(images))

	for _, image := range images {
		out = append(out, ImageResponse{
			ID:      image.ID,
			URL:     imageURLPrefix + strconv.Itoa(image.ID),
			Caption: image.Caption,
			File:    image.ImageKey,
			Icon:    image.IsIcon(),
		})
	}

	return out
}
