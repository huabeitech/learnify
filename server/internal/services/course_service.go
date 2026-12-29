package services

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/renders"
	"learnify/server/internal/repositories"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"

	"github.com/google/uuid"
	"golang.org/x/image/draw"
	"golang.org/x/net/html"
	"gorm.io/gen/field"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var CourseService = &courseService{}

type courseService struct{}

func (*courseService) List(
	s *Scope,
	page dto.PageQuery,
	keyword, status string, categoryID *uint64,
) (dto.PageResult[dto.CourseListItem], error) {
	c, d := s.Q.Course, s.Q.CourseDraft
	query := c.Where()
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		drafts := d.Select(d.CourseID).Where(repositories.SearchContains(d.Title, keyword))
		query = query.Where(
			c.Where(repositories.SearchContains(c.Title, keyword)).Or(c.Columns(c.ID).In(drafts)),
		)
	}
	if categoryID != nil {
		if *categoryID == 0 {
			query = query.Where(c.CategoryID.IsNull())
		} else {
			query = query.Where(c.CategoryID.Eq(*categoryID))
		}
	}
	switch status {
	case model.CourseStatusDraft, model.CourseStatusListed, model.CourseStatusUnlisted:
		query = query.Where(c.Status.Eq(status))
	case "":
	default:
		return dto.PageResult[dto.CourseListItem]{}, invalid("课程状态无效")
	}
	rows, total, err := query.
		Order(c.UpdatedAt.Desc(), c.ID.Desc()).
		FindByPage(page.Offset(), page.PageSize)
	if err != nil {
		return dto.PageResult[dto.CourseListItem]{}, err
	}
	items, err := renders.Courses(s.Q, rows)
	return dto.NewPageResult(items, total), err
}

func (*courseService) Delete(s *Scope, courseID uint64) error {
	return s.Tx(func(tx *Scope) error {
		c := tx.Q.Course
		course, err := c.Clauses(lock).Where(c.ID.Eq(courseID)).First()
		if err != nil {
			return err
		}
		if course.Status == model.CourseStatusListed {
			return conflict("请先下架课程，再删除")
		}
		if err = CourseService.deleteFinalDraft(tx, courseID); err != nil {
			return err
		}
		l := tx.Q.CourseChapter
		chapters := l.Where(l.CourseID.Eq(courseID))
		enrollment := tx.Q.CourseEnrollment
		hasHistory, err := enrollment.Where(enrollment.CourseID.Eq(courseID)).Count()
		if err != nil {
			return err
		}
		if hasHistory > 0 {
			// Published chapters back the learning records for this archived course.
			chapters = chapters.Where(l.IsDraft.Is(true))
		}
		sp := tx.Q.CourseScormProgress
		if _, err = sp.Where(sp.Columns(sp.ChapterID).In(chapters.Select(l.ID))).Delete(); err != nil {
			return err
		}
		if _, err = chapters.Delete(); err != nil {
			return err
		}
		_, err = c.Where(c.ID.Eq(courseID)).Delete()
		return err
	})
}

func (*courseService) SetListed(s *Scope, courseID uint64, listed bool) error {
	return s.Tx(func(tx *Scope) error {
		c := tx.Q.Course
		if !listed {
			if _, err := c.Clauses(lock).Where(c.ID.Eq(courseID)).First(); err != nil {
				return err
			}
			a := tx.Q.CourseAssignment
			count, err := a.Where(a.CourseID.Eq(courseID), a.RevokedAt.IsNull()).Count()
			if err != nil {
				return err
			}
			if count > 0 {
				return conflict("课程仍有有效指派，请先撤销指派再下架")
			}
		}
		status := model.CourseStatusUnlisted
		if listed {
			status = model.CourseStatusListed
		}
		res, err := c.Where(c.ID.Eq(courseID), c.Status.Neq(model.CourseStatusDraft)).
			UpdateSimple(c.Status.Value(status), c.UpdatedBy.Value(s.User))
		if err == nil && res.RowsAffected == 0 {
			return invalid("请选择已发布课程")
		}
		return err
	})
}

func (*courseService) Get(s *Scope, courseID uint64) (dto.CourseDetail, error) {
	var detail dto.CourseDetail
	err := s.Tx(func(tx *Scope) error {
		c := tx.Q.Course
		row, err := c.Clauses(clause.Locking{Strength: "SHARE"}).Where(c.ID.Eq(courseID)).First()
		if err != nil {
			return err
		}
		detail, err = CourseService.courseDetail(tx, row.ID, row.CourseContent, false)
		return err
	})
	return detail, err
}

