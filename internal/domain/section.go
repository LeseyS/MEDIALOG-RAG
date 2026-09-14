package domain

import "strings"

type Section struct {
	Key         string
	Title       string
	Breadcrumbs []string
	Markdown    string
	SourcePath  string
	Anchor      string
	Images      []Image
	Version     string
}

func (s Section) CHMLink(chmFile string) string {
	link := "ms-its:" + chmFile + "::/" + s.SourcePath
	if s.Anchor != "" {
		link += "#" + s.Anchor
	}
	return link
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

type Image struct {
	ID      string
	Caption string
}

type Hit struct {
	Section Section
	Score   float64
}
