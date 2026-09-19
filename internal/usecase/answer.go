package usecase

import (
	"context"
	"fmt"

	"github.com/rs/zerolog/log"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

func (uc *UseCase) Answer(ctx context.Context, query string, settings dto.AnswerSettingsIn) (dto.AnswerOut, error) {
	sections, err := uc.SearchSections(ctx, query, settings.Search)
	if err != nil {
		return dto.AnswerOut{}, fmt.Errorf("uc.SearchSections: %w", err)
	}

	if len(sections) > settings.MaxSections && settings.MaxSections > 0 {
		sections = sections[:settings.MaxSections]
	}

	out := dto.AnswerOut{Sections: sections}

	if len(sections) == 0 {
		out.Degraded = true
		out.Reason = "nothing found"

		return out, nil
	}

	if !settings.LLMEnabled {
		out.Degraded = true
		out.Reason = "llm disabled"

		return out, nil
	}

	contexts, err := uc.sectionContexts(ctx, sections, settings.ContextChars)
	if err != nil {
		return dto.AnswerOut{}, err
	}

	completion, err := uc.llm.Complete(ctx, systemPrompt, buildUserPrompt(query, sections, contexts))
	if err != nil {
		log.Warn().Err(err).Msg("usecase: llm unavailable, answering with search results only")

		out.Degraded = true
		out.Reason = domain.ErrLLMUnavailable.Error()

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
		Str("context", promptSize(sections, contexts)).
		Msg("llm")

	out.Answer = completion.Text
	out.Model = completion.Model
	out.PromptTokens = completion.PromptTokens
	out.CompletionTokens = completion.CompletionTokens

	return out, nil
}

func (uc *UseCase) sectionContexts(ctx context.Context, sections []dto.SearchSectionsOut, budget int) ([]string, error) {
	contexts := make([]string, len(sections))

	var long []int

	for i, section := range sections {
		if len([]rune(section.Markdown)) <= budget {
			contexts[i] = domain.MarkImages(section.Markdown, section.Images)

			continue
		}

		long = append(long, section.SectionID)
	}

	if len(long) == 0 {
		return contexts, nil
	}

	chunks, err := uc.postgres.ChunksBySectionIDs(ctx, long)
	if err != nil {
		return nil, fmt.Errorf("postgres.ChunksBySectionIDs: %w", err)
	}

	for i, section := range sections {
		if contexts[i] != "" {
			continue
		}

		window := domain.WindowAround(chunks[section.SectionID], section.ChunkOrdinal, budget)
		contexts[i] = domain.MarkImages(window, section.Images)
	}

	return contexts, nil
}
