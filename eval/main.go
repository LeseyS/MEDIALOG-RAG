package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/postgres"
	"github.com/LeseyS/MEDIALOG-RAG/internal/app"
	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

const reportedTopK = 5

type searchMode struct {
	name    string
	rewrite bool
	fts     bool
}

var searchModes = []searchMode{
	{name: "dense"},
	{name: "rewrite", rewrite: true},
	{name: "fts", fts: true},
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	questionsPath := flag.String("questions", "eval/questions.yaml", "question set to run")
	reportPath := flag.String("out", "eval/results.csv", "csv report to append to")
	label := flag.String("label", "", "short tag stored with the run")
	showMisses := flag.Bool("misses", false, "print questions that a configuration did not find")
	flag.Parse()

	set, err := loadQuestions(*questionsPath)
	if err != nil {
		return err
	}

	a, err := app.New(ctx)
	if err != nil {
		return fmt.Errorf("app.New: %w", err)
	}

	defer a.Close()

	rows, err := measure(ctx, set, a.UseCase, a.Config.Search)
	if err != nil {
		return err
	}

	if err := printReport(os.Stdout, rows, set); err != nil {
		return err
	}

	if *showMisses {
		byID := make(map[string]question, len(set.Questions))
		for _, q := range set.Questions {
			byID[q.ID] = q
		}

		if err := printMisses(os.Stdout, rows, byID); err != nil {
			return err
		}
	}

	if err := appendCSV(*reportPath, *label, time.Now(), rows); err != nil {
		return err
	}

	fmt.Printf("\nappended to %s\n", *reportPath)

	return nil
}

func measure(ctx context.Context, set questionSet, useCase *usecase.UseCase, search config.Search) ([]row, error) {
	scopes := []string{scopeAll, styleVerbatim, styleParaphrase}
	collected := make(map[string]*metric, len(searchModes)*len(scopes))

	for _, mode := range searchModes {
		for _, scope := range scopes {
			collected[mode.name+"/"+scope] = &metric{}
		}
	}

	for _, q := range set.Questions {
		for _, mode := range searchModes {
			keys, err := keysFound(ctx, useCase, search, mode, q)
			if err != nil {
				return nil, fmt.Errorf("search question %s in %s: %w", q.ID, mode.name, err)
			}

			rank := rankOf(keys, q.Expect)

			collected[mode.name+"/"+scopeAll].add(q.ID, rank)
			collected[mode.name+"/"+q.Style].add(q.ID, rank)
		}
	}

	rows := make([]row, 0, len(collected))

	for _, mode := range searchModes {
		for _, scope := range scopes {
			rows = append(rows, row{mode: mode.name, scope: scope, value: *collected[mode.name+"/"+scope]})
		}
	}

	return rows, nil
}

func keysFound(ctx context.Context, useCase *usecase.UseCase, search config.Search, mode searchMode, q question) ([]string, error) {
	var keys []string

	if mode.fts {
		hits, err := postgres.New().SearchSections(ctx, domain.SectionSearchParams{
			Query:          q.Query,
			CandidateLimit: search.CandidateLimit,
			TopK:           reportedTopK,
			RRFConstant:    search.RRFConstant,
		})
		if err != nil {
			return nil, fmt.Errorf("postgres.SearchSections: %w", err)
		}

		for _, hit := range hits {
			keys = append(keys, hit.Key)
		}

		return keys, nil
	}

	sections, err := useCase.SearchSections(ctx, q.Query, dto.SearchSettingsIn{
		CandidateLimit:  search.CandidateLimit,
		TopK:            reportedTopK,
		RRFConstant:     search.RRFConstant,
		Rewrite:         mode.rewrite,
		RewriteVariants: search.RewriteVariants,
		RewriteWeight:   search.RewriteWeight,
		MaxQueryChars:   search.MaxQueryChars,
	})
	if err != nil {
		return nil, fmt.Errorf("usecase.SearchSections: %w", err)
	}

	for _, section := range sections {
		keys = append(keys, section.Key)
	}

	return keys, nil
}
