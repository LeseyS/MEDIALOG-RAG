//go:build integration

package test

import (
	"strings"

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
	MaxQueryChars:  2000,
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

func scoredKeys(hits []domain.SectionHit) []string {
	keys := make([]string, 0, len(hits))
	for _, hit := range hits {
		keys = append(keys, hit.Key)
	}

	return keys
}

func (s *Suite) TestOwnVectorFindsItsOwnSectionFirst() {
	hits, err := s.repo.SearchSections(ctx, domain.SectionSearchParams{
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
	hits, err := s.repo.SearchSections(ctx, domain.SectionSearchParams{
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

	withText, err := s.repo.SearchSections(ctx, domain.SectionSearchParams{
		Vector:         vector,
		Query:          "пароль пользователя",
		CandidateLimit: candidateLimit,
		TopK:           topK,
		RRFConstant:    rrfConstant,
	})
	s.NoError(err)

	withoutText, err := s.repo.SearchSections(ctx, domain.SectionSearchParams{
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
	hits, err := s.repo.SearchSections(ctx, domain.SectionSearchParams{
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
	params := domain.SectionSearchParams{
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
		hits, err := s.repo.SearchSections(ctx, domain.SectionSearchParams{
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
	hits, err := s.repo.SearchSections(ctx, domain.SectionSearchParams{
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

func (s *Suite) TestSearchReportsTheMatchedChunk() {
	const longSection = "vts_templates_fields_mediafin_q"

	hits, err := s.repo.SearchSections(ctx, domain.SectionSearchParams{
		Vector:         s.chunkVector(longSection),
		CandidateLimit: candidateLimit,
		TopK:           topK,
		RRFConstant:    rrfConstant,
	})

	s.NoError(err)
	s.Equal(longSection, hits[0].Key)
	s.Zero(hits[0].ChunkOrdinal)

	section := s.section(longSection)

	chunks, err := s.repo.ChunksBySectionIDs(ctx, []int{section.ID})
	s.NoError(err)
	s.NotEmpty(chunks[section.ID])

	for i, chunk := range chunks[section.ID] {
		s.Equal(i, chunk.Ordinal, "chunks must come back ordered by ordinal")
		s.Equal(section.ID, chunk.SectionID)
		s.NotEmpty(chunk.Text)
	}

	window := domain.WindowAround(chunks[section.ID], hits[0].ChunkOrdinal, 6000)

	s.NotEmpty(window)
	s.LessOrEqual(len([]rune(window)), 6000)
	s.Less(len([]rune(window)), len([]rune(section.Markdown)))
}

func (s *Suite) TestWindowMergesOverlappingChunksWithoutRepeats() {
	section := s.section(keyPasswords)
	breadcrumbs := strings.Join(section.Breadcrumbs, " → ")

	chunks, err := s.repo.ChunksBySectionIDs(ctx, []int{section.ID})
	s.NoError(err)
	s.Greater(len(chunks[section.ID]), 1)

	window := domain.WindowAround(chunks[section.ID], 0, 100000)
	s.NotEmpty(window)

	seen := make(map[string]bool)

	for _, paragraph := range strings.Split(window, "\n\n") {
		s.False(seen[paragraph], "paragraph repeated in the window: %.60s", paragraph)
		seen[paragraph] = true
	}

	s.Equal(1, strings.Count(window, breadcrumbs),
		"the breadcrumb header of every chunk must be kept once")

	s.Contains(window, "SYS_PASSWORD_HISTORY")
	s.Contains(window, "SYS_PASSWORD_EXPIRY")
	s.Less(len([]rune(window)), len([]rune(section.Markdown))+len([]rune(breadcrumbs))+len(chunks[section.ID])*10)
}
