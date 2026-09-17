package domain

type Completion struct {
	Text             string
	Model            string
	PromptTokens     int
	CompletionTokens int
	ReasoningTokens  int
	Cost             float64
	Truncated        bool
}
