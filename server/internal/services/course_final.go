package services

import (
	"encoding/json"
	questionenum "learnify/shared/question/enums"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"

	"gorm.io/gen/field"
	"gorm.io/gorm/clause"
)

func (*courseService) finalSettings(
	s *Scope,
	course uint64,
	id string,
) (*model.Exam, dto.FinalExamConfig, dto.ExamRuleConfig, error) {
	var cfg dto.FinalExamConfig
	var rule dto.ExamRuleConfig
	e, r := s.Q.Exam, s.Q.ExamRule
	x, err := e.Where(e.CourseID.Eq(course), e.ID.Eq(id)).First()
	if err != nil {
		return nil, cfg, rule, err
	}
	rec, err := r.Where(r.ExamID.Eq(id)).First()
	if err != nil {
		return nil, cfg, rule, err
	}
	if err = json.Unmarshal([]byte(rec.Config), &rule); err != nil {
		return nil, cfg, rule, err
	}
	policy, err := examIntegrity(x)
	if err != nil {
		return nil, cfg, rule, err
	}
	if policy == nil || x.PassScore == nil || x.DurationSeconds == nil {
		return nil, cfg, rule, errExamPaper
	}
	cfg = dto.FinalExamConfig{
		PaperID:          rule.PaperID,
		PaperVersionID:   rule.PaperVersionID,
		PassScore:        *x.PassScore,
		DurationSeconds:  *x.DurationSeconds,
		MaxAttempts:      x.MaxAttempts,
		AIGrading:        x.AIGrading,
		ShuffleOptions:   policy.ShuffleOptions,
		ShuffleQuestions: policy.ShuffleQuestions,
	}
	return x, cfg, rule, nil
}

func (*courseService) deleteFinalDraft(s *Scope, course uint64) error {
	e, r := s.Q.Exam, s.Q.ExamRule
	drafts := e.Where(e.CourseID.Eq(course), e.PublishedAt.IsNull())
	if _, err := r.Where(r.Columns(r.ExamID).In(drafts.Select(e.ID))).Delete(); err != nil {
		return err
	}
	_, err := drafts.Delete()
	return err
}

// The caller holds the course lock. A published sitting never changes its rules.
func (*courseService) saveFinalExam(
	s *Scope,
	course *model.Course,
	previous *string,
	cfg *dto.FinalExamConfig,
) error {
	var reuse *string
	if cfg != nil {
		for _, id := range []*string{previous, course.FinalExamID} {
			if id == nil {
				continue
			}
			_, prior, _, err := CourseService.finalSettings(s, course.ID, *id)
			if err != nil {
				return err
			}
			if prior == *cfg {
				if id == previous {
					return nil
				}
				reuse = id
				break
			}
		}
	}
	if previous == nil && cfg == nil {
		return nil
	}
	if err := CourseService.deleteFinalDraft(s, course.ID); err != nil {
		return err
	}
	if cfg != nil && reuse == nil {
		if cfg.MaxAttempts < 0 || cfg.MaxAttempts > 2147483647 || cfg.DurationSeconds < 1 ||
			cfg.DurationSeconds > 2147483647 ||
			cfg.PassScore < 1 ||
			cfg.PassScore > int(questionenum.QuestionPointsMax)*examQuestionLimit {
			return invalid("请检查考核时长、考试次数和及格分")
		}
		version, err := ExamService.examPaperVersion(s, cfg.PaperID)
		if err != nil {
			return err
		}
		if version.ID != cfg.PaperVersionID {
			return conflict("试卷版本已更新，请重新选择")
		}
		policy := dto.ExamIntegrity{
			ShuffleOptions:   cfg.ShuffleOptions,
			ShuffleQuestions: cfg.ShuffleQuestions,
		}
		x := model.Exam{
			CourseID:        &course.ID,
			Title:           course.Title + " - 结业考核",
			DurationSeconds: &cfg.DurationSeconds,
			MaxAttempts:     cfg.MaxAttempts,
			PassScore:       &cfg.PassScore,
			Integrity:       ptr(examJSON(policy)),
			AIGrading:       cfg.AIGrading,
			CreatedBy:       s.User,
		}
		e := s.Q.Exam
		if err = e.Create(&x); err != nil {
			return err
		}
		// Ordinary exams default to one attempt on insert.
		if cfg.MaxAttempts == 0 {
			if _, err = e.Where(e.ID.Eq(x.ID)).UpdateSimple(e.MaxAttempts.Value(0)); err != nil {
				return err
			}
		}
		rule := dto.ExamRuleConfig{
			PaperID:        version.PaperID,
			PaperVersionID: version.ID,
			PaperVersionNo: version.VersionNo,
			PaperTitle:     version.Title,
		}
		if err = s.Q.ExamRule.Create(&model.ExamRule{ExamID: x.ID, RuleType: ptr(enums.ExamRuleTypeFixedPaper), Config: examJSON(rule)}); err != nil {
			return err
		}
		reuse = &x.ID
	}
	if course.Status == model.CourseStatusDraft {
		c := s.Q.Course
		_, err := c.Where(c.ID.Eq(course.ID)).UpdateSimple(finalExamField(c.FinalExamID, reuse))
		return err
	}
	d := s.Q.CourseDraft
	_, err := d.Where(d.CourseID.Eq(course.ID)).UpdateSimple(finalExamField(d.FinalExamID, reuse))
	return err
}

