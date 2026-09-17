package main

import (
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

type question struct {
	ID     string   `yaml:"id"`
	Query  string   `yaml:"query"`
	Expect []string `yaml:"expect"`
	Style  string   `yaml:"style"`
	Module string   `yaml:"module"`
}

type questionSet struct {
	Version   int        `yaml:"version"`
	Source    string     `yaml:"source"`
	Synthetic bool       `yaml:"synthetic"`
	Questions []question `yaml:"questions"`
}

func loadQuestions(path string) (questionSet, error) {
	raw, err := os.ReadFile(path) //nolint:gosec
	if err != nil {
		return questionSet{}, fmt.Errorf("read question set: %w", err)
	}

	var set questionSet

	if err := yaml.Unmarshal(raw, &set); err != nil {
		return questionSet{}, fmt.Errorf("parse question set: %w", err)
	}

	if err := set.validate(); err != nil {
		return questionSet{}, fmt.Errorf("validate question set: %w", err)
	}

	return set, nil
}

func (s questionSet) validate() error {
	if len(s.Questions) == 0 {
		return fmt.Errorf("question set is empty")
	}

	seen := make(map[string]bool, len(s.Questions))

	for _, q := range s.Questions {
		if q.ID == "" {
			return fmt.Errorf("question without id")
		}

		if seen[q.ID] {
			return fmt.Errorf("question %q is declared twice", q.ID)
		}

		seen[q.ID] = true

		if strings.TrimSpace(q.Query) == "" {
			return fmt.Errorf("question %q has an empty query", q.ID)
		}

		if len(q.Expect) == 0 {
			return fmt.Errorf("question %q has no expected sections", q.ID)
		}

		if q.Style != styleVerbatim && q.Style != styleParaphrase {
			return fmt.Errorf("question %q has unknown style %q", q.ID, q.Style)
		}
	}

	return nil
}
