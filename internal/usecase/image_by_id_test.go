package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/internal/usecase"
)

func TestImageByIDReturnsKeyAndCaption(t *testing.T) {
	uc := usecase.New(newFake(), &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{})

	got, err := uc.ImageByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	if got.ID != 1 {
		t.Errorf("id = %d, want 1", got.ID)
	}

	if got.ImageKey != "log_01.png" {
		t.Errorf("image key = %q, want log_01.png", got.ImageKey)
	}

	if got.Caption != "подпись log_01.png" {
		t.Errorf("caption = %q", got.Caption)
	}
}

func TestImageByIDPropagatesErrors(t *testing.T) {
	tests := []struct {
		name  string
		id    int
		setup func(*fakePostgres)
		want  error
	}{
		{name: "unknown id", id: 999, setup: func(*fakePostgres) {}, want: domain.ErrNotFound},
		{name: "storage fails", id: 1, setup: func(f *fakePostgres) { f.imagesErr = errAdapter }, want: errAdapter},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			tt.setup(fake)

			_, err := usecase.New(fake, &fakeEmbedder{}, &fakeLLM{}, &fakePasswords{}).ImageByID(context.Background(), tt.id)
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
		})
	}
}
