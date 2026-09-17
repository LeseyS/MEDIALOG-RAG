package domain

import "strings"

const chunkSeparator = "\n\n"

type Chunk struct {
	ID        int
	SectionID int
	Ordinal   int
	Text      string
}

func WindowAround(chunks []Chunk, ordinal, budget int) string {
	if budget <= 0 || len(chunks) == 0 {
		return ""
	}

	center := indexOfOrdinal(chunks, ordinal)
	first, last := center, center

	window := mergeChunks(chunks[first : last+1])
	if len([]rune(window)) > budget {
		return string([]rune(window)[:budget])
	}

	for {
		grown := false

		if next := last + 1; next < len(chunks) {
			if candidate := mergeChunks(chunks[first : next+1]); len([]rune(candidate)) <= budget {
				last, window, grown = next, candidate, true
			}
		}

		if prev := first - 1; prev >= 0 {
			if candidate := mergeChunks(chunks[prev : last+1]); len([]rune(candidate)) <= budget {
				first, window, grown = prev, candidate, true
			}
		}

		if !grown {
			return window
		}
	}
}

func mergeChunks(chunks []Chunk) string {
	seen := make(map[string]bool)
	parts := make([]string, 0, len(chunks))

	for _, chunk := range chunks {
		for _, paragraph := range strings.Split(chunk.Text, chunkSeparator) {
			paragraph = strings.TrimSpace(paragraph)

			if paragraph == "" || seen[paragraph] {
				continue
			}

			seen[paragraph] = true

			parts = append(parts, paragraph)
		}
	}

	return strings.Join(parts, chunkSeparator)
}

func indexOfOrdinal(chunks []Chunk, ordinal int) int {
	for i, chunk := range chunks {
		if chunk.Ordinal == ordinal {
			return i
		}
	}

	return 0
}
