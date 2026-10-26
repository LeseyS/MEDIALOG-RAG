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
	Answer           string
	UserID           int
}

type FeedbackIn struct {
	QueryID int
	UserID  int
	Helpful *bool
	Comment string
}

type FeedbackRequest struct {
	QueryID int    `json:"query_id"`
	Helpful *bool  `json:"helpful"`
	Comment string `json:"comment"`
}
