package domain

type Section struct {
	ID          int
	Key         string
	Title       string
	Breadcrumbs []string
	Markdown    string
	SourcePath  string
	ChmLink     string
}
