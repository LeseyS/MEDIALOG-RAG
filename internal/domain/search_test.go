package domain_test

import (
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

func keysOf(hits []domain.SectionHit) []string {
	out := make([]string, 0, len(hits))
	for _, hit := range hits {
		out = append(out, hit.Key)
	}

	return out
}

func TestFuseByRankRewardsSectionsFoundBySeveralQueries(t *testing.T) {
	lists := [][]domain.SectionHit{
		{{Key: "access"}, {Key: "passwords"}, {Key: "actionlog"}},
		{{Key: "passwords"}, {Key: "roles"}, {Key: "access"}},
	}

	got := domain.FuseByRank(lists, nil, 60, 5)

	if keysOf(got)[0] != "passwords" {
		t.Errorf("order = %q, want the section ranked high by both queries first", keysOf(got))
	}

	if len(got) != 4 {
		t.Errorf("sections = %d, want every distinct key", len(got))
	}
}

func TestFuseByRankKeepsTheOrdinalOfTheBestRank(t *testing.T) {
	lists := [][]domain.SectionHit{
		{{Key: "other"}, {Key: "passwords", ChunkOrdinal: 9}},
		{{Key: "passwords", ChunkOrdinal: 3}},
	}

	got := domain.FuseByRank(lists, nil, 60, 5)

	if got[0].Key != "passwords" || got[0].ChunkOrdinal != 3 {
		t.Errorf("first = %+v, want passwords with the ordinal of its best rank", got[0])
	}
}

func TestFuseByRankLimitsAndStaysDeterministic(t *testing.T) {
	lists := [][]domain.SectionHit{
		{{Key: "b"}, {Key: "a"}, {Key: "c"}},
		{{Key: "c"}, {Key: "a"}, {Key: "b"}},
	}

	first := domain.FuseByRank(lists, nil, 60, 2)
	second := domain.FuseByRank(lists, nil, 60, 2)

	if len(first) != 2 {
		t.Fatalf("sections = %d, want 2", len(first))
	}

	if keysOf(first)[0] != keysOf(second)[0] || keysOf(first)[1] != keysOf(second)[1] {
		t.Errorf("order changed between runs: %q and %q", keysOf(first), keysOf(second))
	}

	if keysOf(first)[0] != "b" || keysOf(first)[1] != "c" {
		t.Errorf("order = %q, want equal scores broken by key", keysOf(first))
	}
}

func TestFuseByRankPrefersOneFirstPlaceOverTwoSeconds(t *testing.T) {
	lists := [][]domain.SectionHit{
		{{Key: "first"}, {Key: "middle"}, {Key: "last"}},
		{{Key: "last"}, {Key: "middle"}, {Key: "first"}},
	}

	got := domain.FuseByRank(lists, nil, 60, 3)

	if keysOf(got)[2] != "middle" {
		t.Errorf("order = %q, want the twice-second section last: 1/61 + 1/63 is above 2/62", keysOf(got))
	}
}

func TestFuseByRankGivesTheOriginalQueryMoreWeight(t *testing.T) {
	lists := [][]domain.SectionHit{
		{{Key: "original"}, {Key: "shared"}},
		{{Key: "shared"}, {Key: "rewritten"}},
		{{Key: "shared"}, {Key: "rewritten"}},
	}

	equal := domain.FuseByRank(lists, nil, 60, 3)
	if indexOf(keysOf(equal), "rewritten") > indexOf(keysOf(equal), "original") {
		t.Errorf("equal weights = %q, want two rewrites to outvote the original", keysOf(equal))
	}

	weighted := domain.FuseByRank(lists, []float64{1, 0.2, 0.2}, 60, 3)
	if indexOf(keysOf(weighted), "original") > indexOf(keysOf(weighted), "rewritten") {
		t.Errorf("weighted = %q, want the original query to outweigh two rewrites", keysOf(weighted))
	}
}

func TestFuseByRankRejectsBadSettings(t *testing.T) {
	lists := [][]domain.SectionHit{{{Key: "a"}}}

	if got := domain.FuseByRank(lists, nil, 0, 5); got != nil {
		t.Errorf("fused = %v, want nothing without an rrf constant", got)
	}

	if got := domain.FuseByRank(lists, nil, 60, 0); got != nil {
		t.Errorf("fused = %v, want nothing without a limit", got)
	}
}

func indexOf(keys []string, want string) int {
	for i, key := range keys {
		if key == want {
			return i
		}
	}

	return len(keys)
}