func finalExamField(column field.String, id *string) field.AssignExpr {
	if id == nil {
		return column.Null()
	}
	return column.Value(*id)
}

func (*courseService) publishFinalExam(
	s *Scope,
	course uint64,
	content model.CourseContent,
	old *string,
) error {
	id := content.FinalExamID
	if old != nil && (id == nil || *id != *old) {
		a := s.Q.ExamAttempt
		n, err := a.Where(a.ExamID.Eq(*old), a.Passed.IsNull()).Count()
		if err != nil {
			return err
		}
		if n > 0 {
			return conflict("仍有学员正在考核或等待阅卷，暂不能更换或关闭结业考核")
		}
	}
	if id == nil {
		return nil
	}
	x, _, rule, err := CourseService.finalSettings(s, course, *id)
	if err != nil || x.PublishedAt != nil {
		return err
	}
	check, questions, err := ExamService.buildExamSources(s,
		*id,
		dto.ExamRuleInput{
			RuleType:  ptr(enums.ExamRuleTypeFixedPaper),
			Config:    rule,
			AIGrading: x.AIGrading,
		},
	)
	if err != nil {
		return err
	}
	if check.TotalScore <= 0 {
		return invalid("结业考核至少需要一道计分题")
	}
	if *x.PassScore > check.TotalScore {
		return invalid("考核及格分不能超过计分题满分")
	}
	if !x.AIGrading && check.UnkeyedObjectiveCount > 0 {
		return invalid("考核试卷中有客观题缺少标准答案，请补充答案或开启 AI 阅卷")
	}
	if err = s.Q.ExamSourceQuestion.CreateInBatches(questions, 100); err != nil {
		return err
	}
	e := s.Q.Exam
	_, err = e.Where(e.ID.Eq(*id)).
		UpdateSimple(e.Title.Value(content.Title+" - 结业考核"), e.TotalScore.Value(check.TotalScore), e.PublishedAt.Value(time.Now()), e.PublishedBy.Value(s.User), e.UpdatedBy.Value(s.User))
	return err
}

