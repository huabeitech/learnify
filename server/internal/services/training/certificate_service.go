package training

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/tenant"

	"github.com/google/uuid"
)

var CertificateService = &certificateService{}

type certificateService struct{}

type Design struct {
	Pages    []CertificatePage `json:"pages,omitempty"`
	Title    string            `json:"title"`
	Issuer   string            `json:"issuer"`
	Body     string            `json:"body"`
	Style    string            `json:"style"`
	Prefix   string            `json:"prefix"`
	Duration int               `json:"duration"`
	Unit     string            `json:"unit"`
	Logo     string            `json:"logo"`
	Seal     string            `json:"seal"`
}
type Certificate struct {
	ID        uint64 `json:"id"`
	Name      string `json:"name"`
	Design    Design `json:"design"`
	Enabled   bool   `json:"enabled"`
	Public    bool   `json:"public"`
	RuleCount int64  `json:"ruleCount"`
	Count     int64  `json:"count"`
}
type Option struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Department   string  `json:"department,omitempty"`
	RuleID       uint64  `json:"ruleId,omitempty"`
	Condition    string  `json:"condition,omitempty"`
	DepartmentID *uint64 `json:"departmentId,omitempty"`
}
type CertificateOptions struct {
	Organization string   `json:"organization"`
	Sources      []Option `json:"sources"`
	People       []Option `json:"people"`
}

func (*certificateService) Options(
	s *Scope,
	people bool,
) (out CertificateOptions, err error) {
	o := s.Q.Organization
	org, err := o.Where(o.ID.Eq(tenant.ID(s.DB))).First()
	if err != nil {
		return out, err
	}
	out.Organization = org.Name
	if people {
		d := s.Q.Department
		deps, err := d.Find()
		if err != nil {
			return out, err
		}
		names := map[uint64]string{}
		for _, v := range deps {
			names[v.ID] = v.Name
		}
		u := s.Q.User
		users, err := u.Select(u.ID, u.DisplayName, u.Username, u.DepartmentID).
			Where(u.Status.Eq(1)).
			Order(u.Username).
			Find()
		if err != nil {
			return out, err
		}
		for _, v := range users {
			dep := ""
			if v.DepartmentID != nil {
				dep = names[*v.DepartmentID]
			}
			out.People = append(
				out.People,
				Option{
					ID:           v.ID,
					Name:         strings.TrimSpace(v.DisplayName + " (" + v.Username + ")"),
					Department:   dep,
					DepartmentID: v.DepartmentID,
				},
			)
		}
		return out, nil
	}
	c := s.Q.Course
	cs, err := c.Select(c.ID, c.Title, c.FinalExamID).
		Where(c.Status.Neq(model.CourseStatusDraft)).
		Order(c.ID.Desc()).
		Find()
	if err != nil {
		return out, err
	}
	for _, v := range cs {
		condition := "完成全部章节"
		if v.FinalExamID != nil {
			condition = "完成全部章节并通过结课考核"
		}
		out.Sources = append(
			out.Sources,
			Option{Condition: condition, ID: fmt.Sprint("course:", v.ID), Name: "课程 · " + v.Title},
		)
	}
	e := s.Q.Exam
	es, err := e.Select(e.ID, e.Title, e.PassScore).
		Where(e.CourseID.IsNull(), e.PassScore.IsNotNull(), e.PublishedAt.IsNotNull()).
		Order(e.PublishedAt.Desc()).
		Find()
	if err != nil {
		return out, err
	}
	for _, v := range es {
		out.Sources = append(
			out.Sources,
			Option{
				Condition: fmt.Sprintf("考试通过（%d 分及格）且成绩已公布", *v.PassScore),
				ID:        "exam:" + v.ID,
				Name:      "考试 · " + v.Title,
			},
		)
	}
	r := s.Q.CertificateRule
	rules, err := r.Select(r.ID, r.Source).Find()
	if err != nil {
		return out, err
	}
	bound := map[string]uint64{}
	for _, rule := range rules {
		bound[rule.Source] = rule.ID
	}
	for j := range out.Sources {
		out.Sources[j].RuleID = bound[out.Sources[j].ID]
	}
	return out, nil
}

