package domain

type Feedback struct {
	QueryID int
	UserID  int
	Helpful bool
	Comment string
}
