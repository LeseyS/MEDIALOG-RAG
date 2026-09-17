package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/rs/zerolog/log"
)

const rewriteSystemPrompt = `Ты помогаешь искать по справке медицинской информационной системы МЕДИАЛОГ.

Сотрудники спрашивают бытовым языком, а справка написана терминами вендора:
«врач в отпуске» там называется «исключительные события в расписании»,
«собрать запрос мышкой» — «визуальный конструктор запросов»,
«что выдать сотруднику» — «права доступа пользователя».

Перепиши вопрос в короткие поисковые запросы терминами справки.
Выводи только запросы, по одному в строке, без нумерации, кавычек и пояснений.`

const rewriteMarkers = "-–—*•0123456789.) \t\"«»"

func (uc *UseCase) rewriteQuery(ctx context.Context, query string, variants int) []string {
	if variants <= 0 {
		return nil
	}

	user := fmt.Sprintf("Вопрос: %s\n\nДай %d запроса.", query, variants)

	completion, err := uc.llm.Complete(ctx, rewriteSystemPrompt, user)
	if err != nil {
		log.Warn().Err(err).Msg("usecase: query rewrite failed, searching by the original question")

		return nil
	}

	return parseRewrites(completion.Text, query, variants)
}

func parseRewrites(text, query string, variants int) []string {
	seen := map[string]bool{strings.ToLower(query): true}

	out := make([]string, 0, variants)

	for _, line := range strings.Split(text, "\n") {
		line = strings.Trim(line, rewriteMarkers)
		line = strings.TrimSpace(line)

		if line == "" || len([]rune(line)) > 200 {
			continue
		}

		if seen[strings.ToLower(line)] {
			continue
		}

		seen[strings.ToLower(line)] = true

		out = append(out, line)

		if len(out) == variants {
			break
		}
	}

	return out
}