func (*certificateService) List(
	s *Scope,
	p dto.PageQuery,
	k string,
) (dto.PageResult[Certificate], error) {
	var out dto.PageResult[Certificate]
	c, r, i := s.Q.Certificate, s.Q.CertificateRule, s.Q.CertificateIssue
	q := c.Where(c.Name.Like("%" + k + "%"))
	total, err := q.Count()
	if err != nil {
		return out, err
	}
	rows, err := q.Order(c.ID.Desc()).Offset(p.Offset()).Limit(p.PageSize).Find()
	if err != nil {
		return out, err
	}
	ids := make([]uint64, 0, len(rows))
	for _, v := range rows {
		ids = append(ids, v.ID)
	}
	if len(ids) == 0 {
		return dto.NewPageResult(out.Items, total), nil
	}
	var ruleCounts []struct {
		CertificateID uint64
		Total         int64
	}
	if err = r.Select(r.CertificateID, r.ID.Count().As("total")).Where(r.CertificateID.In(ids...)).Group(r.CertificateID).Scan(&ruleCounts); err != nil {
		return out, err
	}
	byCertificate := map[uint64]int64{}
	for _, row := range ruleCounts {
		byCertificate[row.CertificateID] = row.Total
	}
	var counts []struct {
		CertificateID uint64
		Total         int64
	}
	if err = i.Select(i.CertificateID, i.ID.Count().As("total")).Where(i.CertificateID.In(ids...), i.CreatedAt.Lte(time.Now())).Group(i.CertificateID).Scan(&counts); err != nil {
		return out, err
	}
	totals := map[uint64]int64{}
	for _, row := range counts {
		totals[row.CertificateID] = row.Total
	}
	for _, v := range rows {
		x := Certificate{
			ID:        v.ID,
			Name:      v.Name,
			Enabled:   v.Enabled,
			Public:    v.Public,
			RuleCount: byCertificate[v.ID],
		}
		if err = json.Unmarshal([]byte(v.Design), &x.Design); err != nil {
			return out, err
		}

		x.Count = totals[v.ID]
		out.Items = append(out.Items, x)
	}
	return dto.NewPageResult(out.Items, total), nil
}

var prefixPattern = regexp.MustCompile("^[A-Z0-9]{1,12}$")

