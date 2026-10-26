package domain

type EmbedderInfo struct {
	Model     string
	Device    string
	Dimension int
}

type Completion struct {
	Text             string
	Model            string
	PromptTokens     int
	CompletionTokens int
	ReasoningTokens  int
	Cost             float64
	Truncated        bool
}
