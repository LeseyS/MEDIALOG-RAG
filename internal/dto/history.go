package dto

import "time"

type HistoryItemOut struct {
	QueryID   int
	Query     string
	Answer    string
	Degraded  bool
	Reason    string
	CreatedAt time.Time
}

type HistoryResponse struct {
	Items []HistoryItemResponse `json:"items"`
}

type HistoryItemResponse struct {
	QueryID   int    `json:"query_id"`
	Query     string `json:"query"`
	CreatedAt string `json:"created_at"`
	Answer    string `json:"answer,omitempty"`
	Degraded  bool   `json:"degraded"`
	Reason    string `json:"reason,omitempty"`
}

func NewHistoryItemResponse(item HistoryItemOut) HistoryItemResponse {
	return HistoryItemResponse{
		QueryID:   item.QueryID,
		Query:     item.Query,
		CreatedAt: item.CreatedAt.Format(time.RFC3339),
		Answer:    item.Answer,
		Degraded:  item.Degraded,
		Reason:    item.Reason,
	}
}

func NewHistoryResponse(items []HistoryItemOut) HistoryResponse {
	out := make([]HistoryItemResponse, 0, len(items))

	for _, item := range items {
		out = append(out, NewHistoryItemResponse(item))
	}

	return HistoryResponse{Items: out}
}
