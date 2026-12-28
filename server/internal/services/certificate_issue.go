package services

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/certificate"
	"learnify/server/internal/tenant"

	"github.com/google/uuid"
)

type Proof struct {
	certificate.Design
	Course       string    `json:"course"`
	Exam         string    `json:"exam"`
	Score        *int      `json:"score"`
	Pass         *int      `json:"pass"`
	Organization string    `json:"organization"`
	Confirmed    time.Time `json:"confirmed"`
}
type Candidate struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Date string `json:"date"`
	Skip string `json:"skip"`
}
type AwardInput struct {
	RuleID *uint64 `json:"ruleId"`

	Users   []string `json:"users"`
	Date    string   `json:"date"`
	Note    string   `json:"note"`
	Confirm bool     `json:"confirm"`
}
type achievement struct {
	user, source, attempt string
	at                    time.Time
}

func (*certificateService) issue(
	s *Scope,
	c *model.Certificate,
	a achievement,
	note, actor string,
	save bool, ruleID *uint64,
) (Candidate, error) {
	out := Candidate{ID: a.user, Date: a.at.In(time.Local).Format(time.DateOnly)}
	u, i := s.Q.User, s.Q.CertificateIssue
	person, err := u.Where(u.ID.Eq(a.user)).First()
	if err != nil {
		return out, err
	}
	out.Name = person.DisplayName
	if out.Name == "" {
		out.Name = person.Username
	}
	if person.Status != 1 || out.Name == "" {
		out.Skip = "人员不可用"
		return out, nil
	}
	key := fmt.Sprintf("%d/%s/%s", tenant.ID(s.DB), a.source, a.user)
	if a.source == "manual" {
		key += fmt.Sprintf("/%d/%s", c.ID, out.Date)
	}
	now := time.Now()
	exists, err := i.Where(i.Evidence.Eq(key)).Count()
	if err != nil {
		return out, err
	}
	if exists > 0 {
		out.Skip = "已处理该达标记录"
		return out, nil
	}
	if a.source == "manual" {
		active, err := i.Where(i.UserID.Eq(a.user), i.CertificateID.Eq(c.ID), i.RevokedAt.IsNull()).
			Where(i.Where(i.ExpiresAt.IsNull()).Or(i.ExpiresAt.Gt(now))).
			Count()
		if err != nil {
			return out, err
		}
		if active > 0 {
			out.Skip = "已有未到期证书"
			return out, nil
		}
	}
	var proof Proof
	if err = json.Unmarshal([]byte(c.Design), &proof.Design); err != nil {
		return out, err
	}
	expires := certificateExpiry(proof.Design, a.at)
	if expires != nil && !expires.After(now) {
		out.Skip = "达标记录已过期"
		return out, nil
	}
	proof.Confirmed = a.at
	if id, ok := strings.CutPrefix(a.source, "course:"); ok {
		cid, _ := strconv.ParseUint(id, 10, 64)
		q := s.Q.Course
		course, err := q.Where(q.ID.Eq(cid)).First()
		if err != nil {
			return out, err
		}
		proof.Course = course.Title
	}
	if a.attempt != "" {
		x, e := s.Q.ExamAttempt, s.Q.Exam
		attempt, err := x.Where(x.ID.Eq(a.attempt), x.UserID.Eq(a.user)).First()
		if err != nil {
			return out, err
		}
		exam, err := e.Where(e.ID.Eq(attempt.ExamID)).First()
		if err != nil {
			return out, err
		}
		if attempt.Passed == nil || !*attempt.Passed || attempt.Score == nil ||
			exam.PassScore == nil ||
			attempt.IntegrityStatus != "" && attempt.IntegrityStatus != "completed" {
			out.Skip = "成绩待核查"
			return out, nil
		}
		// Ordinary exam results remain private until the exam ends. Schedule visibility
		// at the same boundary, including administrative and verification reads.
		if exam.CourseID == nil {
			if exam.EndAt == nil {
				out.Skip = "考试尚未设置结束时间"
				return out, nil
			}
			if exam.EndAt.After(now) {
				if actor != "" {
					out.Skip = "成绩尚未公布"
					return out, nil
				}
				now = *exam.EndAt
			}
		}
		proof.Exam, proof.Score, proof.Pass = exam.Title, attempt.Score, exam.PassScore
		if attempt.ReviewedAt != nil {
			proof.Confirmed = *attempt.ReviewedAt
		}
	}
	if proof.Course == "" && strings.Contains(proof.Text(), "【课程名称】") ||
		proof.Exam == "" &&
			(strings.Contains(proof.Text(), "【考试名称】") || strings.Contains(proof.Text(), "【考试成绩】")) {
		out.Skip = "正文变量与来源不匹配"
		return out, nil
	}
	if !save {
		return out, nil
	}
	o := s.Q.Organization
	org, err := o.Where(o.ID.Eq(tenant.ID(s.DB))).First()
	if err != nil {
		return out, err
	}
	proof.Organization = org.Name
	dep := ""
	if person.DepartmentID != nil {
		d := s.Q.Department
		row, err := d.Where(d.ID.Eq(*person.DepartmentID)).First()
		if err != nil && !missing(err) {
			return out, err
		}
		if row != nil {
			dep = row.Name
		}
	}
	data, err := json.Marshal(proof)
	if err != nil {
		return out, err
	}
	number := proof.Prefix + "-" + now.Format(
		"20060102",
	) + "-" + strings.ToUpper(
		strings.ReplaceAll(uuid.NewString(), "-", "")[:16],
	)
	return out, i.Create(
		&model.CertificateIssue{
			UserID: a.user, RuleID: ruleID,
			CertificateID: c.ID,
			Name:          c.Name,
			Token:         uuid.NewString(),
			Number:        number,
			Holder:        out.Name,
			Department:    dep,
			Snapshot:      string(data),
			Evidence:      key,
			Source:        a.source,
			AttemptID:     a.attempt,
			AchievedAt:    a.at,
			ExpiresAt:     expires,
			CreatedAt:     now,
			CreatedBy:     actor,
			Note:          note,
		},
	)
}

