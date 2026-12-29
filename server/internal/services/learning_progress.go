package services

import (
	"learnify/server/internal/pkg/enums"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"

	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm/clause"
)

func (*learningService) progressConditions(s *Scope, state string) ([]gen.Condition, error) {
	e := s.Q.CourseEnrollment
	switch state {
	case "":
		return nil, nil
	case "pending":
		return []gen.Condition{e.StartedAt.IsNull()}, nil
	case "active":
		return []gen.Condition{
			e.StartedAt.IsNotNull(),
			e.ChaptersCompletedAt.IsNull(),
			e.CompletedAt.IsNull(),
		}, nil
	case "exam":
		return []gen.Condition{e.ChaptersCompletedAt.IsNotNull(), e.CompletedAt.IsNull()}, nil
	case "done":
		return []gen.Condition{e.CompletedAt.IsNotNull()}, nil
	default:
		return nil, invalid("学习状态无效")
	}
}

// Aggregate the current published outline for a page of enrollments.
func (*learningService) progressTotals(
	s *Scope,
	ids []uint64,
) (map[uint64]dto.LearningProgress, error) {
	out := map[uint64]dto.LearningProgress{}
	if len(ids) == 0 {
		return out, nil
	}
	e, l, p := s.Q.CourseEnrollment, s.Q.CourseChapter, s.Q.CourseChapterProgress
	var rows []struct {
		ID                     uint64
		StartedAt, CompletedAt *time.Time
		Total, Done            int
		Seconds                *int64
	}
	err := e.LeftJoin(l, l.CourseID.EqCol(e.CourseID), l.OrganizationID.EqCol(e.OrganizationID), l.IsDraft.Is(false)).
		LeftJoin(p, p.EnrollmentID.EqCol(e.ID), p.ChapterID.EqCol(l.ID), p.OrganizationID.EqCol(e.OrganizationID)).
		Where(e.ID.In(ids...)).
		Select(e.ID, e.StartedAt, e.CompletedAt, l.ID.Count().As("total"), p.CompletedAt.Count().As("done"), p.StudySeconds.Sum().As("seconds")).
		Group(e.ID, e.StartedAt, e.CompletedAt).
		Scan(&rows)
	for _, r := range rows {
		x := dto.LearningProgress{ChapterCount: r.Total, CompletedChapterCount: r.Done}
		x.StartedAt, x.CompletedAt = r.StartedAt, r.CompletedAt
		if r.Seconds != nil {
			x.StudySeconds = *r.Seconds
		}
		if r.Total > 0 {
			x.Progress = 100 * float64(r.Done) / float64(r.Total)
		}
		out[r.ID] = x
	}
	if err == nil {
		err = CourseService.attachFinals(s, ids, out)
	}
	return out, err
}

func chapterProgress(r *model.CourseChapterProgress) dto.ChapterProgress {
	return dto.ChapterProgress{
		StartedAt:    &r.StartedAt,
		CompletedAt:  r.CompletedAt,
		StudySeconds: r.StudySeconds,
	}
}

func (*learningService) annotateProgress(s *Scope, id uint64, out *dto.LearningDetail) error {
	p := s.Q.CourseChapterProgress
	rows, err := p.Where(p.EnrollmentID.Eq(id)).Find()
	if err != nil {
		return err
	}
	byID := map[uint64]dto.ChapterProgress{}
	for _, r := range rows {
		byID[r.ChapterID] = chapterProgress(r)
	}
	totals, err := LearningService.progressTotals(s, []uint64{id})
	if err != nil {
		return err
	}
	out.LearningProgress = totals[id]
	blocked := false
	for i := range out.Lessons {
		l := &out.Lessons[i]
		l.ChapterProgress = byID[l.ID]
		if l.CompletedAt != nil {
			continue
		}
		if blocked {
			l.Locked = true
			l.Content = nil
			l.AttachmentID = nil
			l.Position = nil
		}
		blocked = out.Sequential
	}
	return nil
}

