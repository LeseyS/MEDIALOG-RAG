//go:build integration

package test

import (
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