func (*certificateService) awardAutomatic(s *Scope, a achievement) error {
	r, c := s.Q.CertificateRule, s.Q.Certificate
	rule, err := r.Where(r.Source.Eq(a.source), r.Enabled.Is(true)).First()
	if missing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if a.at.Before(rule.EffectiveAt) {
		return nil
	}
	row, err := c.Clauses(lock).Where(c.ID.Eq(rule.CertificateID), c.Enabled.Is(true)).First()
	if missing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = r.Clauses(lock).
		Where(r.ID.Eq(rule.ID), r.CertificateID.Eq(row.ID), r.Enabled.Is(true), r.EffectiveAt.Lte(a.at)).
		First()
	if missing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = CertificateService.issue(s, row, a, "系统自动颁发", "", true, &rule.ID)
	return err
}
func (*certificateService) courseAward(s *Scope, id uint64) error {
	e := s.Q.CourseEnrollment
	row, err := e.Where(e.ID.Eq(id)).First()
	if err != nil || row.CompletedAt == nil {
		return err
	}
	return CertificateService.awardAutomatic(s,
		achievement{
			row.UserID,
			fmt.Sprint("course:", row.CourseID),
			text(row.PassedAttemptID),
			*row.CompletedAt,
		},
	)
}

func (*certificateService) gradedAward(
	s *Scope,
	exam *model.Exam,
	attempt *model.ExamAttempt,
) error {
	if attempt.Passed == nil || !*attempt.Passed || attempt.SubmittedAt == nil {
		i := s.Q.CertificateIssue
		_, err := i.Where(i.AttemptID.Eq(attempt.ID), i.RevokedAt.IsNull()).
			UpdateSimple(i.Review.Value(true))
		return err
	}
	if exam.CourseID == nil {
		return CertificateService.awardAutomatic(s,
			achievement{attempt.UserID, "exam:" + exam.ID, attempt.ID, *attempt.SubmittedAt},
		)
	}
	e := s.Q.CourseEnrollment
	row, err := e.Where(e.UserID.Eq(attempt.UserID), e.CourseID.Eq(*exam.CourseID), e.PassedAttemptID.Eq(attempt.ID)).
		First()
	if missing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return CertificateService.courseAward(s, row.ID)
}