func (*learningService) EnrollmentDetail(s *Scope, id uint64) ([]dto.CourseLesson, error) {
	e, l := s.Q.CourseEnrollment, s.Q.CourseChapter
	row, err := e.Where(e.ID.Eq(id)).First()
	if err != nil {
		return nil, err
	}
	var out dto.LearningDetail
	chapters, err := l.Select(l.ID, l.Title, l.Kind, l.ScormPackageID).
		Where(l.CourseID.Eq(row.CourseID), l.IsDraft.Is(false)).
		Order(l.Position).
		Find()
	if err != nil {
		return nil, err
	}
	sp := s.Q.CourseScormProgress
	results, err := sp.Omit(sp.RuntimeData).
		Where(sp.EnrollmentID.Eq(id)).
		Order(sp.PackageID.Desc(), sp.ID).
		Find()
	if err != nil {
		return nil, err
	}
	byChapter := make(map[uint64][]*model.CourseScormProgress)
	for _, r := range results {
		byChapter[r.ChapterID] = append(byChapter[r.ChapterID], r)
	}
	for _, chapter := range chapters {
		lesson := dto.CourseLesson{ID: chapter.ID, Title: chapter.Title}
		for _, r := range byChapter[chapter.ID] {
			lesson.ScormResults = append(lesson.ScormResults, dto.ScormResult{
				Title: r.Title, Previous: chapter.ScormPackageID == nil || *chapter.ScormPackageID != r.PackageID,
				Completion: r.CompletionStatus, Success: r.SuccessStatus, Score: r.ScoreRaw, Max: r.ScoreMax, CompletedAt: r.CompletedAt,
			})
		}
		out.Lessons = append(out.Lessons, lesson)
	}
	err = LearningService.annotateProgress(s, id, &out)
	return out.Lessons, err
}

func (*learningService) checkSequence(s *Scope, id, chapter uint64, course *model.Course) error {
	if !course.Sequential {
		return nil
	}
	l, p := s.Q.CourseChapter, s.Q.CourseChapterProgress
	target, err := l.Select(l.Position).
		Where(l.CourseID.Eq(course.ID), l.ID.Eq(chapter), l.IsDraft.Is(false)).
		First()
	if err != nil {
		return err
	}
	done := p.Select(p.ChapterID).Where(p.EnrollmentID.Eq(id), p.CompletedAt.IsNotNull())
	count, err := p.Where(p.EnrollmentID.Eq(id), p.ChapterID.Eq(chapter), p.CompletedAt.IsNotNull()).
		Count()
	if err != nil || count > 0 {
		return err
	}
	n, err := l.Where(l.CourseID.Eq(course.ID), l.IsDraft.Is(false), l.Position.Lt(target.Position), l.Columns(l.ID).NotIn(done)).
		Count()
	if err != nil || n == 0 {
		return err
	}
	return conflict("请先完成前面的章节")
}

func (*learningService) OpenChapter(s *Scope, id, chapter uint64) error {
	_, err := LearningService.recordStudy(s, id, chapter, nil)
	return err
}

func (*learningService) StudyChapter(
	s *Scope,
	id, chapter uint64,
	in dto.StudyInput,
) (dto.StudyResult, error) {
	if in.Seconds < 0 || in.Seconds > 30 || (in.BaseSeconds != nil && *in.BaseSeconds < 0) {
		return dto.StudyResult{}, invalid("学习时间无效")
	}
	return LearningService.recordStudy(s, id, chapter, &in)
}

