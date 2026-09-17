package domain

type SearchParams struct {
	Vector         []float32
	Query          string
	CandidateLimit int
	TopK           int
	RRFConstant    float64
}

type ScoredKey struct {
	Key          string
	Score        float64
	ChunkOrdinal int
}