func (*certificateService) candidates(
	s *Scope,
	source string,
	in AwardInput,
) ([]achievement, error) {
	var entries []achievement
	if len(in.Users) > 2000 || len(in.Note) > 1500 {
		return nil, invalid("请缩小发放范围或缩短说明")
	}
	if source == "manual" {
		date, err := time.ParseInLocation(time.DateOnly, in.Date, time.Local)
		if err != nil || date.After(time.Now()) || date.Year() < 1900 || len(in.Users) == 0 ||
			!certificate.RequiredText(in.Note, 500) {
			return nil, invalid("请选择人员、有效达标日期并填写颁发说明")
		}
		for _, uid := range in.Users {
			if _, err = uuid.Parse(uid); err != nil {
				return nil, invalid("人员无效")
			}
			entries = append(entries, achievement{uid, "manual", "", date})
		}
		return entries, nil
	}
	if cid, ok := strings.CutPrefix(source, "course:"); ok {
		n, _ := strconv.ParseUint(cid, 10, 64)
		e := s.Q.CourseEnrollment
		rows, err := e.Where(e.CourseID.Eq(n), e.CompletedAt.IsNotNull()).Order(e.ID).Find()
		if err != nil {
			return nil, err
		}
		for _, v := range rows {
			entries = append(
				entries,
				achievement{v.UserID, source, text(v.PassedAttemptID), *v.CompletedAt},
			)
		}
	} else {
		a := s.Q.ExamAttempt
		rows, err := a.Where(a.ExamID.Eq(strings.TrimPrefix(source, "exam:")), a.Passed.Is(true), a.SubmittedAt.IsNotNull(), a.IntegrityStatus.In("", "completed")).Order(a.SubmittedAt, a.ID).Find()
		if err != nil {
			return nil, err
		}
		for _, v := range rows {
			entries = append(entries, achievement{v.UserID, source, v.ID, *v.SubmittedAt})
		}
	}
	return entries, nil
}
func (*certificateService) Award(s *Scope, id uint64, in AwardInput) ([]Candidate, error) {
	out := []Candidate{}
	err := s.Tx(func(tx *Scope) error {
		c := tx.Q.Certificate
		row, err := c.Clauses(lock).Where(c.ID.Eq(id), c.Enabled.Is(true)).First()
		if err != nil {
			return err
		}
		source := "manual"
		if in.RuleID != nil {
			r := tx.Q.CertificateRule
			rule, err := r.Clauses(lock).Where(r.ID.Eq(*in.RuleID), r.CertificateID.Eq(id)).First()
			if err != nil {
				return err
			}
			if !rule.Enabled {
				return conflict("请先启用发放规则")
			}
			source = rule.Source
		}
		entries, err := CertificateService.candidates(tx, source, in)
		if err != nil {
			return err
		}
		selected, seen := map[string]bool{}, map[string]bool{}
		for _, uid := range in.Users {
			selected[uid] = true
		}
		if in.Confirm && len(selected) == 0 {
			return invalid("请确认发放名单")
		}
		for _, a := range entries {
			if seen[a.user] || in.Confirm && !selected[a.user] {
				continue
			}
			seen[a.user] = true
			result, err := CertificateService.issue(
				tx,
				row,
				a,
				in.Note,
				tx.User,
				in.Confirm,
				in.RuleID,
			)
			if err != nil {
				return err
			}
			out = append(out, result)
		}
		return nil
	})
	return out, err
}
func (*certificateService) Revoke(s *Scope, id uint64, reason string) error {
	if !certificate.RequiredText(reason, 500) {
		return invalid("请填写撤销原因（最多 500 字）")
	}
	i := s.Q.CertificateIssue
	res, err := i.Where(i.ID.Eq(id), i.RevokedAt.IsNull()).
		UpdateSimple(i.RevokedAt.Value(time.Now()), i.RevokedBy.Value(s.User), i.Reason.Value(reason))
	if err == nil && res.RowsAffected == 0 {
		return conflict("证书不存在或已撤销")
	}
	return err
}
