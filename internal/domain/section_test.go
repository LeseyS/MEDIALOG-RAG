package domain_test

import (
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

func TestSectionCHMLink(t *testing.T) {
	tests := []struct {
		name    string
		section domain.Section
		want    string
	}{
		{
			name:    "без якоря",
			section: domain.Section{SourcePath: "access_rights_and_users_password.htm"},
			want:    "ms-its:MEDIALOG.chm::/access_rights_and_users_password.htm",
		},
		{
			name:    "с якорем",
			section: domain.Section{SourcePath: "admin_user_access.htm", Anchor: "part2"},
			want:    "ms-its:MEDIALOG.chm::/admin_user_access.htm#part2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.section.CHMLink("MEDIALOG.chm"); got != tt.want {
				t.Errorf("CHMLink = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSectionModule(t *testing.T) {
	tests := []struct {
		name        string
		breadcrumbs []string
		want        string
	}{
		{
			name:        "модуль это первый элемент пути",
			breadcrumbs: []string{"АДМИНИСТРИРОВАНИЕ МИС МЕДИАЛОГ", "ПОЛЬЗОВАТЕЛИ", "Пароли"},
			want:        "АДМИНИСТРИРОВАНИЕ МИС МЕДИАЛОГ",
		},
		{
			name:        "у сироты модуля нет",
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
		{name: "пустая строка", markdown: "", want: true},
		{name: "только пробелы и переводы строк", markdown: "  \n\t\n ", want: true},
		{name: "есть текст", markdown: "Настройка правил учета паролей", want: false},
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