// Course authors can select a paper without gaining access to its questions.
func (*courseService) FinalPapers(
	s *Scope,
	page dto.PageQuery,
) (dto.PageResult[dto.FinalPaper], error) {
	var out dto.PageResult[dto.FinalPaper]
	p, v, i := s.Q.Paper, s.Q.PaperVersion, s.Q.PaperItem
	q := p.Join(v, v.PaperID.EqCol(p.ID), v.ID.EqCol(p.PublishedVersionID), v.OrganizationID.EqCol(p.OrganizationID)).
		Where(v.PublishedAt.IsNotNull())
	total, err := q.Count()
	out = dto.NewPageResult[dto.FinalPaper](nil, total)
	if err != nil || int64(page.Offset()) >= total {
		return out, err
	}
	err = q.Select(p.ID, v.ID.As("version_id"), v.VersionNo, v.Title.As("name")).
		Order(p.ID.Desc()).
		Offset(page.Offset()).
		Limit(page.PageSize).
		Scan(&out.Items)
	if err != nil {
		return out, err
	}
	byVersion := map[uint64]*dto.FinalPaper{}
	var ids []uint64
	for j := range out.Items {
		r := &out.Items[j]
		byVersion[r.VersionID] = r
		ids = append(ids, r.VersionID)
	}
	var groups []struct {
		PaperVersionID uint64
		DefaultPoints  bool
		Count, Points  int
	}
	err = i.Select(i.PaperVersionID, i.DefaultPoints, i.ID.Count().As("count"), i.Points.Sum().As("points")).
		Where(i.PaperVersionID.In(ids...)).
		Group(i.PaperVersionID, i.DefaultPoints).
		Scan(&groups)
	for _, g := range groups {
		r := byVersion[g.PaperVersionID]
		r.Count += g.Count
		r.Total += g.Points
		if !g.DefaultPoints {
			r.AITotal += g.Points
		}
	}
	return out, err
}

// Aggregate exam attempts for the page, keeping grades from superseded papers out of current results.
func (*courseService) attachFinals(
	s *Scope,
	ids []uint64,
	totals map[uint64]dto.LearningProgress,
) error {
	e, c, x, a := s.Q.CourseEnrollment, s.Q.Course, s.Q.Exam, s.Q.ExamAttempt
	credited := a.As("credited")
	var rows []struct {
		EnrollmentID                                        uint64
		ExamID                                              string
		DurationSeconds, PassScore, TotalScore, MaxAttempts int
		PassedAttemptID                                     *string
		AttemptID                                           string
		AttemptNo                                           int
		Status                                              string
		Score                                               *int
		Passed                                              *bool
	}
	err := e.Join(c, c.ID.EqCol(e.CourseID), c.OrganizationID.EqCol(e.OrganizationID)).
		LeftJoin(credited, credited.ID.EqCol(e.PassedAttemptID), credited.OrganizationID.EqCol(e.OrganizationID)).
		Join(x, c.FinalExamID.IsNotNull(), x.OrganizationID.EqCol(c.OrganizationID), x.CourseID.EqCol(c.ID),
			field.Or(x.ID.EqCol(credited.ExamID), field.And(e.PassedAttemptID.IsNull(), x.ID.EqCol(c.FinalExamID))),
		).
		LeftJoin(a, a.ExamID.EqCol(x.ID), a.UserID.EqCol(e.UserID), a.OrganizationID.EqCol(e.OrganizationID)).
		Where(e.ID.In(ids...)).
		Select(e.ID.As("enrollment_id"), e.PassedAttemptID, x.ID.As("exam_id"), x.DurationSeconds, x.PassScore, x.TotalScore, x.MaxAttempts, a.ID.As("attempt_id"), a.AttemptNo, a.Status, a.Score, a.Passed).
		Order(a.AttemptNo.Desc()).Scan(&rows)
	if err != nil {
		return err
	}
	for _, r := range rows {
		item := totals[r.EnrollmentID]
		if (item.CompletedAt != nil && r.PassedAttemptID == nil) ||
			(r.PassedAttemptID != nil && *r.PassedAttemptID != r.AttemptID) {
			continue
		}
		f := item.FinalExam
		if f == nil {
			f = &dto.FinalExam{
				ID:              r.ExamID,
				DurationSeconds: r.DurationSeconds,
				PassScore:       r.PassScore,
				TotalScore:      r.TotalScore,
				MaxAttempts:     r.MaxAttempts,
				Attempts:        r.AttemptNo,
			}
			switch {
			case r.Status == string(enums.ExamAttemptStatusInProgress):
				f.State = "in_progress"
				f.ActiveID = r.AttemptID
			case r.AttemptID != "" && r.Passed == nil:
				f.State = "grading"
			case item.CompletedChapterCount != item.ChapterCount:
				f.State = "locked"
			case r.Passed != nil && *r.Passed:
				f.State = "passed"
			case r.AttemptNo == 0:
				f.State = "pending"
			case r.MaxAttempts > 0 && r.AttemptNo >= r.MaxAttempts:
				f.State = "exhausted"
			default:
				f.State = "failed"
			}
			item.FinalExam = f
			totals[r.EnrollmentID] = item
		}
		if r.Score != nil && (f.Score == nil || *r.Score > *f.Score) {
			f.Score = r.Score
		}
	}
	return nil
}

