package training

import (
	"encoding/json"
	"time"

	"gorm.io/gen/field"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
)

func (s *Scope) finalSettings(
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

func (s *Scope) deleteFinalDraft(course uint64) error {
	e, r := s.Q.Exam, s.Q.ExamRule
	drafts := e.Where(e.CourseID.Eq(course), e.PublishedAt.IsNull())
	if _, err := r.Where(r.Columns(r.ExamID).In(drafts.Select(e.ID))).Delete(); err != nil {
		return err
	}
	_, err := drafts.Delete()
	return err
}

// The caller holds the course lock. A published sitting never changes its rules.
func (s *Scope) saveFinalExam(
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
			_, prior, _, err := s.finalSettings(course.ID, *id)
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
	if err := s.deleteFinalDraft(course.ID); err != nil {
		return err
	}
	if cfg != nil && reuse == nil {
		if cfg.MaxAttempts < 0 || cfg.MaxAttempts > 2147483647 || cfg.DurationSeconds < 1 ||
			cfg.DurationSeconds > 2147483647 ||
			cfg.PassScore < 1 ||
			cfg.PassScore > examPointsLimit*examQuestionLimit {
			return invalid("请检查考核时长、考试次数和及格分")
		}
		version, err := s.examPaperVersion(cfg.PaperID)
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

func (s *Scope) publishFinalExam(course uint64, content model.CourseContent, old *string) error {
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
	x, _, rule, err := s.finalSettings(course, *id)
	if err != nil || x.PublishedAt != nil {
		return err
	}
	check, questions, err := s.buildExamSources(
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
func (*trainingService) FinalPapers(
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
