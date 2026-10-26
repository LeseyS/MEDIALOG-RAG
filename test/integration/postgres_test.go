//go:build integration

package test

import (
	"context"
	"errors"

	"github.com/LeseyS/MEDIALOG-RAG/internal/domain"
	"github.com/LeseyS/MEDIALOG-RAG/pkg/transaction"
)

const (
	keyPasswords = "access_rights_and_users_password"
	keyActionLog = "access_rights_and_users_actionlog"
	keyAccess    = "admin_concept_access"
	keyRoles     = "access_rights_and_users_roles"
	keyMissing   = "no-such-section"
)

func (s *Suite) TestSectionByKeyIsFullyPopulated() {
	section, err := s.repo.SectionByKey(ctx, keyPasswords)
	s.NoError(err)

	s.Equal(keyPasswords, section.Key)
	s.Equal("Настройка правил учета паролей пользователей", section.Title)
	s.Len(section.Breadcrumbs, 4)
	s.Equal("АДМИНИСТРИРОВАНИЕ МИС МЕДИАЛОГ", section.Breadcrumbs[0])
	s.Equal(section.Title, section.Breadcrumbs[3])
	s.NotEmpty(section.Markdown)
	s.Equal(keyPasswords+".htm", section.SourcePath)
	s.Equal("ms-its:MEDIALOG.chm::/"+keyPasswords+".htm", section.ChmLink)
	s.NotEmpty(section.Version)
	s.Positive(section.ID)
}

func (s *Suite) TestMissingSectionReturnsErrNotFound() {
	_, err := s.repo.SectionByKey(ctx, keyMissing)

	s.ErrorIs(err, domain.ErrNotFound)
	s.Contains(err.Error(), keyMissing)
}

func (s *Suite) TestSingleAndBatchReadsAgree() {
	single, err := s.repo.SectionByKey(ctx, keyActionLog)
	s.NoError(err)

	batch, err := s.repo.SectionsByKeys(ctx, []string{keyActionLog})
	s.NoError(err)
	s.Len(batch, 1)

	s.Equal(single, batch[0])
}

func (s *Suite) TestSectionOrderFollowsRequestedKeys() {
	cases := [][]string{
		{keyActionLog, keyPasswords, keyAccess},
		{keyAccess, keyPasswords, keyActionLog},
		{keyPasswords, keyAccess, keyActionLog},
	}

	for _, keys := range cases {
		sections, err := s.useCase.SectionsByKeys(ctx, keys)
		s.NoError(err)
		s.Len(sections, len(keys))

		for i, key := range keys {
			s.Equal(key, sections[i].Key)
		}
	}
}

func (s *Suite) TestUnknownKeyIsSkippedWithoutShifting() {
	sections, err := s.useCase.SectionsByKeys(ctx, []string{keyActionLog, keyMissing, keyAccess})

	s.NoError(err)
	s.Len(sections, 2)
	s.Equal(keyActionLog, sections[0].Key)
	s.Equal(keyAccess, sections[1].Key)
}

func (s *Suite) TestEmptyKeyList() {
	sections, err := s.useCase.SectionsByKeys(ctx, nil)

	s.NoError(err)
	s.Empty(sections)
}

func (s *Suite) TestImagesBelongToTheirOwnSection() {
	keys := []string{keyRoles, keyPasswords, keyActionLog}

	sections, err := s.useCase.SectionsByKeys(ctx, keys)
	s.NoError(err)
	s.Len(sections, len(keys))

	byKey := make(map[string][]domain.Image, len(sections))
	for _, section := range sections {
		byKey[section.Key] = section.Images
	}

	for key, images := range byKey {
		expected, err := s.repo.ImagesBySectionIDs(ctx, []int{s.sectionID(key)})
		s.NoError(err)
		s.Equal(expected[s.sectionID(key)], images, "section %s", key)
	}

	s.NotEmpty(byKey[keyRoles], "section with illustrations must have images")
	s.Empty(byKey[keyPasswords], "section without illustrations must have none")
}

func (s *Suite) TestImagesAreOrderedByOrdinal() {
	images, err := s.repo.ImagesBySectionIDs(ctx, []int{s.sectionID(keyRoles)})
	s.NoError(err)

	list := images[s.sectionID(keyRoles)]
	s.Greater(len(list), 1, "fixture must have several images")

	for i := 1; i < len(list); i++ {
		s.Less(list[i-1].Ordinal, list[i].Ordinal)
	}

	for _, image := range list {
		s.NotEmpty(image.ImageKey)
		s.NotEmpty(image.StoredPath)
	}
}

