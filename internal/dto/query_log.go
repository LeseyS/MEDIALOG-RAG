package dto

type QueryLogIn struct {
	Kind             string
	Query            string
	Sections         int
	TopSectionKey    string
	TopScore         float64
	Degraded         bool
	Reason           string
	Model            string
	PromptTokens     int
	CompletionTokens int
	TookMS           int
}
