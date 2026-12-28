package services

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"learnify/server/internal/mail"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services/entitlement"
)

type MailQuery struct {
	dto.PageQuery
	Keyword, Status, Type, Start, End string
}
type MailSummary struct {
	ID               uint64     `json:"id"`
	OrganizationID   uint64     `json:"organizationId"`
	OrganizationName string     `json:"organizationName"`
	Recipient        string     `json:"recipient"`
	Subject          string     `json:"subject"`
	Type             string     `json:"type"`
	Status           string     `json:"status"`
	Attempts         int        `json:"attempts"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	SentAt           *time.Time `json:"sentAt"`
	CanResend        bool       `json:"canResend"`
}
type Attempt struct {
	Number     int        `json:"number"`
	Success    bool       `json:"success"`
	Error      string     `json:"error"`
	StartedAt  time.Time  `json:"startedAt"`
	FinishedAt *time.Time `json:"finishedAt"`
	Duration   int64      `json:"duration"`
}
type MailDetail struct {
	MailSummary
	Sender        string    `json:"sender"`
	Operator      string    `json:"operator"`
	Pending       bool      `json:"pending"`
	NextAttemptAt time.Time `json:"nextAttemptAt"`
	LastError     string    `json:"lastError"`
	History       []Attempt `json:"history"`
	Preview       string    `json:"preview"`
}

func summary(r *model.MailRecord, a *model.AccountActivation) MailSummary {
	recipient := r.Recipient
	if local, domain, ok := strings.Cut(recipient, "@"); ok && local != "" {
		recipient = string([]rune(local)[0]) + "***@" + domain
	}
	return MailSummary{
		ID:               r.ID,
		OrganizationID:   r.OrganizationID,
		OrganizationName: r.OrganizationName,
		Recipient:        recipient,
		Subject:          r.Subject,
		Type:             r.Type,
		Status:           r.Status,
		Attempts:         r.Attempts,
		CreatedAt:        r.CreatedAt,
		UpdatedAt:        r.UpdatedAt,
		SentAt:           r.SentAt,
		CanResend: a != nil && a.Version == r.BusinessVersion && a.UsedAt == nil &&
			a.RevokedAt == nil &&
			(r.Status == "failed" || r.Status == "sent"),
	}
}

func MailRecords(ctx context.Context, in MailQuery) (dto.PageResult[MailSummary], error) {
	var result dto.PageResult[MailSummary]
	q := repositories.Use(sqls.DB().WithContext(ctx))
	m := q.MailRecord
	query := m.WithContext(ctx)
	if in.Type != "" && in.Type != "activation" ||
		!slices.Contains(
			[]string{"", "pending", "retrying", "sending", "cancelled", "sent", "failed"},
			in.Status,
		) {
		return result, entitlement.Invalid("邮件筛选条件错误")
	}
	if in.Status != "" {
		query = query.Where(m.Status.Eq(in.Status))
	}
	if in.Type != "" {
		query = query.Where(m.Type.Eq(in.Type))
	}
	if in.Keyword != "" {
		k := "%" + strings.TrimSpace(in.Keyword) + "%"
		query = query.Where(
			m.Where(m.Subject.Like(k)).Or(m.Recipient.Like(k)).Or(m.OrganizationName.Like(k)),
		)
	}
	if in.Start != "" && in.End != "" && in.Start > in.End {
		return result, entitlement.Invalid("起始日期不能晚于结束日期")
	}
	for i, v := range []string{in.Start, in.End} {
		if v == "" {
			continue
		}
		date, e := time.ParseInLocation(time.DateOnly, v, time.FixedZone("CST", 8*3600))
		if e != nil {
			return result, entitlement.Invalid("日期格式错误")
		}
		if i == 0 {
			query = query.Where(m.CreatedAt.Gte(date))
		} else {
			query = query.Where(m.CreatedAt.Lt(date.AddDate(0, 0, 1)))
		}
	}
	rows, total, e := query.Order(m.ID.Desc()).FindByPage(in.Offset(), in.PageSize)
	if e != nil || len(rows) == 0 {
		return dto.NewPageResult([]MailSummary{}, total), e
	}
	ids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.BusinessID)
	}
	a := q.AccountActivation
	records, e := a.Where(a.ID.In(ids...)).Find()
	if e != nil {
		return result, e
	}
	byID := map[uint64]*model.AccountActivation{}
	for _, v := range records {
		byID[v.ID] = v
	}
	for _, r := range rows {
		result.Items = append(result.Items, summary(r, byID[r.BusinessID]))
	}
	result.Total = total
	return result, nil
}

func MailRecord(ctx context.Context, id uint64) (MailDetail, error) {
	var d MailDetail
	q := repositories.Use(sqls.DB().WithContext(ctx))
	m, a, h := q.MailRecord, q.AccountActivation, q.MailAttempt
	r, e := m.Where(m.ID.Eq(id)).First()
	if e != nil {
		return d, e
	}
	row, e := a.Where(a.ID.Eq(r.BusinessID)).First()
	if e != nil {
		return d, e
	}
	d.MailSummary = summary(r, row)
	d.Pending = row.UsedAt == nil && row.RevokedAt == nil
	d.Recipient = r.Recipient
	d.Sender = r.SenderName + " <" + r.Sender + ">"
	d.Operator = r.OperatorName
	d.NextAttemptAt = r.NextAttemptAt
	d.LastError = r.LastError
	var content mail.Content
	if e = json.Unmarshal([]byte(r.Content), &content); e != nil {
		return d, e
	}
	d.Preview, _, e = mail.Render(content, "")
	if e != nil {
		return d, e
	}
	attempts, e := h.Where(h.MailRecordID.Eq(id)).Order(h.AttemptNo.Desc()).Find()
	d.History = []Attempt{}
	for _, v := range attempts {
		d.History = append(
			d.History,
			Attempt{
				v.AttemptNo,
				v.Success,
				v.ErrorMessage,
				v.StartedAt,
				v.FinishedAt,
				v.DurationMs,
			},
		)
	}
	return d, e
}
