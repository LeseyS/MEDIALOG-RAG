package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/embedder"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/openrouter"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/password"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/postgres"
	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
	pgpool "github.com/LeseyS/MEDIALOG-RAG/pkg/postgres"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

const reportedTopK = 5

type searchMode struct {
	name       string
	withVector bool
	withText   bool
	rewrite    bool
}

var searchModes = []searchMode{
	{name: "dense", withVector: true},
	{name: "rewrite", withVector: true, rewrite: true},
	{name: "fts", withText: true},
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

	cfg, err := config.New()
	if err != nil {
		return fmt.Errorf("config.New: %w", err)
	}

	pool, err := pgpool.New(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("postgres.New: %w", err)
	}

	defer pool.Close()

	transaction.Init(pool)

	repo := postgres.New()
	useCase := usecase.New(repo, embedder.New(cfg.Embedder), openrouter.New(cfg.LLM), password.New(cfg.Auth.BcryptCost))

	rows, err := measure(ctx, set, repo, useCase, cfg.Search)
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

func measure(
	ctx context.Context,
	set questionSet,
	repo *postgres.Postgres,
	useCase *usecase.UseCase,
	search config.Search,
) ([]row, error) {
	scopes := []string{scopeAll, styleVerbatim, styleParaphrase}
	collected := make(map[string]*metric, len(searchModes)*len(scopes))

	for _, mode := range searchModes {
		for _, scope := range scopes {
			collected[mode.name+"/"+scope] = &metric{}
		}
	}

	for _, q := range set.Questions {
		for _, mode := range searchModes {
			keys, err := keysFound(ctx, repo, useCase, search, mode, q)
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

func keysFound(
	ctx context.Context,
	repo *postgres.Postgres,
	useCase *usecase.UseCase,
	search config.Search,
	mode searchMode,
	q question,
) ([]string, error) {
	if mode.withVector {
		sections, err := useCase.SearchSections(ctx, q.Query, dto.SearchSettingsIn{
			CandidateLimit:  search.CandidateLimit,
			TopK:            reportedTopK,
			RRFConstant:     search.RRFConstant,
			Rewrite:         mode.rewrite,
			RewriteVariants: search.RewriteVariants,
			RewriteWeight:   search.RewriteWeight,
		})
		if err != nil {
			return nil, fmt.Errorf("usecase.SearchSections: %w", err)
		}

		keys := make([]string, 0, len(sections))
		for _, section := range sections {
			keys = append(keys, section.Key)
		}

		return keys, nil
	}

	params := domain.SearchParams{
		CandidateLimit: search.CandidateLimit,
		TopK:           reportedTopK,
		RRFConstant:    search.RRFConstant,
	}

	if mode.withText {
		params.Query = q.Query
	}

	hits, err := repo.SearchSections(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("postgres.SearchSections: %w", err)
	}

	keys := make([]string, 0, len(hits))
	for _, hit := range hits {
		keys = append(keys, hit.Key)
	}

	return keys, nil
}
