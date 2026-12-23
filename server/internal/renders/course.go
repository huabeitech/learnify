package renders

import (
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/repositories"
)

func CourseStats(course *model.Course) dto.CourseStats {
	return dto.CourseStats{ViewCount: course.ViewCount, LearnerCount: course.LearnerCount}
}

func Courses(q *repositories.Query, rows []*model.Course) ([]dto.CourseListItem, error) {
	items := make([]dto.CourseListItem, 0, len(rows))
	if len(rows) == 0 {
		return items, nil
	}
	var ids []uint64
	var users []string
	for _, row := range rows {
		ids = append(ids, row.ID)
		users = append(users, row.UpdatedBy)
	}
	d, u := q.CourseDraft, q.User
	drafts, err := d.Select(d.CourseID).Where(d.CourseID.In(ids...)).Find()
	if err != nil {
		return nil, err
	}
	pending := make(map[uint64]bool, len(drafts))
	for _, draft := range drafts {
		pending[draft.CourseID] = true
	}
	people, err := u.Where(u.ID.In(users...)).Find()
	if err != nil {
		return nil, err
	}
	lessonCounts, err := CourseChapterCounts(q, ids)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(people))
	for _, user := range people {
		names[user.ID] = user.DisplayName
		if user.DisplayName == "" {
			names[user.ID] = user.Username
		}
	}
	for _, row := range rows {
		item := dto.CourseListItem{
			CourseStats: CourseStats(row),
			Status:      row.Status,
			HasChanges:  pending[row.ID],
			Title:       row.Title,
			CoverURL:    row.CoverURL,
			Summary:     row.Summary,
			Standalone:  row.Standalone,
			LessonCount: lessonCounts[row.ID],
			ID:          row.ID,
			CategoryID:  row.CategoryID,
			UpdatedBy:   names[row.UpdatedBy],
			UpdatedAt:   row.UpdatedAt,
		}
		items = append(items, item)
	}
	return items, nil
}

func CourseChapterCounts(q *repositories.Query, ids []uint64) (map[uint64]int, error) {
	l := q.CourseChapter
	var counts []struct {
		CourseID uint64
		Total    int
	}
	err := l.Select(l.CourseID, l.ID.Count().As("total")).
		Where(l.CourseID.In(ids...), l.IsDraft.Is(false)).
		Group(l.CourseID).
		Scan(&counts)
	if err != nil {
		return nil, err
	}
	sizes := make(map[uint64]int, len(counts))
	for _, row := range counts {
		sizes[row.CourseID] = row.Total
	}
	return sizes, nil
}

func CourseDetail(
	q *repositories.Query,
	content model.CourseContent,
	lessons []*model.CourseChapter,
) (dto.CourseDetail, error) {
	var attachmentIDs []uint64
	for _, lesson := range lessons {
		if lesson.AttachmentID != nil {
			attachmentIDs = append(attachmentIDs, *lesson.AttachmentID)
		}
		if lesson.PreviewAttachmentID != nil {
			attachmentIDs = append(attachmentIDs, *lesson.PreviewAttachmentID)
		}
	}
	names := make(map[uint64]string)
	pdfs := make(map[uint64]bool)
	if len(attachmentIDs) > 0 {
		a := q.Attachment
		files, err := a.Select(a.ID, a.Name, a.ContentType).Where(a.ID.In(attachmentIDs...)).Find()
		if err != nil {
			return dto.CourseDetail{}, err
		}
		for _, file := range files {
			names[file.ID] = file.Name
			pdfs[file.ID] = file.ContentType == "application/pdf"
		}
	}
	packages, err := coursePackages(q, lessons)
	if err != nil {
		return dto.CourseDetail{}, err
	}
	items := make([]dto.CourseLesson, 0, len(lessons))
	for _, row := range lessons {
		lesson := dto.CourseLesson{
			RequiredSeconds: row.RequiredSeconds,
			ID:              row.ID,
			Title:           row.Title,
			Kind:            enums.LessonKind(row.Kind),
			Content:         row.ContentHTML,
			ScormRule:       row.ScormRule,
			AttachmentID:    row.AttachmentID,
			ConvertStatus:   row.ConvertStatus,
			ConvertError:    row.ConvertError,
		}
		if row.ScormPackageID != nil {
			lesson.Scorm = packages[*row.ScormPackageID]
		}
		if row.AttachmentID != nil {
			lesson.AttachmentName = names[*row.AttachmentID]
			if row.ConvertStatus == "ready" &&
				(row.PreviewAttachmentID == nil || !pdfs[*row.PreviewAttachmentID]) {
				lesson.AttachmentName = ""
			}
		}
		items = append(items, lesson)
	}
	return dto.CourseDetail{
		Title:                  content.Title,
		Sequential:             content.Sequential,
		Standalone:             content.Standalone,
		CompletionMode:         content.CompletionMode,
		DefaultRequiredSeconds: content.DefaultRequiredSeconds,
		Lessons:                items,
		CoverURL:               content.CoverURL,
		Summary:                content.Summary,
		Introduction:           content.Introduction,
		LessonCount:            len(items),
	}, nil
}
