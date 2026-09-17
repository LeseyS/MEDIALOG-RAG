package domain

import "strings"

type Section struct {
	ID          int
	Key         string
	Title       string
	Breadcrumbs []string
	Markdown    string
	SourcePath  string
	ChmLink     string
	Anchor      string
	Version     string
}

func (s Section) BreadcrumbPath() string {
	return strings.Join(s.Breadcrumbs, " → ")
}

func (s Section) Module() string {
	if len(s.Breadcrumbs) == 0 {
		return ""
	}
	return s.Breadcrumbs[0]
}

func (s Section) IsEmpty() bool {
	return strings.TrimSpace(s.Markdown) == ""
}

type Hit struct {
	Section Section
	Score   float64
}
