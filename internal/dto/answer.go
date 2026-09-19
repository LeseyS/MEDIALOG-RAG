package dto

type AnswerSettingsIn struct {
	Search       SearchSettingsIn
	MaxSections  int
	ContextChars int
	LLMEnabled   bool
}

type AnswerOut struct {
	Answer           string
	Model            string
	Degraded         bool
	Reason           string
	Sections         []SearchSectionsOut
	PromptTokens     int
	CompletionTokens int
}

type AnswerRequest struct {
	Query string `json:"query"`
	TopK  int    `json:"top_k"`
}

type AnswerResponse struct {
	QueryID  int               `json:"query_id,omitempty"`
	Answer   string            `json:"answer"`
	Model    string            `json:"model,omitempty"`
	Degraded bool              `json:"degraded"`
	Reason   string            `json:"reason,omitempty"`
	Usage    *UsageResponse    `json:"usage,omitempty"`
	Sections []SectionResponse `json:"sections"`
}

type UsageResponse struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

func NewAnswerResponse(answer AnswerOut) AnswerResponse {
	response := AnswerResponse{
		Answer:   answer.Answer,
		Model:    answer.Model,
		Degraded: answer.Degraded,
		Reason:   answer.Reason,
		Sections: NewSearchResponse(answer.Sections).Sections,
	}

	if answer.PromptTokens > 0 || answer.CompletionTokens > 0 {
		response.Usage = &UsageResponse{
			PromptTokens:     answer.PromptTokens,
			CompletionTokens: answer.CompletionTokens,
		}
	}

	return response
}

type FeedbackRequest struct {
	QueryID int    `json:"query_id"`
	Helpful *bool  `json:"helpful"`
	Comment string `json:"comment"`
}