func (*courseService) courseDetail(
	s *Scope,
	id uint64,
	content model.CourseContent,
	pending bool,
) (dto.CourseDetail, error) {
	l := s.Q.CourseChapter
	lessons, err := l.Where(l.CourseID.Eq(id), l.IsDraft.Is(pending)).Order(l.Position).Find()
	if err != nil {
		return dto.CourseDetail{}, err
	}
	return renders.CourseDetail(s.Q, content, lessons)
}

func (*courseService) PDF(s *Scope, lessonID uint64) (*model.Attachment, error) {
	c, l := s.Q.Course, s.Q.CourseChapter
	return CourseService.coursePDF(
		s,
		l.Where(l.ID.Eq(lessonID), l.Columns(l.CourseID).In(c.Select(c.ID))),
	)
}

func (*courseService) coursePDF(
	s *Scope,
	chapters repositories.ICourseChapterDo,
) (*model.Attachment, error) {
	l, a := s.Q.CourseChapter, s.Q.Attachment
	lesson, e := chapters.Where(l.Kind.Eq(string(enums.LessonKindPDF))).First()
	if e != nil {
		return nil, e
	}
	if lesson.AttachmentID == nil {
		return nil, gorm.ErrRecordNotFound
	}
	id := *lesson.AttachmentID
	if lesson.ConvertStatus != "" {
		if lesson.ConvertStatus != "ready" || lesson.PreviewAttachmentID == nil {
			return nil, gorm.ErrRecordNotFound
		}
		id = *lesson.PreviewAttachmentID
	}
	return a.Where(a.ID.Eq(id), a.ContentType.Eq("application/pdf")).First()
}

const courseCoverPath = "/api/v1/org/training/course-covers/"
const MaxCoverBytes = 5 << 20

