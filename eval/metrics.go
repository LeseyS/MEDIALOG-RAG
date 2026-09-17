package main

const (
	styleVerbatim   = "verbatim"
	styleParaphrase = "paraphrase"

	scopeAll = "all"
)

type metric struct {
	questions     int
	recallAt1     int
	recallAt3     int
	recallAt5     int
	reciprocalSum float64
	misses        []string
}

func (m *metric) add(id string, rank int) {
	m.questions++

	if rank == 0 {
		m.misses = append(m.misses, id)

		return
	}

	if rank <= 1 {
		m.recallAt1++
	}

	if rank <= 3 {
		m.recallAt3++
	}

	if rank <= 5 {
		m.recallAt5++
	}

	m.reciprocalSum += 1 / float64(rank)
}

func (m metric) share(hits int) float64 {
	if m.questions == 0 {
		return 0
	}

	return float64(hits) / float64(m.questions)
}

func (m metric) mrr() float64 {
	if m.questions == 0 {
		return 0
	}

	return m.reciprocalSum / float64(m.questions)
}

func rankOf(keys, expected []string) int {
	wanted := make(map[string]bool, len(expected))
	for _, key := range expected {
		wanted[key] = true
	}

	for i, key := range keys {
		if wanted[key] {
			return i + 1
		}
	}

	return 0
}
