package domain_test

import (
	"strings"
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

func chunks(sizes ...int) []domain.Chunk {
	out := make([]domain.Chunk, 0, len(sizes))

	for i, size := range sizes {
		out = append(out, domain.Chunk{
			ID:        i + 1,
			SectionID: 7,
			Ordinal:   i,
			Text:      strings.Repeat(string(rune('а'+i)), size),
		})
	}

	return out
}

func TestWindowAroundGrowsInBothDirections(t *testing.T) {
	tests := []struct {
		name    string
		sizes   []int
		ordinal int
		budget  int
		want    []int
	}{
		{
			name:    "everything fits",
			sizes:   []int{100, 100, 100},
			ordinal: 1,
			budget:  1000,
			want:    []int{0, 1, 2},
		},
		{
			name:    "only the matched chunk fits",
			sizes:   []int{100, 100, 100},
			ordinal: 1,
			budget:  150,
			want:    []int{1},
		},
		{
			name:    "the next chunk is taken before the previous one",
			sizes:   []int{100, 100, 100},
			ordinal: 1,
			budget:  202,
			want:    []int{1, 2},
		},
		{
			name:    "window at the first chunk grows forward only",
			sizes:   []int{100, 100, 100},
			ordinal: 0,
			budget:  202,
			want:    []int{0, 1},
		},
		{
			name:    "window at the last chunk grows backwards only",
			sizes:   []int{100, 100, 100},
			ordinal: 2,
			budget:  202,
			want:    []int{1, 2},
		},
		{
			name:    "unknown ordinal falls back to the first chunk",
			sizes:   []int{100, 100},
			ordinal: 42,
			budget:  100,
			want:    []int{0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			all := chunks(tt.sizes...)

			got := domain.WindowAround(all, tt.ordinal, tt.budget)

			for _, index := range tt.want {
				if !strings.Contains(got, all[index].Text) {
					t.Errorf("chunk %d is missing from the window", index)
				}
			}

			if parts := strings.Split(got, "\n\n"); len(parts) != len(tt.want) {
				t.Errorf("window has %d chunks, want %d", len(parts), len(tt.want))
			}

			if len([]rune(got)) > tt.budget {
				t.Errorf("window is %d runes, over the budget of %d", len([]rune(got)), tt.budget)
			}
		})
	}
}

func TestWindowAroundCutsAChunkThatIsBiggerThanTheBudget(t *testing.T) {
	got := domain.WindowAround(chunks(1000), 0, 300)

	if len([]rune(got)) != 300 {
		t.Errorf("window is %d runes, want exactly the budget of 300", len([]rune(got)))
	}
}

func TestWindowAroundHandlesEmptyInput(t *testing.T) {
	if got := domain.WindowAround(nil, 0, 100); got != "" {
		t.Errorf("window = %q, want empty", got)
	}

	if got := domain.WindowAround(chunks(10), 0, 0); got != "" {
		t.Errorf("window = %q, want empty", got)
	}
}
