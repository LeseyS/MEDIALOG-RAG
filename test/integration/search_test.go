//go:build integration

package test

import (
	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

const (
	rrfConstant    = 60.0
	candidateLimit = 50
	topK           = 5
)

var searchSettings = dto.SearchSettingsIn{
	CandidateLimit: candidateLimit,
	TopK:           topK,
	RRFConstant:    rrfConstant,
}

func (s *Suite) chunkVector(key string) []float32 {
	var vector []float32

	err := s.pool.QueryRow(ctx, `select translate(embedding::text, '[]', '{}')::real[]
		from chunks
		where section_id = (select id from sections where section_key = $1)
		order by ordinal
		limit 1`, key).Scan(&vector)

	s.NoError(err)
	s.Len(vector, 1024)

	return vector
}

func scoredKeys(hits []domain.ScoredKey) []string {
	keys := make([]string, 0, len(hits))
	for _, hit := range hits {
		keys = append(keys, hit.Key)
	}

	return keys
}

func (s *Suite) TestOwnVectorFindsItsOwnSectionFirst() {
	hits, err := s.repo.SearchSections(ctx, domain.SearchParams{
		Vector:         s.chunkVector(keyPasswords),
		CandidateLimit: candidateLimit,
		TopK:           topK,
		RRFConstant:    rrfConstant,
	})

	s.NoError(err)
	s.Len(hits, topK)
	s.Equal(keyPasswords, hits[0].Key)
	s.InDelta(1.0/(rrfConstant+1), hits[0].Score, 1e-9)
}

func (s *Suite) TestFullTextSearchRunsWithoutVector() {
	hits, err := s.repo.SearchSections(ctx, domain.SearchParams{
		Query:          "пароль пользователя",
		CandidateLimit: candidateLimit,
		TopK:           topK,
		RRFConstant:    rrfConstant,
	})

	s.NoError(err)
	s.NotEmpty(hits)
	s.Contains(scoredKeys(hits), keyPasswords)
}

func (s *Suite) TestQueryTextIsIgnoredWhenVectorIsGiven() {
	vector := s.chunkVector(keyPasswords)

	withText, err := s.repo.SearchSections(ctx, domain.SearchParams{
		Vector:         vector,
		Query:          "пароль пользователя",
		CandidateLimit: candidateLimit,
		TopK:           topK,
		RRFConstant:    rrfConstant,
	})
	s.NoError(err)

	withoutText, err := s.repo.SearchSections(ctx, domain.SearchParams{
		Vector:         vector,
		CandidateLimit: candidateLimit,
		TopK:           topK,
		RRFConstant:    rrfConstant,
	})
	s.NoError(err)

	s.Equal(withoutText, withText, "full-text branch must not take part in ranking while a vector is given")
	s.Equal(keyPasswords, withText[0].Key)
	s.InDelta(1.0/(rrfConstant+1), withText[0].Score, 1e-9)
}

func (s *Suite) TestResultsAreRankedAndUnique() {
	hits, err := s.repo.SearchSections(ctx, domain.SearchParams{
		Vector:         s.chunkVector(keyActionLog),
		Query:          "протоколирование действий пользователей",
		CandidateLimit: candidateLimit,
		TopK:           topK,
		RRFConstant:    rrfConstant,
	})

	s.NoError(err)
	s.Len(hits, topK)

	seen := make(map[string]bool, len(hits))

	for i, hit := range hits {
		s.False(seen[hit.Key], "section %q returned twice", hit.Key)
		seen[hit.Key] = true

		s.Positive(hit.Score)

		if i > 0 {
			s.GreaterOrEqual(hits[i-1].Score, hit.Score, "scores must not grow down the list")
		}
	}
}

func (s *Suite) TestRankingIsStableBetweenRuns() {
	params := domain.SearchParams{
		Vector:         s.chunkVector(keyPasswords),
		Query:          "пароль пользователя",
		CandidateLimit: candidateLimit,
		TopK:           topK,
		RRFConstant:    rrfConstant,
	}

	first, err := s.repo.SearchSections(ctx, params)
	s.NoError(err)

	second, err := s.repo.SearchSections(ctx, params)
	s.NoError(err)

	s.Equal(first, second)
}

func (s *Suite) TestTopKLimitsTheResult() {
	for _, want := range []int{1, 3, 10} {
		hits, err := s.repo.SearchSections(ctx, domain.SearchParams{
			Query:          "пароль пользователя",
			CandidateLimit: candidateLimit,
			TopK:           want,
			RRFConstant:    rrfConstant,
		})

		s.NoError(err)
		s.LessOrEqual(len(hits), want)
	}
}

func (s *Suite) TestUnknownWordsReturnNothing() {
	hits, err := s.repo.SearchSections(ctx, domain.SearchParams{
		Query:          "zzzq wwwq",
		CandidateLimit: candidateLimit,
		TopK:           topK,
		RRFConstant:    rrfConstant,
	})

	s.NoError(err)
	s.Empty(hits)
}

func (s *Suite) TestSearchDegradesToFullTextWhenEmbedderIsOffline() {
	sections, err := s.useCase.SearchSections(ctx, "пароль пользователя", searchSettings)

	s.NoError(err)
	s.NotEmpty(sections)

	keys := make([]string, 0, len(sections))

	for _, section := range sections {
		keys = append(keys, section.Key)

		s.NotEmpty(section.Title)
		s.NotEmpty(section.Markdown)
		s.NotEmpty(section.Breadcrumbs)
		s.Positive(section.Score)
	}

	s.Contains(keys, keyPasswords)
}

func (s *Suite) TestSearchRejectsBadInput() {
	_, err := s.useCase.SearchSections(ctx, "   ", searchSettings)
	s.ErrorIs(err, domain.ErrEmptyQuery)

	_, err = s.useCase.SearchSections(ctx, "пароль", dto.SearchSettingsIn{})
	s.ErrorIs(err, domain.ErrInvalidSearchSettings)
}
