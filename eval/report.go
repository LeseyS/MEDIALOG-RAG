package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"text/tabwriter"
	"time"
)

type row struct {
	mode  string
	scope string
	value metric
}

func printReport(out io.Writer, rows []row, set questionSet) error {
	lines := []string{
		fmt.Sprintf("questions\t%d\tsource %s\tsynthetic %t", len(set.Questions), set.Source, set.Synthetic),
		"",
		"config\tscope\tn\tr@1\tr@3\tr@5\tmrr",
	}

	for _, r := range rows {
		lines = append(lines, fmt.Sprintf("%s\t%s\t%d\t%.2f\t%.2f\t%.2f\t%.3f",
			r.mode, r.scope, r.value.questions,
			r.value.share(r.value.recallAt1),
			r.value.share(r.value.recallAt3),
			r.value.share(r.value.recallAt5),
			r.value.mrr(),
		))
	}

	writer := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)

	for _, line := range lines {
		if _, err := fmt.Fprintln(writer, line); err != nil {
			return fmt.Errorf("write report: %w", err)
		}
	}

	if err := writer.Flush(); err != nil {
		return fmt.Errorf("flush report: %w", err)
	}

	return nil
}

func printMisses(out io.Writer, rows []row, byID map[string]question) error {
	for _, r := range rows {
		if r.scope != scopeAll || len(r.value.misses) == 0 {
			continue
		}

		if _, err := fmt.Fprintf(out, "\nnot found by %s (%d):\n", r.mode, len(r.value.misses)); err != nil {
			return fmt.Errorf("write misses: %w", err)
		}

		for _, id := range r.value.misses {
			if _, err := fmt.Fprintf(out, "  %s  %s\n", id, byID[id].Query); err != nil {
				return fmt.Errorf("write misses: %w", err)
			}
		}
	}

	return nil
}

func appendCSV(path, label string, at time.Time, rows []row) error {
	_, err := os.Stat(path)
	fresh := os.IsNotExist(err)

	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec
	if err != nil {
		return fmt.Errorf("open report: %w", err)
	}

	defer file.Close() //nolint:errcheck

	writer := csv.NewWriter(file)

	if fresh {
		header := []string{"date", "label", "config", "scope", "questions", "recall@1", "recall@3", "recall@5", "mrr"}
		if err := writer.Write(header); err != nil {
			return fmt.Errorf("write header: %w", err)
		}
	}

	stamp := at.Format(time.RFC3339)

	for _, r := range rows {
		record := []string{
			stamp,
			label,
			r.mode,
			r.scope,
			strconv.Itoa(r.value.questions),
			format(r.value.share(r.value.recallAt1)),
			format(r.value.share(r.value.recallAt3)),
			format(r.value.share(r.value.recallAt5)),
			format(r.value.mrr()),
		}

		if err := writer.Write(record); err != nil {
			return fmt.Errorf("write row: %w", err)
		}
	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		return fmt.Errorf("flush report: %w", err)
	}

	return nil
}

func format(value float64) string {
	return strconv.FormatFloat(value, 'f', 3, 64)
}