func (s *Suite) TestImagesForManySectionsInOneQuery() {
	ids := []int{s.sectionID(keyRoles), s.sectionID(keyActionLog), s.sectionID(keyPasswords)}

	grouped, err := s.repo.ImagesBySectionIDs(ctx, ids)
	s.NoError(err)

	for sectionID := range grouped {
		s.Contains(ids, sectionID)
	}
}

func (s *Suite) TestEmptySectionIDList() {
	grouped, err := s.repo.ImagesBySectionIDs(ctx, nil)

	s.NoError(err)
	s.Empty(grouped)
}

func (s *Suite) TestRuntimeRoleCannotWrite() {
	executor := transaction.TryExtractTX(ctx)

	_, err := executor.Exec(ctx,
		`INSERT INTO sections (section_key, title, breadcrumbs, markdown, source_path, version, content_hash)
		 VALUES ('probe', 'probe', '{}', 'probe', 'probe.htm', 'probe', 'probe')`)

	s.Error(err)
	s.Contains(err.Error(), "permission denied")
}

func (s *Suite) sectionID(key string) int {
	section, err := s.repo.SectionByKey(ctx, key)
	s.NoError(err)

	return section.ID
}

func (s *Suite) TestImageByIDReturnsStoredImage() {
	images, err := s.repo.ImagesBySectionIDs(ctx, []int{s.sectionID(keyPasswords)})
	s.NoError(err)

	for _, group := range images {
		s.NotEmpty(group)

		want := group[0]

		got, err := s.repo.ImageByID(ctx, want.ID)
		s.NoError(err)
		s.Equal(want, got)
		s.NotEmpty(got.ImageKey)
		s.NotEmpty(got.StoredPath)

		return
	}
}

func (s *Suite) TestMissingImageReturnsErrNotFound() {
	_, err := s.repo.ImageByID(ctx, 0)

	s.ErrorIs(err, domain.ErrNotFound)
	s.Contains(err.Error(), "image 0")
}

var errRollback = errors.New("rollback")

func (s *Suite) inRolledBackTX(body func(ctx context.Context)) {
	err := transaction.Wrap(ctx, func(txCtx context.Context) error {
		body(txCtx)

		return errRollback
	})

	s.ErrorIs(err, errRollback)
}

func (s *Suite) TestRuntimeRoleStoresQueries() {
	entry := domain.QueryLog{
		Kind:             domain.QueryKindAnswer,
		Query:            "как настроить сетку расписания",
		Sections:         5,
		TopSectionKey:    keyPasswords,
		TopScore:         0.01639,
		Degraded:         true,
		Reason:           "llm disabled",
		Model:            "deepseek/deepseek-v4-flash-0731",
		PromptTokens:     4098,
		CompletionTokens: 312,
		TookMS:           1200,
	}

	s.inRolledBackTX(func(ctx context.Context) {
		s.storedQueryMatches(ctx, entry)
	})
}

func (s *Suite) storedQueryMatches(ctx context.Context, entry domain.QueryLog) {
	id, err := s.repo.SaveQuery(ctx, entry)
	s.NoError(err)
	s.Positive(id)

	var (
		kind     string
		query    string
		sections int
		topKey   string
		degraded bool
		reason   string
		model    string
		tookMS   int
	)

	err = transaction.TryExtractTX(ctx).
		QueryRow(ctx, `select kind, query, sections, top_section_key, degraded, reason, model, took_ms
			from queries order by id desc limit 1`).
		Scan(&kind, &query, &sections, &topKey, &degraded, &reason, &model, &tookMS)

	s.NoError(err)
	s.Equal(entry.Kind, kind)
	s.Equal(entry.Query, query)
	s.Equal(entry.Sections, sections)
	s.Equal(entry.TopSectionKey, topKey)
	s.True(degraded)
	s.Equal(entry.Reason, reason)
	s.Equal(entry.Model, model)
	s.Equal(entry.TookMS, tookMS)
}

func (s *Suite) TestEmptyOptionalFieldsBecomeNull() {
	s.inRolledBackTX(func(ctx context.Context) {
		_, err := s.repo.SaveQuery(ctx, domain.QueryLog{
			Kind:  domain.QueryKindSearch,
			Query: "пароль пользователя",
		})
		s.NoError(err)

		var topKey, reason, model *string

		err = transaction.TryExtractTX(ctx).
			QueryRow(ctx, `select top_section_key, reason, model from queries order by id desc limit 1`).
			Scan(&topKey, &reason, &model)

		s.NoError(err)
		s.Nil(topKey)
		s.Nil(reason)
		s.Nil(model)
	})
}

