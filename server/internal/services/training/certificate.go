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
	"learnify/server/internal/tenant"

	"github.com/google/uuid"
)

type Design struct {
	Title    string `json:"title"`
	Issuer   string `json:"issuer"`
	Body     string `json:"body"`
	Style    string `json:"style"`
	Prefix   string `json:"prefix"`
	Duration int    `json:"duration"`
	Unit     string `json:"unit"`
	Logo     string `json:"logo"`
	Seal     string `json:"seal"`
}
type Certificate struct {
	ID      uint64   `json:"id"`
	Name    string   `json:"name"`
	Design  Design   `json:"design"`
	Enabled bool     `json:"enabled"`
	Public  bool     `json:"public"`
	Sources []string `json:"sources"`
	Count   int64    `json:"count"`
}
type Option struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Department   string  `json:"department,omitempty"`
	DepartmentID *uint64 `json:"departmentId,omitempty"`
}
type CertificateOptions struct {
	Organization string   `json:"organization"`
	Sources      []Option `json:"sources"`
	People       []Option `json:"people"`
}

func (s *Service) CertificateOptions(people bool) (out CertificateOptions, err error) {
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
	cs, err := c.Select(c.ID, c.Title).
		Where(c.Status.Neq(model.CourseStatusDraft)).
		Order(c.ID.Desc()).
		Find()
	if err != nil {
		return out, err
	}
	for _, v := range cs {
		out.Sources = append(
			out.Sources,
			Option{ID: fmt.Sprint("course:", v.ID), Name: "课程 · " + v.Title},
		)
	}
	e := s.Q.Exam
	es, err := e.Select(e.ID, e.Title).
		Where(e.CourseID.IsNull(), e.PassScore.IsNotNull(), e.PublishedAt.IsNotNull()).
		Order(e.PublishedAt.Desc()).
		Find()
	if err != nil {
		return out, err
	}
	for _, v := range es {
		out.Sources = append(out.Sources, Option{ID: "exam:" + v.ID, Name: "考试 · " + v.Title})
	}
	return out, nil
}

func (s *Service) Certificates(p dto.PageQuery, k string) (dto.PageResult[Certificate], error) {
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
	rules, err := r.Where(r.CertificateID.In(ids...)).Order(r.ID).Find()
	if err != nil {
		return out, err
	}
	sources := map[uint64][]string{}
	for _, rule := range rules {
		sources[rule.CertificateID] = append(sources[rule.CertificateID], rule.Source)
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
			ID:      v.ID,
			Name:    v.Name,
			Enabled: v.Enabled,
			Public:  v.Public,
			Sources: []string{},
		}
		if err = json.Unmarshal([]byte(v.Design), &x.Design); err != nil {
			return out, err
		}
		x.Sources = append(x.Sources, sources[v.ID]...)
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
	if !requiredText(in.Name, 60) || !requiredText(d.Title, 40) || !requiredText(d.Body, 180) ||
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
	if len(in.Sources) > 100 {
		return invalid("最多关联 100 个来源")
	}
	return nil
}
func (s *Service) SaveCertificate(in Certificate) (uint64, error) {
	if err := in.validate(); err != nil {
		return 0, err
	}
	err := s.Tx(func(tx *Service) error {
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
		old, err := r.Where(r.CertificateID.Eq(in.ID)).Find()
		if err != nil {
			return err
		}
		keep := map[string]bool{}
		for _, key := range in.Sources {
			if keep[key] {
				return invalid("来源重复")
			}
			keep[key] = true
			if err = tx.validateSource(key, in.Design.Body); err != nil {
				return err
			}
			rule, e := r.Where(r.Source.Eq(key)).First()
			if missing(e) {
				if err = r.Create(&model.CertificateRule{CertificateID: in.ID, Source: key}); err != nil {
					return err
				}
			} else if e != nil {
				return e
			} else if rule.CertificateID != in.ID {
				return conflict("该来源已配置其他证书")
			}
		}
		for _, v := range old {
			if !keep[v.Source] {
				if _, err = r.Where(r.ID.Eq(v.ID)).Delete(); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return in.ID, err
}
func (s *Service) validateSource(key, body string) error {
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
		if _, err := uuid.Parse(id); err != nil {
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
func (s *Service) DeleteCertificate(id uint64) error {
	return s.Tx(func(tx *Service) error {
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
		if _, err = r.Where(r.CertificateID.Eq(id)).Delete(); err != nil {
			return err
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
