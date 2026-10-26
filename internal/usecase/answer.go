package usecase

import (
	"context"
	"fmt"
	"unicode/utf8"

	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

const (
	reasonNothingFound = "nothing found"
	reasonLLMDisabled  = "llm disabled"
)

func (uc *UseCase) Answer(ctx context.Context, query string, settings dto.AnswerSettingsIn) (dto.AnswerOut, error) {
	sections, err := uc.SearchSections(ctx, query, settings.Search)
	if err != nil {
		return dto.AnswerOut{}, err
	}

	out := dto.AnswerOut{Sections: sections}

	switch {
	case len(sections) == 0:
		out.Degraded, out.Reason = true, reasonNothingFound

		return out, nil
	case !settings.LLMEnabled:
		out.Degraded, out.Reason = true, reasonLLMDisabled

		return out, nil
	}

	contexts, err := uc.sectionContexts(ctx, sections, settings.ContextChars)
	if err != nil {
		return dto.AnswerOut{}, err
	}

	completion, err := uc.llm.Complete(ctx, systemPrompt, buildUserPrompt(query, sections, contexts))
	if err != nil {
		log.Warn().Err(err).Msg("usecase: llm unavailable, answering with search results only")

		out.Degraded, out.Reason = true, domain.ErrLLMUnavailable.Error()

		return out, nil
	}

	if completion.Truncated {
		log.Warn().Str("model", completion.Model).Msg("usecase: the answer was cut by the token limit")
	}

	log.Info().
		Str("model", completion.Model).
		Int("prompt_tokens", completion.PromptTokens).
		Int("completion_tokens", completion.CompletionTokens).
		Int("reasoning_tokens", completion.ReasoningTokens).
		Float64("cost", completion.Cost).
		Int("context_chars", totalChars(contexts)).
		Msg("llm")

	out.Answer = completion.Text
	out.Model = completion.Model
	out.PromptTokens = completion.PromptTokens
	out.CompletionTokens = completion.CompletionTokens

	return out, nil
}

func (uc *UseCase) sectionContexts(ctx context.Context, sections []dto.SectionHitOut, budget int) ([]string, error) {
	var long []int

	for _, section := range sections {
		if utf8.RuneCountInString(section.Markdown) > budget {
			long = append(long, section.SectionID)
		}
	}

	var chunks map[int][]domain.Chunk

	if len(long) > 0 {
		var err error

		chunks, err = uc.postgres.ChunksBySectionIDs(ctx, long)
		if err != nil {
			return nil, fmt.Errorf("postgres.ChunksBySectionIDs: %w", err)
		}
	}

	contexts := make([]string, 0, len(sections))

	for _, section := range sections {
		text := section.Markdown
		if utf8.RuneCountInString(text) > budget {
			text = domain.WindowAround(chunks[section.SectionID], section.ChunkOrdinal, budget)
		}

		contexts = append(contexts, domain.MarkImages(text, section.Images))
	}

	return contexts, nil
}

func totalChars(texts []string) int {
	total := 0
	for _, text := range texts {
		total += utf8.RuneCountInString(text)
	}

	return total
}
