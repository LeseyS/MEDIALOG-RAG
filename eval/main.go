package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/LeseyS/MEDIALOG-RAG/config"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/embedder"
	"github.com/LeseyS/MEDIALOG-RAG/internal/adapter/postgres"
	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	pgpool "github.com/LeseyS/MEDIALOG-RAG/pkg/postgres"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

const reportedTopK = 5

type searchMode struct {
	name       string
	withVector bool
	withText   bool
}

var searchModes = []searchMode{
	{name: "dense", withVector: true},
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

	rows, err := measure(ctx, set, postgres.New(), embedder.New(cfg.Embedder), cfg.Search)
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
	emb *embedder.Embedder,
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
		vector, err := emb.EmbedQuery(ctx, q.Query)
		if err != nil {
			return nil, fmt.Errorf("embed question %s: %w", q.ID, err)
		}

		for _, mode := range searchModes {
			params := domain.SearchParams{
				CandidateLimit: search.CandidateLimit,
				TopK:           reportedTopK,
				RRFConstant:    search.RRFConstant,
			}

			if mode.withVector {
				params.Vector = vector
			}

			if mode.withText {
				params.Query = q.Query
			}

			hits, err := repo.SearchSections(ctx, params)
			if err != nil {
				return nil, fmt.Errorf("search question %s in %s: %w", q.ID, mode.name, err)
			}

			keys := make([]string, 0, len(hits))
			for _, hit := range hits {
				keys = append(keys, hit.Key)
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