func validArt(src string) bool {
	if src == "" {
		return true
	}
	raw, ok := strings.CutPrefix(src, "data:image/png;base64,")
	if !ok || len(raw) > 200000 {
		return false
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return false
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > 800 || cfg.Height > 800 {
		return false
	}
	_, err = png.Decode(bytes.NewReader(data))
	return err == nil
}
func requiredText(v string, n int) bool {
	return strings.TrimSpace(v) != "" && utf8.RuneCountInString(v) <= n
}
func (in Certificate) validate() error {
	d := in.Design
	if len(d.Pages) > 0 {
		if err := d.validatePages(); err != nil {
			return err
		}
	}
	if !requiredText(in.Name, 60) ||
		(len(d.Pages) == 0 && (!requiredText(d.Title, 40) || !requiredText(d.Body, 180))) ||
		!requiredText(d.Issuer, 60) ||
		!prefixPattern.MatchString(d.Prefix) ||
		!validArt(d.Logo) ||
		!validArt(d.Seal) {
		return invalid("请检查证书名称、标题、正文、颁发单位、图片或编号前缀")
	}
	switch d.Style {
	case "blue", "gold", "red", "ink":
	default:
		return invalid("请选择证书样式")
	}
	switch d.Unit {
	case "forever":
	case "year", "month", "day":
		if d.Duration < 1 || d.Duration > 3650 || d.Unit == "year" && d.Duration > 100 ||
			d.Unit == "month" && d.Duration > 1200 {
			return invalid("有效期超出范围")
		}
	default:
		return invalid("有效期单位无效")
	}
	return nil
}
func (*certificateService) Save(s *Scope, in Certificate) (uint64, error) {
	if err := in.validate(); err != nil {
		return 0, err
	}
	err := s.Tx(func(tx *Scope) error {
		if err := tx.lockOrganizationTreeWrites(); err != nil {
			return err
		}
		c, r := tx.Q.Certificate, tx.Q.CertificateRule
		data, err := json.Marshal(in.Design)
		if err != nil {
			return err
		}
		if in.ID == 0 {
			row := model.Certificate{
				Name:    in.Name,
				Design:  string(data),
				Enabled: in.Enabled,
				Public:  in.Public,
			}
			if err = c.Create(&row); err != nil {
				return err
			}
			in.ID = row.ID
		} else {
			if _, err = c.Clauses(lock).Where(c.ID.Eq(in.ID)).First(); err != nil {
				return err
			}
			if _, err = c.Where(c.ID.Eq(in.ID)).UpdateSimple(c.Name.Value(in.Name), c.Design.Value(string(data)), c.Enabled.Value(in.Enabled), c.Public.Value(in.Public)); err != nil {
				return err
			}
		}
		// Editing content may invalidate variables used by an existing source.
		if strings.Contains(in.Design.text(), "【课程名称】") ||
			strings.Contains(in.Design.text(), "【考试") {
			rules, err := r.Where(r.CertificateID.Eq(in.ID)).Find()
			if err != nil {
				return err
			}
			for _, rule := range rules {
				if err = tx.validateSource(rule.Source, in.Design.text()); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return in.ID, err
}
func (s *Scope) validateSource(key, body string) error {
	kind, id, _ := strings.Cut(key, ":")
	switch kind {
	case "course":
		n, err := strconv.ParseUint(id, 10, 64)
		if err != nil || fmt.Sprint(n) != id {
			return invalid("课程无效")
		}
		c := s.Q.Course
		row, err := c.Where(c.ID.Eq(n), c.Status.Neq(model.CourseStatusDraft)).First()
		if err != nil {
			return err
		}
		if row.FinalExamID == nil &&
			(strings.Contains(body, "【考试成绩】") || strings.Contains(body, "【考试名称】")) {
			return invalid("无考核课程不能使用考试变量")
		}
	case "exam":
		if parsed, err := uuid.Parse(id); err != nil || parsed.String() != id {
			return invalid("考试无效")
		}
		e := s.Q.Exam
		if _, err := e.Where(e.ID.Eq(id), e.CourseID.IsNull(), e.PublishedAt.IsNotNull(), e.PassScore.IsNotNull()).First(); err != nil {
			return err
		}
		if strings.Contains(body, "【课程名称】") {
			return invalid("独立考试不能使用课程变量")
		}
	default:
		return invalid("发放来源无效")
	}
	return nil
}
func (*certificateService) Delete(s *Scope, id uint64) error {
	return s.Tx(func(tx *Scope) error {
		c, r, i := tx.Q.Certificate, tx.Q.CertificateRule, tx.Q.CertificateIssue
		if _, err := c.Clauses(lock).Where(c.ID.Eq(id)).First(); err != nil {
			return err
		}
		n, err := i.Where(i.CertificateID.Eq(id)).Count()
		if err != nil {
			return err
		}
		if n > 0 {
			return conflict("已有发放记录，只能停用")
		}
		n, err = r.Where(r.CertificateID.Eq(id)).Count()
		if err != nil {
			return err
		}
		if n > 0 {
			return conflict("请先删除关联的发放规则")
		}
		_, err = c.Where(c.ID.Eq(id)).Delete()
		return err
	})
}

// Expiration is exclusive. Clamp month ends instead of overflowing into the next month.
func (d Design) expires(at time.Time) *time.Time {
	if d.Unit == "forever" {
		return nil
	}
	y, m, day := at.In(time.Local).Date()
	start := time.Date(y, m, day, 0, 0, 0, 0, time.Local)
	if d.Unit == "day" {
		return ptr(start.AddDate(0, 0, d.Duration))
	}
	months := d.Duration
	if d.Unit == "year" {
		months *= 12
	}
	next := time.Date(y, m+time.Month(months), 1, 0, 0, 0, 0, time.Local)
	return ptr(next.AddDate(0, 0, min(day-1, next.AddDate(0, 1, -1).Day()-1)))
}

type Issue struct {
	ID         uint64     `json:"id"`
	Number     string     `json:"number"`
	Token      string     `json:"token"`
	Holder     string     `json:"holder"`
	Name       string     `json:"name"`
	Department string     `json:"department"`
	Source     string     `json:"source"`
	Date       string     `json:"date"`
	Achieved   string     `json:"achieved"`
	Until      string     `json:"until"`
	Status     string     `json:"status"`
	Reason     string     `json:"reason"`
	Proof      Proof      `json:"proof"`
	Note       string     `json:"note"`
	Actor      string     `json:"actor"`
	RevokedBy  string     `json:"revokedBy"`
	RevokedAt  *time.Time `json:"revokedAt"`
}

func issueView(x *model.CertificateIssue, now time.Time) (Issue, error) {
	out := Issue{
		ID:         x.ID,
		Number:     x.Number,
		Token:      x.Token,
		Holder:     x.Holder,
		Name:       x.Name,
		Department: x.Department,
		Source:     x.Source,
		Date:       x.CreatedAt.In(time.Local).Format(time.DateOnly),
		Achieved:   x.AchievedAt.In(time.Local).Format(time.DateOnly),
		Until:      "长期有效",
		Status:     "有效",
		Reason:     x.Reason,
		Note:       x.Note,
		Actor:      x.CreatedBy,
		RevokedBy:  x.RevokedBy,
		RevokedAt:  x.RevokedAt,
	}
	if x.ExpiresAt != nil {
		out.Until = x.ExpiresAt.In(time.Local).AddDate(0, 0, -1).Format(time.DateOnly)
	}
	switch {
	case x.RevokedAt != nil:
		out.Status = "已撤销"
	case x.Review:
		out.Status = "待核查"
	case x.ExpiresAt != nil && !x.ExpiresAt.After(now):
		out.Status = "已过期"
	case x.ExpiresAt != nil && !x.ExpiresAt.After(now.AddDate(0, 0, 30)):
		out.Status = "即将到期"
	}
	err := json.Unmarshal([]byte(x.Snapshot), &out.Proof)
	return out, err
}

type IssueQuery struct{ Rule, Certificate, Keyword, Status, Source, Department, From, To, Expiry string }

func (*certificateService) Issues(
	s *Scope,
	page dto.PageQuery,
	f IssueQuery,
	mine bool,
) (dto.PageResult[Issue], error) {
	var out dto.PageResult[Issue]
	i := s.Q.CertificateIssue
	q := i.Where(i.CreatedAt.Lte(time.Now()))
	if mine {
		q = q.Where(i.UserID.Eq(s.User))
	}
	if f.Rule != "" {
		id, err := strconv.ParseUint(f.Rule, 10, 64)
		if err != nil || id == 0 {
			return out, invalid("规则无效")
		}
		q = q.Where(i.RuleID.Eq(id))
	}
	if f.Certificate != "" {
		id, err := strconv.ParseUint(f.Certificate, 10, 64)
		if err != nil || id == 0 {
			return out, invalid("证书编号无效")
		}
		q = q.Where(i.CertificateID.Eq(id))
	}
	if f.Keyword != "" {
		k := "%" + f.Keyword + "%"
		q = q.Where(i.Where(i.Name.Like(k)).Or(i.Holder.Like(k)).Or(i.Number.Like(k)))
	}
	if f.Department != "" {
		q = q.Where(i.Department.Eq(f.Department))
	}
	if f.Source != "" {
		q = q.Where(i.Source.Eq(f.Source))
	}
	if f.From != "" {
		at, err := time.ParseInLocation(time.DateOnly, f.From, time.Local)
		if err != nil {
			return out, invalid("日期无效")
		}
		q = q.Where(i.CreatedAt.Gte(at))
	}
	if f.To != "" {
		at, err := time.ParseInLocation(time.DateOnly, f.To, time.Local)
		if err != nil {
			return out, invalid("日期无效")
		}
		q = q.Where(i.CreatedAt.Lt(at.AddDate(0, 0, 1)))
	}
	if f.Expiry != "" {
		at, err := time.ParseInLocation(time.DateOnly, f.Expiry, time.Local)
		if err != nil {
			return out, invalid("日期无效")
		}
		q = q.Where(i.ExpiresAt.Lte(at.AddDate(0, 0, 1)))
	}
	now := time.Now()
	soon := now.AddDate(0, 0, 30)
	if f.Status != "" && f.Status != "已撤销" {
		q = q.Where(i.RevokedAt.IsNull(), i.Review.Is(f.Status == "待核查"))
	}
	switch f.Status {
	case "", "待核查":
	case "已撤销":
		q = q.Where(i.RevokedAt.IsNotNull())
	case "已过期":
		q = q.Where(i.ExpiresAt.Lte(now))
	case "即将到期":
		q = q.Where(i.ExpiresAt.Gt(now), i.ExpiresAt.Lte(soon))
	case "有效":
		q = q.Where(i.Where(i.ExpiresAt.IsNull()).Or(i.ExpiresAt.Gt(soon)))
	default:
		return out, invalid("证书状态无效")
	}
	total, err := q.Count()
	if err != nil {
		return out, err
	}
	rows, err := q.Order(i.ID.Desc()).Offset(page.Offset()).Limit(page.PageSize).Find()
	if err != nil {
		return out, err
	}
	names := map[string]string{}
	if !mine {
		var ids []string
		for _, v := range rows {
			for _, uid := range []string{v.CreatedBy, v.RevokedBy} {
				if uid != "" {
					ids = append(ids, uid)
				}
			}
		}
		if len(ids) > 0 {
			u := s.Q.User
			people, err := u.Select(u.ID, u.Username, u.DisplayName).Where(u.ID.In(ids...)).Find()
			if err != nil {
				return out, err
			}
			for _, person := range people {
				names[person.ID] = person.Username
				if person.DisplayName != "" {
					names[person.ID] = person.DisplayName + " (" + person.Username + ")"
				}
			}
		}
	}
	for _, row := range rows {
		v, err := issueView(row, now)
		if err != nil {
			return out, err
		}
		if mine {
			v.Actor = ""
			v.Note = ""
			v.Reason = ""
			v.RevokedBy = ""
		} else {
			if name := names[v.Actor]; name != "" {
				v.Actor = name
			}
			if name := names[v.RevokedBy]; name != "" {
				v.RevokedBy = name
			}
		}
		out.Items = append(out.Items, v)
	}
	return dto.NewPageResult(out.Items, total), nil
}

type Verification struct {
	Name   string `json:"name"`
	Number string `json:"number"`
	Holder string `json:"holder"`
	Issuer string `json:"issuer"`
	Date   string `json:"date"`
	Until  string `json:"until"`
	Status string `json:"status"`
}

func (*certificateService) Verify(
	s *Scope,
	token string,
	public, manager bool,
) (Verification, error) {
	var out Verification
	i, c := s.Q.CertificateIssue, s.Q.Certificate
	q := i.Where(i.Token.Eq(token), i.CreatedAt.Lte(time.Now()))
	if !public && !manager {
		q = q.Where(i.UserID.Eq(s.User))
	}
	x, err := q.First()
	denied := httpx.NewError(httpx.CodeNotFound, "未找到证书或未开放查验")
	if missing(err) {
		return out, denied
	}
	if err != nil {
		return out, err
	}
	if public {
		o := s.Q.Organization
		n, err := c.Where(c.OrganizationID.Eq(x.OrganizationID), c.ID.Eq(x.CertificateID), c.Public.Is(true), c.Columns(c.OrganizationID).In(o.Select(o.ID).Where(o.Enabled.Is(true)))).
			Count()
		if err != nil {
			return out, err
		}
		if n == 0 {
			return out, denied
		}
	}
	v, err := issueView(x, time.Now())
	if err != nil {
		return out, err
	}
	holder := v.Holder
	if public && holder != "" {
		holder = string([]rune(holder)[0]) + "**"
	}
	return Verification{v.Name, v.Number, holder, v.Proof.Issuer, v.Date, v.Until, v.Status}, nil
}