func (*learningService) recordStudy(
	s *Scope,
	id, chapter uint64,
	in *dto.StudyInput,
) (dto.StudyResult, error) {
	var result dto.StudyResult
	err := s.Tx(func(tx *Scope) error {
		course, _, err := LearningService.learningCourse(tx, "learning", id)
		if err != nil {
			return err
		}
		e, l, p := tx.Q.CourseEnrollment, tx.Q.CourseChapter, tx.Q.CourseChapterProgress
		enrollment, err := e.Clauses(lock).Where(e.ID.Eq(id), e.UserID.Eq(tx.User)).First()
		if err != nil {
			return err
		}
		lesson, err := l.Select(l.RequiredSeconds, l.ID, l.Kind).
			Where(l.ID.Eq(chapter), l.CourseID.Eq(course.ID), l.IsDraft.Is(false)).
			First()
		if err != nil {
			return err
		}
		if err = LearningService.checkSequence(tx, id, chapter, course); err != nil {
			return err
		}
		now := time.Now()
		row, err := p.Where(p.EnrollmentID.Eq(id), p.ChapterID.Eq(chapter)).First()
		if missing(err) {
			if in != nil {
				return conflict("请重新打开章节")
			}
			row = &model.CourseChapterProgress{
				EnrollmentID:  id,
				ChapterID:     chapter,
				StartedAt:     now,
				LastStudiedAt: now,
			}
			err = p.Create(row)
		}
		if err != nil {
			return err
		}
		result.CourseCompleted = enrollment.CompletedAt != nil
		if in == nil {
			started := enrollment.StartedAt
			if started == nil {
				started = &now
			}
			if _, err = e.Where(e.ID.Eq(id)).UpdateSimple(e.StartedAt.Value(*started), e.LastOpenedChapterID.Value(chapter), e.LastOpenedAt.Value(now)); err != nil {
				return err
			}
		} else {
			// Serialize heartbeats across tabs. Only the interval since the latest
			// accepted activity anywhere in this enrollment can be credited.
			latest, err := p.Select(p.LastStudiedAt).Where(p.EnrollmentID.Eq(id)).Order(p.LastStudiedAt.Desc()).First()
			if err != nil {
				return err
			}
			// A response can be lost after commit. Deduct any seconds already
			// credited since the client last received a confirmed total.
			delta := int64(in.Seconds)
			if in.BaseSeconds != nil {
				delta -= max(0, row.StudySeconds-*in.BaseSeconds)
			}
			credited := max(0, min(delta, int64(now.Sub(latest.LastStudiedAt)/time.Second)))
			if credited > 0 {
				if err := LearningService.addDailyStudy(tx, now, credited); err != nil {
					return err
				}
				row.StudySeconds += credited
			}
		}
		required := course.DefaultRequiredSeconds
		if lesson.RequiredSeconds != nil {
			required = *lesson.RequiredSeconds
		}
		complete := in != nil && in.Complete
		if lesson.Kind == enums.LessonKindScorm {
			if complete {
				return invalid("SCORM 章节由课件自动完成")
			}
		} else if course.CompletionMode == model.CourseCompletionDuration {
			complete = row.StudySeconds >= int64(required)
			if !complete && in != nil && in.Complete && row.CompletedAt == nil {
				return conflict("尚未达到规定学习时长")
			}
		}
		updates := p.Where(p.ID.Eq(row.ID))
		if _, err = updates.UpdateSimple(p.StudySeconds.Value(row.StudySeconds), p.LastStudiedAt.Value(now)); err != nil {
			return err
		}
		if complete {
			if err = LearningService.completeChapter(tx, course, enrollment, row, now, &result); err != nil {
				return err
			}
		}
		result.ChapterProgress = chapterProgress(row)
		return nil
	})
	return result, err
}

// Called under the course publication lock after stable chapter IDs are restored.
func (*learningService) refreshProgress(
	s *Scope,
	id uint64,
	old []*model.CourseChapter,
	requiresExam bool,
) error {
	l, p, r, e := s.Q.CourseChapter, s.Q.CourseChapterProgress, s.Q.CourseReadingPosition, s.Q.CourseEnrollment
	current, err := l.Select(l.ID, l.AttachmentID).
		Where(l.CourseID.Eq(id), l.IsDraft.Is(false)).
		Find()
	if err != nil {
		return err
	}
	kept := map[uint64]*model.CourseChapter{}
	for _, c := range current {
		kept[c.ID] = c
	}

	for _, c := range old {
		next := kept[c.ID]
		if next == nil {
			sp := s.Q.CourseScormProgress
			if _, err = sp.Where(sp.ChapterID.Eq(c.ID)).Delete(); err != nil {
				return err
			}
			if _, err = p.Where(p.ChapterID.Eq(c.ID)).Delete(); err != nil {
				return err
			}
		}
		if next == nil ||
			c.AttachmentID != nil &&
				(next.AttachmentID == nil || *next.AttachmentID != *c.AttachmentID) {
			if _, err = r.Where(r.ChapterID.Eq(c.ID)).Delete(); err != nil {
				return err
			}
		}
	}
	// Preserve previous completions when enabling an exam on an existing course.
	if _, err = e.Where(e.CourseID.Eq(id), e.CompletedAt.IsNotNull(), e.ChaptersCompletedAt.IsNull()).UpdateSimple(e.ChaptersCompletedAt.SetCol(e.CompletedAt)); err != nil {
		return err
	}
	completed := p.Select(p.EnrollmentID).
		Where(p.CompletedAt.IsNotNull(), p.Columns(p.ChapterID).In(l.Select(l.ID).Where(l.CourseID.Eq(id), l.IsDraft.Is(false)))).
		Group(p.EnrollmentID).
		Having(p.ID.Count().Eq(len(current)))
	if _, err = e.Where(e.CourseID.Eq(id), e.ChaptersCompletedAt.IsNotNull(), e.Columns(e.ID).NotIn(completed)).UpdateSimple(e.ChaptersCompletedAt.Null(), e.CompletedAt.Null()); err != nil {
		return err
	}
	now := time.Now()
	if _, err = e.Where(e.CourseID.Eq(id), e.ChaptersCompletedAt.IsNull(), e.Columns(e.ID).In(completed)).UpdateSimple(e.ChaptersCompletedAt.Value(now)); err != nil {
		return err
	}
	eligible := e.Where(
		e.CourseID.Eq(id),
		e.ChaptersCompletedAt.IsNotNull(),
		e.CompletedAt.IsNull(),
	)
	if requiresExam {
		eligible = eligible.Where(e.PassedAttemptID.IsNotNull())
	}
	_, err = eligible.UpdateSimple(e.CompletedAt.Value(now))
	return err
}

