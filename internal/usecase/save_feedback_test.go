package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/dto"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

func boolPtr(value bool) *bool {
	return &value
}

func TestSaveFeedbackStoresTheRating(t *testing.T) {
	tests := []struct {
		name    string
		in      dto.FeedbackIn
		want    domain.Feedback
		wantErr bool
	}{
		{
			name: "helpful",
			in:   dto.FeedbackIn{QueryID: 42, UserID: 7, Helpful: boolPtr(true)},
			want: domain.Feedback{QueryID: 42, UserID: 7, Helpful: true},
		},
		{
			name: "not helpful with a comment",
			in:   dto.FeedbackIn{QueryID: 42, UserID: 7, Helpful: boolPtr(false), Comment: "описан старый интерфейс"},
			want: domain.Feedback{QueryID: 42, UserID: 7, Helpful: false, Comment: "описан старый интерфейс"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()

			if err := usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{}).SaveFeedback(context.Background(), tt.in); err != nil {
				t.Fatalf("want no error, got %v", err)
			}

			if len(fake.feedback) != 1 {
				t.Fatalf("saved %d ratings, want 1", len(fake.feedback))
			}

			if fake.feedback[0] != tt.want {
				t.Errorf("saved = %+v, want %+v", fake.feedback[0], tt.want)
			}

			if len(fake.deleted) != 0 {
				t.Errorf("deleted %v, want nothing removed", fake.deleted)
			}
		})
	}
}

func TestSaveFeedbackRemovesTheRatingWhenHelpfulIsMissing(t *testing.T) {
	fake := newFake()

	err := usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{}).
		SaveFeedback(context.Background(), dto.FeedbackIn{QueryID: 42, UserID: 7, Comment: "останется без оценки"})
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if len(fake.deleted) != 1 || fake.deleted[0] != 42 {
		t.Errorf("deleted = %v, want the rating of query 42 removed", fake.deleted)
	}

	if len(fake.feedback) != 0 {
		t.Errorf("saved = %+v, want nothing stored", fake.feedback)
	}
}

func TestSaveFeedbackRejectsQueriesOfOthers(t *testing.T) {
	tests := []struct {
		name string
		in   dto.FeedbackIn
	}{
		{name: "zero query id", in: dto.FeedbackIn{QueryID: 0, UserID: 7, Helpful: boolPtr(true)}},
		{name: "unknown query", in: dto.FeedbackIn{QueryID: 99, UserID: 7, Helpful: boolPtr(true)}},
		{name: "query of another user", in: dto.FeedbackIn{QueryID: 42, UserID: 8, Helpful: boolPtr(true)}},
		{name: "removing a rating of another user", in: dto.FeedbackIn{QueryID: 42, UserID: 8}},
		{name: "anonymous request", in: dto.FeedbackIn{QueryID: 42, Helpful: boolPtr(true)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()

			err := usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{}).SaveFeedback(context.Background(), tt.in)
			if !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("error = %v, want %v", err, domain.ErrNotFound)
			}

			if len(fake.feedback) != 0 || len(fake.deleted) != 0 {
				t.Errorf("storage was touched: saved %v, deleted %v", fake.feedback, fake.deleted)
			}
		})
	}
}

func TestSaveFeedbackPropagatesStorageFailures(t *testing.T) {
	tests := []struct {
		name string
		in   dto.FeedbackIn
	}{
		{name: "save fails", in: dto.FeedbackIn{QueryID: 42, UserID: 7, Helpful: boolPtr(true)}},
		{name: "delete fails", in: dto.FeedbackIn{QueryID: 42, UserID: 7}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.feedbackErr = errAdapter

			err := usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{}).SaveFeedback(context.Background(), tt.in)
			if !errors.Is(err, errAdapter) {
				t.Errorf("error = %v, want wrapped adapter failure", err)
			}
		})
	}
}

func TestRecordQueryReturnsTheStoredID(t *testing.T) {
	fake := newFake()

	uc := usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{})

	first := uc.RecordQuery(context.Background(), dto.QueryLogIn{Kind: domain.QueryKindSearch, Query: "пароль"})
	second := uc.RecordQuery(context.Background(), dto.QueryLogIn{Kind: domain.QueryKindSearch, Query: "роли"})

	if first == 0 || second == 0 || first == second {
		t.Errorf("ids = %d and %d, want two different non-zero values", first, second)
	}

	fake.saveErr = errAdapter

	if id := uc.RecordQuery(context.Background(), dto.QueryLogIn{Kind: domain.QueryKindSearch}); id != 0 {
		t.Errorf("id = %d, want 0 when storage fails", id)
	}
}