func prepareCourseCover(data []byte) ([]byte, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || len(data) > MaxCoverBytes || (format != "jpeg" && format != "png") ||
		int64(cfg.Width)*int64(cfg.Height) > 16_000_000 {
		return nil, invalid("请选择 5 MiB 以内、最多 1600 万像素的 JPG 或 PNG 图片")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, invalid("封面图片损坏")
	}
	// Use the same centered 16:9 crop as the editor and bound list downloads.
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	cropW, cropH := min(w, max(1, h*16/9)), min(h, max(1, w*9/16))
	x, y := (w-cropW)/2, (h-cropH)/2
	crop := image.Rect(x, y, x+cropW, y+cropH).Add(bounds.Min)
	width := min(960, cropW)
	cover := image.NewRGBA(image.Rect(0, 0, width, max(1, width*9/16)))
	draw.Draw(cover, cover.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.ApproxBiLinear.Scale(cover, cover.Bounds(), img, crop, draw.Over, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, cover, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func courseCoverLocation(v model.CourseContent) *storage.Location {
	if v.CoverObjectKey == "" || v.CoverStorageType == "" {
		return nil
	}
	return &storage.Location{Provider: v.CoverStorageType, ObjectKey: v.CoverObjectKey}
}
func (*courseService) OpenCover(s *Scope, id string) (io.ReadCloser, error) {
	if uuid.Validate(id) != nil {
		return nil, httpx.NewError(httpx.CodeNotFound, "封面不存在")
	}
	c, d := s.Q.Course, s.Q.CourseDraft
	url := courseCoverPath + id
	row, err := c.Select(c.CoverStorageType, c.CoverObjectKey).Where(c.CoverURL.Eq(url)).First()
	var content model.CourseContent
	if missing(err) {
		draft, err := d.Select(d.CoverStorageType, d.CoverObjectKey).
			Where(d.CoverURL.Eq(url), d.Columns(d.CourseID).In(c.Select(c.ID))).
			First()
		if err != nil {
			return nil, err
		}
		content = draft.CourseContent
	} else if err != nil {
		return nil, err
	} else {
		content = row.CourseContent
	}
	loc := courseCoverLocation(content)
	if loc == nil {
		return nil, httpx.NewError(httpx.CodeNotFound, "封面不存在")
	}
	return loc.Open(s.DB.Statement.Context)
}

func (*courseService) prepareDraftOverview(
	s *Scope,
	content *model.CourseContent,
	in dto.CourseDraftInput,
	coverData []byte,
) (*storage.Location, error) {
	content.Title, content.Summary = in.Title, in.Summary
	if in.Introduction != nil {
		content.Introduction = *in.Introduction
	}
	if in.RemoveCover {
		content.CoverURL = ""
		content.CoverStorageType = ""
		content.CoverObjectKey = ""
	}
	if coverData != nil {
		loc, err := storage.Upload(
			s.DB.Statement.Context,
			coverData,
			storage.UploadOptions{
				Purpose:        storage.CourseCover,
				OrganizationID: tenant.ID(s.DB),
				Extension:      "jpg",
			},
		)
		if err != nil {
			return nil, err
		}

		content.CoverURL = courseCoverPath + uuid.NewString()
		content.CoverStorageType = loc.Provider
		content.CoverObjectKey = loc.ObjectKey
		return &loc, nil
	}
	return nil, nil
}

func cleanupCourseCover(ctx context.Context, old, current model.CourseContent) {
	if loc := courseCoverLocation(old); loc != nil && old.CoverObjectKey != current.CoverObjectKey {
		if err := loc.Delete(context.WithoutCancel(ctx)); err != nil {
			slog.Warn("obsolete course cover cleanup failed", "error", err)
		}
	}
}

// Rich-text editors may submit empty paragraphs and non-breaking spaces.
func hasIntroductionText(raw string) (bool, error) {
	tokens := html.NewTokenizer(strings.NewReader(raw))
	for {
		switch tokens.Next() {
		case html.TextToken:
			if strings.TrimSpace(string(tokens.Text())) != "" {
				return true, nil
			}
		case html.ErrorToken:
			if errors.Is(tokens.Err(), io.EOF) {
				return false, nil
			}
			return false, invalid("课程简介格式无效")
		}
	}
}

// A cleared rich-text editor can still contain empty paragraphs and line breaks.
func hasCourseBody(raw string) bool {
	tokens := html.NewTokenizer(strings.NewReader(raw))
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			return false
		case html.TextToken:
			if strings.TrimSpace(string(tokens.Text())) != "" {
				return true
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			tag := tokens.Token()
			if tag.Data == "img" {
				for _, attr := range tag.Attr {
					if attr.Key == "src" && strings.HasPrefix(attr.Val, "data:image/") {
						return true
					}
				}
			}
		}
	}
}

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
				lesson.Scorm.Status != enums.ScormPackageStatusReady {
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

func (*courseService) Publish(s *Scope, id uint64, updated time.Time) error {
	var previous, current model.CourseContent
	err := s.Tx(func(tx *Scope) error {
		c := tx.Q.Course
		row, err := CourseService.lockCourseEdit(tx, id, updated)
		if err != nil {
			return err
		}
		draft, err := CourseService.pendingCourseDraft(tx, row)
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
		detail, err := CourseService.courseDetail(tx, id, current, !first)
		if err != nil {
			return err
		}
		if issue := coursePublishIssue(detail); issue != "" {
			return invalid(issue)
		}
		if err := CourseService.publishFinalExam(tx, id, current, previous.FinalExamID); err != nil {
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
			updates = append(updates, CourseService.courseContentFields(tx, current)...)
			if err := CourseService.publishCourseChapters(tx, id, current.FinalExamID != nil); err != nil {
				return err
			}
			if err := CourseService.clearCourseDraft(tx, id); err != nil {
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

func (*courseService) publishCourseChapters(s *Scope, id uint64, requiresExam bool) error {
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
	return LearningService.refreshProgress(s, id, old, requiresExam)
}

func (*courseService) clearCourseDraft(s *Scope, id uint64) error {
	d := s.Q.CourseDraft
	_, err := d.Where(d.CourseID.Eq(id)).Delete()
	return err
}

func (*courseService) DiscardDraft(s *Scope, id uint64, updated time.Time) error {
	var previous, current model.CourseContent
	err := s.Tx(func(tx *Scope) error {
		c, l := tx.Q.Course, tx.Q.CourseChapter
		row, err := CourseService.lockCourseEdit(tx, id, updated)
		if err != nil {
			return err
		}
		draft, err := CourseService.pendingCourseDraft(tx, row)
		if err != nil {
			return err
		}
		if draft == nil {
			return conflict("没有可放弃的修改")
		}
		previous, current = draft.CourseContent, row.CourseContent
		if err = CourseService.deleteFinalDraft(tx, id); err != nil {
			return err
		}
		if _, err = l.Where(l.CourseID.Eq(id), l.IsDraft.Is(true)).Delete(); err != nil {
			return err
		}
		if err = CourseService.clearCourseDraft(tx, id); err != nil {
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
