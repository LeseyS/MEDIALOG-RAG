package domain

import (
	"strings"
	"unicode/utf8"
)

const paragraphSeparator = "\n\n"

type Chunk struct {
	SectionID int
	Ordinal   int
	Text      string
}

func WindowAround(chunks []Chunk, ordinal, budget int) string {
	if budget <= 0 || len(chunks) == 0 {
		return ""
	}

	first := indexOfOrdinal(chunks, ordinal)
	last := first

	window := mergeChunks(chunks[first : last+1])
	if utf8.RuneCountInString(window) > budget {
		return string([]rune(window)[:budget])
	}

	for {
		grown := false

		if last+1 < len(chunks) {
			if candidate := mergeChunks(chunks[first : last+2]); utf8.RuneCountInString(candidate) <= budget {
				last, window, grown = last+1, candidate, true
			}
		}

		if first > 0 {
			if candidate := mergeChunks(chunks[first-1 : last+1]); utf8.RuneCountInString(candidate) <= budget {
				first, window, grown = first-1, candidate, true
			}
		}

		if !grown {
			return window
		}
	}
}

func mergeChunks(chunks []Chunk) string {
	seen := make(map[string]bool)
	paragraphs := make([]string, 0, len(chunks))

	for _, chunk := range chunks {
		for _, paragraph := range strings.Split(chunk.Text, paragraphSeparator) {
			paragraph = strings.TrimSpace(paragraph)
			if paragraph == "" || seen[paragraph] {
				continue
			}

			seen[paragraph] = true
			paragraphs = append(paragraphs, paragraph)
		}
	}

	return strings.Join(paragraphs, paragraphSeparator)
}

func indexOfOrdinal(chunks []Chunk, ordinal int) int {
	for i, chunk := range chunks {
		if chunk.Ordinal == ordinal {
			return i
		}
	}

	return 0
}
