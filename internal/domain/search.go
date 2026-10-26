package domain

import "sort"

type SectionSearchParams struct {
	Vector         []float32
	Query          string
	CandidateLimit int
	TopK           int
	RRFConstant    float64
}

type SectionHit struct {
	Key          string
	Score        float64
	ChunkOrdinal int
}

func FuseByRank(lists [][]SectionHit, weights []float64, rrfConstant float64, topK int) []SectionHit {
	if rrfConstant <= 0 || topK <= 0 {
		return nil
	}

	scores := make(map[string]float64)
	bestRank := make(map[string]int)
	ordinals := make(map[string]int)

	for i, list := range lists {
		weight := 1.0
		if i < len(weights) {
			weight = weights[i]
		}

		for j, hit := range list {
			rank := j + 1
			scores[hit.Key] += weight / (rrfConstant + float64(rank))

			if best, seen := bestRank[hit.Key]; !seen || rank < best {
				bestRank[hit.Key] = rank
				ordinals[hit.Key] = hit.ChunkOrdinal
			}
		}
	}

	fused := make([]SectionHit, 0, len(scores))
	for key, score := range scores {
		fused = append(fused, SectionHit{Key: key, Score: score, ChunkOrdinal: ordinals[key]})
	}

	sort.Slice(fused, func(i, j int) bool {
		if fused[i].Score != fused[j].Score {
			return fused[i].Score > fused[j].Score
		}

		return fused[i].Key < fused[j].Key
	})

	if len(fused) > topK {
		fused = fused[:topK]
	}

	return fused
}