func lockedFinal(x *model.Exam) *dto.FinalExam {
	return &dto.FinalExam{
		ID:              x.ID,
		State:           "locked",
		DurationSeconds: *x.DurationSeconds,
		PassScore:       *x.PassScore,
		TotalScore:      *x.TotalScore,
		MaxAttempts:     x.MaxAttempts,
	}
}

// Only the first start creates a participant. The course lock serializes
// publication with admission. The participant lock serializes duplicate starts.
func (*courseService) admitFinal(s *Scope, exam *model.Exam) error {
	c, e, p := s.Q.Course, s.Q.CourseEnrollment, s.Q.ExamParticipant
	if _, err := c.Clauses(clause.Locking{Strength: "SHARE"}).Where(c.ID.Eq(*exam.CourseID), c.FinalExamID.Eq(exam.ID), c.Status.Eq(model.CourseStatusListed)).First(); err != nil {
		return err
	}
	row, err := e.Where(e.CourseID.Eq(*exam.CourseID), e.UserID.Eq(s.User)).First()
	if err != nil {
		return err
	}
	if row.ChaptersCompletedAt == nil {
		return conflict("请先学完全部章节")
	}
	if row.CompletedAt != nil {
		return conflict("课程已完成，无需再次考核")
	}
	n, err := p.Where(p.ExamID.Eq(exam.ID), p.UserID.Eq(s.User)).Count()
	if err != nil || n > 0 {
		return err
	}
	u, d := s.Q.User, s.Q.Department
	user, err := u.Where(u.ID.Eq(s.User)).First()
	if err != nil {
		return err
	}
	member := model.ExamParticipant{
		ExamID:           exam.ID,
		UserID:           s.User,
		DisplayName:      examUserName(user),
		DepartmentID:     user.DepartmentID,
		MatchedAudiences: "[]",
	}
	if user.DepartmentID != nil {
		dept, err := d.Where(d.ID.Eq(*user.DepartmentID)).First()
		if err != nil && !missing(err) {
			return err
		}
		if dept != nil {
			member.DepartmentName = &dept.Name
		}
	}
	return p.Clauses(clause.OnConflict{DoNothing: true}).Create(&member)
}

// Called in the same transaction as automatic, manual and AI scoring.
// The learner gets credit for the submission time, not the grader's turnaround.
func (*courseService) creditFinal(s *Scope, exam *model.Exam, attempt *model.ExamAttempt) error {
	if err := CourseService.recordCourseCredit(s, exam, attempt); err != nil {
		return err
	}
	return CertificateService.gradedAward(s, exam, attempt)
}

func (*courseService) recordCourseCredit(
	s *Scope,
	exam *model.Exam,
	attempt *model.ExamAttempt,
) error {
	if exam.CourseID == nil || attempt.Passed == nil || !*attempt.Passed ||
		attempt.SubmittedAt == nil {
		return nil
	}
	c, e := s.Q.Course, s.Q.CourseEnrollment
	row, err := e.Clauses(lock).
		Where(e.CourseID.Eq(*exam.CourseID), e.UserID.Eq(attempt.UserID)).
		First()
	if err != nil {
		return err
	}
	if row.CompletedAt != nil {
		return nil
	}
	n, err := c.Where(c.ID.Eq(*exam.CourseID), c.FinalExamID.Eq(exam.ID)).Count()
	if err != nil || n == 0 {
		return err
	}
	updates := []field.AssignExpr{e.PassedAttemptID.Value(attempt.ID)}
	if row.ChaptersCompletedAt != nil {
		at := *attempt.SubmittedAt
		if row.ChaptersCompletedAt.After(at) {
			at = *row.ChaptersCompletedAt
		}
		updates = append(updates, e.CompletedAt.Value(at))
	}
	_, err = e.Where(e.ID.Eq(row.ID)).UpdateSimple(updates...)
	return err
}