func (s *Suite) TestFeedbackIsStoredAndReplaced() {
	s.inRolledBackTX(func(ctx context.Context) {
		owner := s.createUser(ctx, "owner")

		queryID, err := s.repo.SaveQuery(ctx, domain.QueryLog{
			Kind:   domain.QueryKindAnswer,
			Query:  "как настроить сетку расписания",
			UserID: owner.ID,
		})
		s.NoError(err)
		s.Positive(queryID)

		s.NoError(s.repo.SaveFeedback(ctx, domain.Feedback{QueryID: queryID, UserID: owner.ID, Helpful: false, Comment: "описан старый интерфейс"}))

		var (
			helpful bool
			comment string
		)

		read := func() {
			s.NoError(transaction.TryExtractTX(ctx).
				QueryRow(ctx, `select helpful, coalesce(comment, '') from feedback where query_id = $1`, queryID).
				Scan(&helpful, &comment))
		}

		read()
		s.False(helpful)
		s.Equal("описан старый интерфейс", comment)

		s.NoError(s.repo.SaveFeedback(ctx, domain.Feedback{QueryID: queryID, UserID: owner.ID, Helpful: true}))

		read()
		s.True(helpful, "повторная оценка должна перезаписывать прежнюю")
		s.Empty(comment)

		s.NoError(s.repo.DeleteFeedback(ctx, queryID, owner.ID))

		var left int
		s.NoError(transaction.TryExtractTX(ctx).
			QueryRow(ctx, `select count(*) from feedback where query_id = $1`, queryID).Scan(&left))
		s.Zero(left)
	})
}

func (s *Suite) TestFeedbackForUnknownQueryIsRejected() {
	s.inRolledBackTX(func(ctx context.Context) {
		owner := s.createUser(ctx, "owner")

		err := s.repo.SaveFeedback(ctx, domain.Feedback{QueryID: 999999999, UserID: owner.ID, Helpful: true})

		s.ErrorIs(err, domain.ErrNotFound)
	})
}

func (s *Suite) TestFeedbackOfAnotherUserIsRejected() {
	s.inRolledBackTX(func(ctx context.Context) {
		owner := s.createUser(ctx, "owner")
		stranger := s.createUser(ctx, "stranger")

		queryID, err := s.repo.SaveQuery(ctx, domain.QueryLog{Kind: domain.QueryKindAnswer, Query: "вопрос владельца", UserID: owner.ID})
		s.NoError(err)

		s.NoError(s.repo.SaveFeedback(ctx, domain.Feedback{QueryID: queryID, UserID: owner.ID, Helpful: true}))

		owned, err := s.repo.QueryOwned(ctx, queryID, stranger.ID)
		s.NoError(err)
		s.False(owned)

		err = s.repo.SaveFeedback(ctx, domain.Feedback{QueryID: queryID, UserID: stranger.ID, Helpful: false, Comment: "чужая оценка"})
		s.ErrorIs(err, domain.ErrNotFound)

		s.NoError(s.repo.DeleteFeedback(ctx, queryID, stranger.ID))

		var (
			helpful bool
			author  int
		)

		s.NoError(transaction.TryExtractTX(ctx).
			QueryRow(ctx, `select helpful, user_id from feedback where query_id = $1`, queryID).Scan(&helpful, &author))
		s.True(helpful, "чужой пользователь не должен перезаписать оценку")
		s.Equal(owner.ID, author, "автор оценки не должен смениться")
	})
}

func (s *Suite) TestAnswerIsStoredWhenGiven() {
	s.inRolledBackTX(func(ctx context.Context) {
		id, err := s.repo.SaveQuery(ctx, domain.QueryLog{
			Kind:   domain.QueryKindAnswer,
			Query:  "как настроить сетку расписания",
			Answer: "Откройте меню Настройка.",
		})
		s.NoError(err)

		var stored *string
		s.NoError(transaction.TryExtractTX(ctx).
			QueryRow(ctx, `select answer from queries where id = $1`, id).Scan(&stored))
		s.NotNil(stored)
		s.Equal("Откройте меню Настройка.", *stored)

		id, err = s.repo.SaveQuery(ctx, domain.QueryLog{Kind: domain.QueryKindSearch, Query: "пароль"})
		s.NoError(err)

		s.NoError(transaction.TryExtractTX(ctx).
			QueryRow(ctx, `select answer from queries where id = $1`, id).Scan(&stored))
		s.Nil(stored, "пустой ответ должен лечь как NULL, а не пустая строка")
	})
}
