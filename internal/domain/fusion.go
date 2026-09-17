package domain

import "sort"

func FuseByRank(lists [][]ScoredKey, weights []float64, rrfConstant float64, topK int) []ScoredKey {
	if rrfConstant <= 0 || topK <= 0 {
		return nil
	}

	scores := make(map[string]float64)
	ordinals := make(map[string]int)
	bestRank := make(map[string]int)

	for i, list := range lists {
		weight := 1.0
		if i < len(weights) {
			weight = weights[i]
		}

		for j, hit := range list {
			rank := j + 1
			scores[hit.Key] += weight / (rrfConstant + float64(rank))

			if current, seen := bestRank[hit.Key]; !seen || rank < current {
				bestRank[hit.Key] = rank
				ordinals[hit.Key] = hit.ChunkOrdinal
			}
		}
	}

	fused := make([]ScoredKey, 0, len(scores))
	for key, score := range scores {
		fused = append(fused, ScoredKey{Key: key, Score: score, ChunkOrdinal: ordinals[key]})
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
