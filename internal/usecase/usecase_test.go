package usecase_test

import (
	"context"
	"errors"
	"time"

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
	users        map[string]domain.User
	sessions     map[string]domain.Session
	userErr      error
	sessionErr   error
	chunks       map[int][]domain.Chunk
	chunksErr    error
	scored       []domain.ScoredKey
	searchErr    error
	searchParams []domain.SearchParams
	planfix      fakePlanfix
	owners       map[int]int
	ownersErr    error
	closed       []int
}

type fakePlanfix struct {
	hashes       map[int]string
	hashesModel  string
	hashesErr    error
	tasks        []domain.PlanfixTask
	chunks       []domain.PlanfixChunk
	saveErr      error
	transactions int
	inside       bool
	outsideSaves int
	found        []domain.ScoredPlanfixTask
	searchErr    error
	searchParams []domain.PlanfixSearchParams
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
	batches   []int
}

func (f *fakeEmbedder) Health(_ context.Context) (domain.EmbedderInfo, error) {
	return f.info, f.healthErr
}

func (f *fakeEmbedder) EmbedQueries(_ context.Context, texts []string) ([][]float32, error) {
	f.texts = append(f.texts, texts...)
	f.batches = append(f.batches, len(texts))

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

func (f *fakePostgres) CreateUser(_ context.Context, email, passwordHash string) (domain.User, error) {
	if f.userErr != nil {
		return domain.User{}, f.userErr
	}

	if _, taken := f.users[email]; taken {
		return domain.User{}, domain.ErrEmailTaken
	}

	user := domain.User{ID: len(f.users) + 1, Email: email, PasswordHash: passwordHash}
	f.users[email] = user

	return user, nil
}

func (f *fakePostgres) UserByEmail(_ context.Context, email string) (domain.User, error) {
	if f.userErr != nil {
		return domain.User{}, f.userErr
	}

	user, ok := f.users[email]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}

	return user, nil
}

func (f *fakePostgres) CreateSession(_ context.Context, session domain.Session) error {
	f.sessions[session.TokenHash] = session

	return f.sessionErr
}

func (f *fakePostgres) UserBySession(_ context.Context, tokenHash string) (domain.User, error) {
	session, ok := f.sessions[tokenHash]
	if !ok || session.ExpiresAt.Before(time.Now()) {
		return domain.User{}, domain.ErrUnauthorized
	}

	for _, user := range f.users {
		if user.ID == session.UserID {
			return user, nil
		}
	}

	return domain.User{}, domain.ErrUnauthorized
}

func (f *fakePostgres) DeleteSession(_ context.Context, tokenHash string) error {
	delete(f.sessions, tokenHash)

	return f.sessionErr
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

func (f *fakePostgres) DeleteFeedback(_ context.Context, queryID, _ int) error {
	f.deleted = append(f.deleted, queryID)

	return f.feedbackErr
}

func (f *fakePostgres) QueryOwned(_ context.Context, queryID, userID int) (bool, error) {
	if f.ownersErr != nil {
		return false, f.ownersErr
	}

	owner, ok := f.owners[queryID]

	return ok && owner == userID, nil
}

func (f *fakePostgres) DeleteUserSessions(_ context.Context, userID int) error {
	f.closed = append(f.closed, userID)

	for hash, session := range f.sessions {
		if session.UserID == userID {
			delete(f.sessions, hash)
		}
	}

	return f.sessionErr
}

func (f *fakePostgres) SetUserPassword(_ context.Context, email, passwordHash string) (int, error) {
	user, ok := f.users[email]
	if !ok {
		return 0, domain.ErrNotFound
	}

	user.PasswordHash = passwordHash
	f.users[email] = user

	return user.ID, nil
}

func (f *fakePostgres) SetUserDisabled(_ context.Context, email string, disabled bool) (int, error) {
	user, ok := f.users[email]
	if !ok {
		return 0, domain.ErrNotFound
	}

	user.Disabled = disabled
	f.users[email] = user

	return user.ID, nil
}

func (f *fakePostgres) Users(_ context.Context) ([]domain.User, error) {
	if f.userErr != nil {
		return nil, f.userErr
	}

	out := make([]domain.User, 0, len(f.users))
	for _, user := range f.users {
		out = append(out, user)
	}

	return out, nil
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

func (f *fakePostgres) PlanfixChunkHashes(_ context.Context, _ []int, model string) (map[int]string, error) {
	f.planfix.hashesModel = model

	return f.planfix.hashes, f.planfix.hashesErr
}

func (f *fakePostgres) SavePlanfixTask(_ context.Context, task domain.PlanfixTask) error {
	f.planfix.countOutsideSave()
	f.planfix.tasks = append(f.planfix.tasks, task)

	return f.planfix.saveErr
}

func (f *fakePostgres) SavePlanfixChunk(_ context.Context, chunk domain.PlanfixChunk) error {
	f.planfix.countOutsideSave()
	f.planfix.chunks = append(f.planfix.chunks, chunk)

	return f.planfix.saveErr
}

func (f *fakePostgres) SearchPlanfixTasks(_ context.Context, params domain.PlanfixSearchParams) ([]domain.ScoredPlanfixTask, error) {
	f.planfix.searchParams = append(f.planfix.searchParams, params)

	if f.planfix.searchErr != nil {
		return nil, f.planfix.searchErr
	}

	return f.planfix.found, nil
}

func (f *fakePostgres) InTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	f.planfix.transactions++
	f.planfix.inside = true

	defer func() { f.planfix.inside = false }()

	return fn(ctx)
}

func (f *fakePlanfix) countOutsideSave() {
	if !f.inside {
		f.outsideSaves++
	}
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

type fakePasswords struct {
	err    error
	absent int
}

func (f *fakePasswords) CompareAbsent(string) {
	f.absent++
}

func (f *fakePasswords) Hash(plain string) (string, error) {
	if f.err != nil {
		return "", f.err
	}

	return "hash:" + plain, nil
}

func (f *fakePasswords) Compare(hash, plain string) error {
	if f.err != nil {
		return f.err
	}

	if hash != "hash:"+plain {
		return domain.ErrInvalidCredentials
	}

	return nil
}

func newFake() *fakePostgres {
	return &fakePostgres{
		users:    map[string]domain.User{},
		owners:   map[int]int{42: 7},
		sessions: map[string]domain.Session{},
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
