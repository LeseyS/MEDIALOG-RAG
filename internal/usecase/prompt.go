package usecase

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
)

const systemPrompt = `Ты помощник по справке медицинской информационной системы МЕДИАЛОГ.

Отвечай только по приведённым фрагментам справки. Если ответа в них нет, прямо скажи,
что в справке этого не нашлось, и перечисли разделы, которые ближе всего к вопросу.
Не придумывай названия пунктов меню, параметров, кнопок и системных параметров,
которых нет во фрагментах.

Во фрагментах встречаются пометки вида [рисунок 8387: подпись] — это скриншот справки.
Если фрагмент, по которому ты пишешь шаг, содержит такую пометку, **обязательно** поставь
в конце этого шага ссылку [рисунок 8387] — читателю нужно видеть, куда нажимать.
Номера бери только из фрагментов, не выдумывай и не переписывай подписи.

Отвечай по-русски, коротко и по делу, шагами, если это инструкция.
В конце обязательно перечисли использованные разделы списком в формате:
— Название раздела (ссылка)`

func buildUserPrompt(query string, sections []dto.SearchSectionsOut, contexts []string) string {
	var prompt strings.Builder

	prompt.WriteString("Вопрос: ")
	prompt.WriteString(query)
	prompt.WriteString("\n\nФрагменты справки:\n")

	for i, section := range sections {
		prompt.WriteString("\n[")
		prompt.WriteString(strconv.Itoa(i + 1))
		prompt.WriteString("] ")
		prompt.WriteString(section.Title)
		prompt.WriteString("\nПуть: ")
		prompt.WriteString(strings.Join(section.Breadcrumbs, " → "))
		prompt.WriteString("\nСсылка: ")
		prompt.WriteString(section.ChmLink)
		prompt.WriteString("\n")
		prompt.WriteString(contexts[i])
		prompt.WriteString("\n")
	}

	return prompt.String()
}

func promptSize(sections []dto.SearchSectionsOut, contexts []string) string {
	total := 0
	for _, context := range contexts {
		total += len([]rune(context))
	}

	return fmt.Sprintf("%d sections, %d chars", len(sections), total)
}
