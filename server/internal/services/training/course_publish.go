package training

import (
	"learnify/server/internal/config"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gen/field"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
)

func courseSummaryIssue(summary string) string {
	if strings.TrimSpace(summary) == "" {
		return "请输入课程摘要"
	}
	if utf8.RuneCountInString(summary) > 200 {
		return "课程摘要最多 200 字"
	}
	return ""
}

func coursePublishIssue(detail dto.CourseDetail) string {
	if issue := courseSummaryIssue(detail.Summary); issue != "" {
		return issue
	}
	if len(detail.Lessons) == 0 {
		return "课程须包含至少一个章节"
	}
	for _, lesson := range detail.Lessons {
		switch lesson.Kind {
		case enums.LessonKindScorm:
			if config.Scorm().PlayerOrigin == "" || lesson.Scorm == nil ||
				lesson.Scorm.Status != "ready" {
				return "「" + lesson.Title + "」SCORM 未启用或课件尚未就绪"
			}
		case enums.LessonKindPDF:
			if lesson.ConvertStatus == "failed" {
				return "「" + lesson.Title + "」文档转换失败，请重试或更换文件"
			}
			if lesson.ConvertStatus != "" && lesson.ConvertStatus != "ready" {
				return "「" + lesson.Title + "」正在生成预览，请稍后发布"
			}
			if lesson.AttachmentID == nil || lesson.AttachmentName == "" {
				return "「" + lesson.Title + "」缺少有效的文档附件"
			}
		default:
			if !hasCourseBody(text(lesson.Content)) {
				return "「" + lesson.Title + "」缺少正文"
			}
		}
	}
	return ""
}

func (*trainingService) PublishCourse(s *Scope, id uint64, updated time.Time) error {
	var previous, current model.CourseContent
	err := s.Tx(func(tx *Scope) error {
		c := tx.Q.Course
		row, err := tx.lockCourseEdit(id, updated)
		if err != nil {
			return err
		}
		draft, err := tx.pendingCourseDraft(row)
		if err != nil {
			return err
		}
		first := row.Status == model.CourseStatusDraft
		if !first && draft == nil {
			return conflict("没有待发布的修改")
		}
		previous, current = row.CourseContent, row.CourseContent
		if draft != nil {
			current = draft.CourseContent
		}
		detail, err := tx.courseDetail(id, current, !first)
		if err != nil {
			return err
		}
		if issue := coursePublishIssue(detail); issue != "" {
			return invalid(issue)
		}
		if err := tx.publishFinalExam(id, current, previous.FinalExamID); err != nil {
			return err
		}
		updates := []field.AssignExpr{
			c.PublishedBy.Value(tx.User),
			c.PublishedAt.Value(time.Now()),
			c.UpdatedBy.Value(tx.User),
		}
		if first {
			updates = append(updates, c.Status.Value(model.CourseStatusListed))
		} else {
			updates = append(updates, tx.courseContentFields(current)...)
			if err := tx.publishCourseChapters(id, current.FinalExamID != nil); err != nil {
				return err
			}
			if err := tx.clearCourseDraft(id); err != nil {
				return err
			}
		}
		_, err = c.Where(c.ID.Eq(id)).UpdateSimple(updates...)
		return err
	})
	if err == nil {
		cleanupCourseCover(s.DB.Statement.Context, previous, current)
	}
	return err
}

func (s *Scope) publishCourseChapters(id uint64, requiresExam bool) error {
	l := s.Q.CourseChapter
	old, err := l.Select(l.ID, l.AttachmentID).Where(l.CourseID.Eq(id), l.IsDraft.Is(false)).Find()
	if err != nil {
		return err
	}
	if _, err := l.Where(l.CourseID.Eq(id), l.IsDraft.Is(false)).Delete(); err != nil {
		return err
	}
	// Promote the entire outline atomically, including reordered and newly added chapters.
	_, err = l.Where(l.CourseID.Eq(id), l.IsDraft.Is(true), l.SourceID.IsNotNull()).
		UpdateSimple(l.ID.SetCol(l.SourceID), l.SourceID.Null())
	if err != nil {
		return err
	}
	_, err = l.Where(l.CourseID.Eq(id), l.IsDraft.Is(true)).UpdateSimple(l.IsDraft.Value(false))
	if err != nil {
		return err
	}
	return s.refreshProgress(id, old, requiresExam)
}

func (s *Scope) clearCourseDraft(id uint64) error {
	d := s.Q.CourseDraft
	_, err := d.Where(d.CourseID.Eq(id)).Delete()
	return err
}

func (*trainingService) DiscardCourseDraft(s *Scope, id uint64, updated time.Time) error {
	var previous, current model.CourseContent
	err := s.Tx(func(tx *Scope) error {
		c, l := tx.Q.Course, tx.Q.CourseChapter
		row, err := tx.lockCourseEdit(id, updated)
		if err != nil {
			return err
		}
		draft, err := tx.pendingCourseDraft(row)
		if err != nil {
			return err
		}
		if draft == nil {
			return conflict("没有可放弃的修改")
		}
		previous, current = draft.CourseContent, row.CourseContent
		if err = tx.deleteFinalDraft(id); err != nil {
			return err
		}
		if _, err = l.Where(l.CourseID.Eq(id), l.IsDraft.Is(true)).Delete(); err != nil {
			return err
		}
		if err = tx.clearCourseDraft(id); err != nil {
			return err
		}
		_, err = c.Where(c.ID.Eq(id)).UpdateSimple(c.UpdatedBy.Value(tx.User))
		return err
	})
	if err == nil {
		cleanupCourseCover(s.DB.Statement.Context, previous, current)
	}
	return err
}
