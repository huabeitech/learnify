package training

import (
	"encoding/json"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"strconv"
	"time"
)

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

func (*trainingService) Issues(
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

func (*trainingService) VerifyCertificate(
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
