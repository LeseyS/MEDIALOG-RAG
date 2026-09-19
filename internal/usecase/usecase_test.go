package usecase_test

import (
	"context"
	"errors"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
)

var errAdapter = errors.New("adapter failure")

type fakePostgres struct {
	sections     map[string]domain.Section
	images       map[int][]domain.Image
	sectionsErr  error
	imagesErr    error
	requestedIDs [][]int
	requestedKey []string
	pingErr      error
	saved        []domain.QueryLog
	saveErr      error
	feedback     []domain.Feedback
	deleted      []int
	feedbackErr  error
	chunks       map[int][]domain.Chunk
	chunksErr    error
	scored       []domain.ScoredKey
	searchErr    error
	searchParams []domain.SearchParams
}

type fakeLLM struct {
	completion domain.Completion
	err        error
	system     string
	user       string
	calls      int
}

func (f *fakeLLM) Complete(_ context.Context, system, user string) (domain.Completion, error) {
	f.calls++
	f.system = system
	f.user = user

	if f.err != nil {
		return domain.Completion{}, f.err
	}

	return f.completion, nil
}

type fakeEmbedder struct {
	vector    []float32
	err       error
	texts     []string
	info      domain.EmbedderInfo
	healthErr error
}

func (f *fakeEmbedder) Health(_ context.Context) (domain.EmbedderInfo, error) {
	return f.info, f.healthErr
}

func (f *fakeEmbedder) EmbedQueries(_ context.Context, texts []string) ([][]float32, error) {
	f.texts = append(f.texts, texts...)

	if f.err != nil {
		return nil, f.err
	}

	out := make([][]float32, 0, len(texts))
	for range texts {
		out = append(out, f.vector)
	}

	return out, nil
}

func (f *fakeEmbedder) EmbedQuery(_ context.Context, text string) ([]float32, error) {
	f.texts = append(f.texts, text)

	return f.vector, f.err
}

func (f *fakePostgres) SectionByKey(_ context.Context, key string) (domain.Section, error) {
	f.requestedKey = append(f.requestedKey, key)

	if f.sectionsErr != nil {
		return domain.Section{}, f.sectionsErr
	}

	section, ok := f.sections[key]
	if !ok {
		return domain.Section{}, domain.ErrNotFound
	}

	return section, nil
}

func (f *fakePostgres) SectionsByKeys(_ context.Context, keys []string) ([]domain.Section, error) {
	if f.sectionsErr != nil {
		return nil, f.sectionsErr
	}

	found := make([]domain.Section, 0, len(keys))
	for _, key := range keys {
		if section, ok := f.sections[key]; ok {
			found = append(found, section)
		}
	}

	reversed := make([]domain.Section, 0, len(found))
	for i := len(found) - 1; i >= 0; i-- {
		reversed = append(reversed, found[i])
	}

	return reversed, nil
}

func (f *fakePostgres) ImagesBySectionIDs(_ context.Context, ids []int) (map[int][]domain.Image, error) {
	f.requestedIDs = append(f.requestedIDs, ids)

	if f.imagesErr != nil {
		return nil, f.imagesErr
	}

	result := make(map[int][]domain.Image, len(ids))
	for _, id := range ids {
		if images, ok := f.images[id]; ok {
			result[id] = images
		}
	}

	return result, nil
}

func (f *fakePostgres) ChunksBySectionIDs(_ context.Context, sectionIDs []int) (map[int][]domain.Chunk, error) {
	if f.chunksErr != nil {
		return nil, f.chunksErr
	}

	out := make(map[int][]domain.Chunk, len(sectionIDs))

	for _, id := range sectionIDs {
		if chunks, ok := f.chunks[id]; ok {
			out[id] = chunks
		}
	}

	return out, nil
}

func (f *fakePostgres) SaveQuery(_ context.Context, entry domain.QueryLog) (int, error) {
	f.saved = append(f.saved, entry)

	if f.saveErr != nil {
		return 0, f.saveErr
	}

	return len(f.saved), nil
}

func (f *fakePostgres) SaveFeedback(_ context.Context, feedback domain.Feedback) error {
	f.feedback = append(f.feedback, feedback)

	return f.feedbackErr
}

func (f *fakePostgres) DeleteFeedback(_ context.Context, queryID int) error {
	f.deleted = append(f.deleted, queryID)

	return f.feedbackErr
}

func (f *fakePostgres) Ping(_ context.Context) error {
	return f.pingErr
}

func (f *fakePostgres) ImageByID(_ context.Context, id int) (domain.Image, error) {
	if f.imagesErr != nil {
		return domain.Image{}, f.imagesErr
	}

	for _, images := range f.images {
		for _, image := range images {
			if image.ID == id {
				return image, nil
			}
		}
	}

	return domain.Image{}, domain.ErrNotFound
}

func (f *fakePostgres) SearchSections(_ context.Context, params domain.SearchParams) ([]domain.ScoredKey, error) {
	f.searchParams = append(f.searchParams, params)

	if f.searchErr != nil {
		return nil, f.searchErr
	}

	return f.scored, nil
}

func section(id int, key, title string) domain.Section {
	return domain.Section{
		ID:          id,
		Key:         key,
		Title:       title,
		Breadcrumbs: []string{"АДМИНИСТРИРОВАНИЕ", title},
		Markdown:    "текст раздела " + key,
		SourcePath:  key + ".htm",
		ChmLink:     "ms-its:MEDIALOG.chm::/" + key + ".htm",
		Version:     "V082025",
	}
}

func image(id int, key string, ordinal int) domain.Image {
	return domain.Image{
		ID:         id,
		ImageKey:   key,
		StoredPath: "images/" + key,
		Caption:    "подпись " + key,
		Ordinal:    ordinal,
	}
}

func newFake() *fakePostgres {
	return &fakePostgres{
		sections: map[string]domain.Section{
			"passwords": section(7, "passwords", "Настройка паролей"),
			"actionlog": section(2, "actionlog", "Протоколирование действий"),
			"access":    section(136, "access", "Разграничение доступа"),
		},
		images: map[int][]domain.Image{
			2:   {image(1, "log_01.png", 0), image(2, "log_02.png", 1)},
			136: {image(3, "access_01.png", 0)},
		},
	}
}
