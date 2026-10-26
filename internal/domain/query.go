package domain

const (
	QueryKindSearch = "search"
	QueryKindAnswer = "answer"
	QueryKindTasks  = "tasks"
)

type QueryLog struct {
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

type Feedback struct {
	QueryID int
	UserID  int
	Helpful bool
	Comment string
}
