package domain_test

import (
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

func TestSectionModule(t *testing.T) {
	tests := []struct {
		name        string
		breadcrumbs []string
		want        string
	}{
		{
			name:        "module is the first breadcrumb",
			breadcrumbs: []string{"АДМИНИСТРИРОВАНИЕ МИС МЕДИАЛОГ", "ПОЛЬЗОВАТЕЛИ", "Пароли"},
			want:        "АДМИНИСТРИРОВАНИЕ МИС МЕДИАЛОГ",
		},
		{
			name:        "orphan has no module",
			breadcrumbs: nil,
			want:        "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := domain.Section{Breadcrumbs: tt.breadcrumbs}
			if got := s.Module(); got != tt.want {
				t.Errorf("Module = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSectionIsEmpty(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		want     bool
	}{
		{name: "empty string", markdown: "", want: true},
		{name: "whitespace only", markdown: "  \n\t\n ", want: true},
		{name: "has text", markdown: "Настройка правил учета паролей", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := domain.Section{Markdown: tt.markdown}
			if got := s.IsEmpty(); got != tt.want {
				t.Errorf("IsEmpty = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSectionBreadcrumbPath(t *testing.T) {
	s := domain.Section{Breadcrumbs: []string{"РЕГИСТРАТУРА", "Запись на приём", "Отмена записи"}}
	want := "РЕГИСТРАТУРА → Запись на приём → Отмена записи"
	if got := s.BreadcrumbPath(); got != want {
		t.Errorf("BreadcrumbPath = %q, want %q", got, want)
	}
}