func (*learningService) completeChapter(
	tx *Scope,
	course *model.Course,
	enrollment *model.CourseEnrollment,
	row *model.CourseChapterProgress,
	now time.Time,
	result *dto.StudyResult,
) error {
	p, e := tx.Q.CourseChapterProgress, tx.Q.CourseEnrollment
	id := enrollment.ID
	updates := p.Where(p.ID.Eq(row.ID))
	var err error
	if row.CompletedAt == nil {
		row.CompletedAt = &now
		if _, err = updates.UpdateSimple(p.CompletedAt.Value(now)); err != nil {
			return err
		}
		totals, err := LearningService.progressTotals(tx, []uint64{id})
		if err != nil {
			return err
		}
		if totals[id].CompletedChapterCount == totals[id].ChapterCount {
			result.CourseCompleted = course.FinalExamID == nil ||
				enrollment.PassedAttemptID != nil
			fields := []field.AssignExpr{e.ChaptersCompletedAt.Value(now)}
			if result.CourseCompleted {
				fields = append(fields, e.CompletedAt.Value(now))
			}
			if _, err = e.Where(e.ID.Eq(id)).UpdateSimple(fields...); err != nil {
				return err
			}
			if result.CourseCompleted {
				return CertificateService.courseAward(tx, id)
			}
		}
	}
	return nil
}

func (*learningService) SaveReadingPosition(
	s *Scope,
	id, chapter uint64,
	in dto.ReadingPosition,
) error {
	if in.AttachmentID == 0 || in.Page < 1 || in.Page > 1000000 || in.Offset < 0 || in.Offset > 1 {
		return invalid("阅读位置无效")
	}
	return s.Tx(func(tx *Scope) error {
		query, err := LearningService.learningChapterQuery(tx, id, chapter)
		if err != nil {
			return err
		}
		l := tx.Q.CourseChapter
		query = query.Where(
			l.Kind.Eq(string(enums.LessonKindPDF)),
			l.AttachmentID.Eq(in.AttachmentID),
		)
		if _, err := query.Select(l.ID).First(); err != nil {
			return err
		}
		return tx.Q.CourseReadingPosition.Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "organization_id"},
				{Name: "enrollment_id"},
				{Name: "chapter_id"},
			},
			DoUpdates: clause.AssignmentColumns(
				[]string{"attachment_id", "page", "offset", "updated_at"},
			),
		}).Create(&model.CourseReadingPosition{EnrollmentID: id, ChapterID: chapter, AttachmentID: in.AttachmentID, Page: in.Page, Offset: in.Offset})
	})
}

func (*learningService) readingPositions(
	s *Scope,
	out *dto.LearningDetail,
	enrollment *model.CourseEnrollment,
) error {
	p := s.Q.CourseReadingPosition
	rows, err := p.Where(p.EnrollmentID.Eq(enrollment.ID)).
		Order(p.UpdatedAt.Desc(), p.ID.Desc()).
		Find()
	if err != nil {
		return err
	}
	lessons := map[uint64]*dto.CourseLesson{}
	for i := range out.Lessons {
		lessons[out.Lessons[i].ID] = &out.Lessons[i]
	}
	if last := enrollment.LastOpenedChapterID; last != nil && lessons[*last] != nil {
		out.LastChapterID = *last
	}
	for _, row := range rows {
		lesson := lessons[row.ChapterID]
		if lesson == nil || lesson.AttachmentID == nil || *lesson.AttachmentID != row.AttachmentID {
			continue
		}
		// Only older enrollments without an explicit chapter use the latest document.
		if enrollment.LastOpenedChapterID == nil && out.LastChapterID == 0 {
			out.LastChapterID = row.ChapterID
		}
		lesson.Position = &dto.ReadingPosition{
			AttachmentID: row.AttachmentID,
			Page:         row.Page,
			Offset:       row.Offset,
		}
	}
	return nil
}
