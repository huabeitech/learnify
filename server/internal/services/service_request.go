package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	mailer "learnify/server/internal/mail"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var contactPhone = regexp.MustCompile(`^\+?[0-9][0-9 -]{5,28}[0-9]$`)

// 早期由运营直接开通的试用也会在到期或调整时留下权益快照。
func trialAvailable(tx *gorm.DB, id uint64, p entitlement.Service) (bool, error) {
	if p.Edition != enums.PlanEditionFree || !p.Active() {
		return false, nil
	}
	var used bool
	err := tx.Model(&model.EntitlementChange{}).Select("count(*) > 0").
		Where("organization_id=? AND (detail->'before'->>'edition'=? OR detail->'after'->>'edition'=?)", id, enums.PlanEditionTrial, enums.PlanEditionTrial).
		Scan(&used).Error
	return !used, err
}

func (*billingService) Inquire(
	ctx context.Context,
	actor dto.UserResponse,
	in dto.ServiceInquiry,
) error {
	if !config.Current().CloudRegistration || !actor.IsOrgAdmin || actor.OrganizationID == nil {
		return invalid("仅限云端组织管理员提交")
	}
	id := *actor.OrganizationID
	in.Contact = strings.TrimSpace(in.Contact)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Email = strings.TrimSpace(in.Email)
	in.Note = strings.TrimSpace(in.Note)
	addr, e := mail.ParseAddress(in.Email)
	if e != nil || addr.Address != in.Email || len(in.Email) > 128 ||
		!contactPhone.MatchString(in.Phone) ||
		in.Contact == "" ||
		len([]rune(in.Contact)) > 64 ||
		len([]rune(in.Note)) > 500 {
		return invalid("请检查联系人、联系电话、邮箱和需求说明")
	}
	switch in.Members {
	case 100, 300, 500, 1000:
	case 0:
		if !in.Trial {
			return invalid("请选择意向人数")
		}
	default:
		return invalid("请选择意向人数")
	}
	return sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, _, e := entitlement.Load(tx, id, true)
		if e != nil {
			return e
		}
		if p.Edition != enums.PlanEditionFree && p.Edition != enums.PlanEditionTrial &&
			p.Edition != enums.PlanEditionPro {
			return invalid("当前服务不支持在线申请")
		}
		if in.Trial {
			ok, e := trialAvailable(tx, id, p)
			if e != nil {
				return e
			}
			if !ok {
				return invalid("当前组织无法再次申请试用")
			}
			if _, e = cloudPlan(tx, enums.PlanEditionTrial); e != nil {
				return e
			}
		}
		r := repositories.Use(tx).ServiceRequest
		count, e := r.Where(r.OrganizationID.Eq(id), r.Trial.Is(in.Trial), r.ResolvedAt.IsNull()).
			Count()
		if e != nil {
			return e
		}
		if count != 0 {
			return conflict("已有待处理的申请，请勿重复提交")
		}
		return r.Create(
			&model.ServiceRequest{
				OrganizationID: id,
				ApplicantID:    actor.ID,
				Trial:          in.Trial,
				Members:        in.Members,
				Contact:        in.Contact,
				Phone:          in.Phone,
				Email:          in.Email,
				Note:           in.Note,
			},
		)
	})
}

// 手工调整套餐也要同步结束待审核的试用，避免之后误覆盖已付费权益。
func closeTrial(tx *gorm.DB, id uint64, actor string, approved bool) error {
	r := repositories.Use(tx).ServiceRequest
	feedback := "组织套餐已变更，本次试用申请已关闭"
	if approved {
		feedback = "专业版试用已开通"
	}
	_, err := r.Where(r.OrganizationID.Eq(id), r.Trial.Is(true), r.ResolvedAt.IsNull()).
		UpdateSimple(
			r.ResolvedAt.Value(time.Now()),
			r.Operator.Value(actor), r.Accepted.Value(approved), r.Feedback.Value(feedback))
	return err
}

func (*billingService) Resolve(
	ctx context.Context,
	id uint64,
	actor string,
	in dto.ServiceDecision,
) error {
	in.Feedback = strings.TrimSpace(in.Feedback)
	if len([]rune(in.Feedback)) > 500 || (!in.Accepted && in.Feedback == "") {
		return invalid("请填写处理说明，最多 500 字")
	}
	return sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		current, v, e := entitlement.Load(tx, id, true)
		if e != nil {
			return e
		}
		r := repositories.Use(tx).ServiceRequest
		row, e := r.Where(r.ID.Eq(in.ID), r.OrganizationID.Eq(id), r.ResolvedAt.IsNull()).First()
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return conflict("申请不存在或已处理，请刷新")
		}
		if e != nil {
			return e
		}
		if row.Trial && in.Accepted {
			ok, e := trialAvailable(tx, id, current)
			if e != nil {
				return e
			}
			if !ok {
				return invalid("该组织当前不符合试用条件")
			}
			next, e := cloudPlan(tx, enums.PlanEditionTrial)
			if e != nil {
				return e
			}
			if _, e = entitlement.SyncGrants(tx, id, next); e != nil {
				return e
			}
			if e = entitlement.SaveService(tx, id, v, current, next, actor, "通过专业版试用申请", 0); e != nil {
				return e
			}
		}
		now := time.Now()
		row.ResolvedAt, row.Operator, row.Accepted, row.Feedback = &now, actor, in.Accepted, in.Feedback
		if e = r.Save(row); e != nil {
			return e
		}
		if row.Trial && !row.Accepted {
			return queueTrialRejection(tx, row)
		}
		return nil
	})
}

func queueTrialRejection(tx *gorm.DB, row *model.ServiceRequest) error {
	if err := mailer.ValidateSMTP(); err != nil {
		return err
	}
	q := repositories.Use(tx)
	o := q.Organization
	org, err := o.Select(o.Name).Where(o.ID.Eq(row.OrganizationID)).Take()
	if err != nil {
		return err
	}
	content, err := json.Marshal(mailer.Content{
		Title:     "专业版试用申请未通过",
		Intro:     "您好，" + row.Contact + "。您为「" + org.Name + "」提交的青禾学院专业版试用申请未通过审核。",
		Highlight: &mailer.Field{Label: "未通过原因", Value: row.Feedback},
		Note:      "如需再次申请，请登录青禾学院，在组织管理端首页提交申请。",
	})
	if err != nil {
		return err
	}
	smtp := config.Current().SMTP
	// 拒绝通知只发送一次，使用版本 0，与从版本 1 开始的账号激活记录区分。
	return q.MailRecord.Create(&model.MailRecord{
		Type: enums.MailTypeTrialRejected, BusinessID: row.ID, BusinessVersion: 0,
		OrganizationID: row.OrganizationID, OrganizationName: org.Name,
		Sender: smtp.From, SenderName: smtp.FromName, Recipient: row.Email,
		Subject: "【青禾学院】专业版试用申请未通过", Content: string(content),
		MessageID: "<" + uuid.NewString() + "@" + strings.SplitN(smtp.From, "@", 2)[1] + ">",
		Status:    enums.MailStatusPending, NextAttemptAt: time.Now(), OperatorName: row.Operator,
	})
}

func serviceRequests(tx *gorm.DB, id uint64, out *dto.BillingSummary, platform bool) error {
	p := out.Service
	out.Cloud = config.Current().CloudRegistration &&
		(p.Edition == enums.PlanEditionFree || p.Edition == enums.PlanEditionTrial || p.Edition == enums.PlanEditionPro)
	if platform || !out.Cloud {
		return nil
	}
	q := repositories.Use(tx)
	r := q.ServiceRequest
	rows, e := r.Where(r.OrganizationID.Eq(id)).
		Order(r.ResolvedAt.IsNull().Desc(), r.ID.Desc()).
		Limit(10).
		Find()
	if e != nil {
		return e
	}
	for _, row := range rows {
		summary := requestSummary(row)
		if row.Trial && !row.Accepted {
			summary.Feedback = ""
		}
		out.Requests = append(out.Requests, summary)
	}
	out.TrialAvailable, e = trialAvailable(tx, id, p)
	if e != nil {
		return e
	}
	// 已有学员完成学习后，不再展示首次培训引导。
	c, a, l := q.Course, q.CourseAssignment, q.CourseEnrollment
	_, e = l.Select(l.ID).Where(l.OrganizationID.Eq(id), l.CompletedAt.IsNotNull()).Take()
	if !errors.Is(e, gorm.ErrRecordNotFound) {
		return e
	}
	_, e = c.Select(c.ID).
		Where(c.OrganizationID.Eq(id), c.Status.Eq(model.CourseStatusListed)).
		Take()
	if e != nil && !errors.Is(e, gorm.ErrRecordNotFound) {
		return e
	}
	out.FirstTraining = &dto.FirstTraining{Published: e == nil}
	_, e = a.Select(a.ID).Where(a.OrganizationID.Eq(id), a.RevokedAt.IsNull()).Take()
	if e != nil && !errors.Is(e, gorm.ErrRecordNotFound) {
		return e
	}
	out.FirstTraining.Assigned = e == nil
	return nil
}

func requestSummary(row *model.ServiceRequest) dto.ServiceRequest {
	return dto.ServiceRequest{
		ServiceInquiry: dto.ServiceInquiry{
			Trial:   row.Trial,
			Members: row.Members,
			Contact: row.Contact,
			Phone:   row.Phone,
			Email:   row.Email,
			Note:    row.Note,
		},
		ServiceDecision: dto.ServiceDecision{
			ID:       row.ID,
			Accepted: row.Accepted,
			Feedback: row.Feedback,
		},
		CreatedAt: row.CreatedAt, ResolvedAt: row.ResolvedAt}
}

func (*billingService) Requests(
	ctx context.Context,
	in dto.ServiceRequestQuery,
) (dto.PageResult[dto.PlatformServiceRequest], error) {
	var result dto.PageResult[dto.PlatformServiceRequest]
	q := repositories.Use(sqls.DB().WithContext(ctx))
	r, o := q.ServiceRequest, q.Organization
	query := r.WithContext(ctx)
	switch in.Kind {
	case "":
	case "trial", "purchase":
		query = query.Where(r.Trial.Is(in.Kind == "trial"))
	default:
		return result, invalid("申请类型错误")
	}
	switch in.Status {
	case "":
	case "pending":
		query = query.Where(r.ResolvedAt.IsNull())
	case "approved", "returned", "followed":
		query = query.Where(
			r.ResolvedAt.IsNotNull(),
			r.Trial.Is(in.Status != "followed"),
			r.Accepted.Is(in.Status != "returned"),
		)
	default:
		return result, invalid("处理状态错误")
	}
	if k := strings.TrimSpace(in.Keyword); k != "" {
		k = "%" + k + "%"
		orgs := o.WithContext(ctx).Select(o.ID).Where(o.Where(o.Name.Like(k)).Or(o.Code.Like(k)))
		query = query.Where(
			r.Where(r.Columns(r.OrganizationID).In(orgs)).
				Or(r.Contact.Like(k)).
				Or(r.Phone.Like(k)).
				Or(r.Email.Like(k)),
		)
	}
	if in.End != "" && in.Start > in.End {
		return result, invalid("开始日期不能晚于结束日期")
	}
	for i, v := range []string{in.Start, in.End} {
		if v == "" {
			continue
		}
		day, err := time.ParseInLocation(time.DateOnly, v, time.FixedZone("CST", 8*3600))
		if err != nil {
			return result, invalid("日期格式错误")
		}
		if i == 0 {
			query = query.Where(r.CreatedAt.Gte(day.UTC()))
		} else {
			query = query.Where(r.CreatedAt.Lt(day.AddDate(0, 0, 1).UTC()))
		}
	}
	rows, total, err := query.Order(r.ID.Desc()).FindByPage(in.Offset(), in.PageSize)
	if err != nil || len(rows) == 0 {
		return dto.NewPageResult([]dto.PlatformServiceRequest{}, total), err
	}
	ids := make([]uint64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.OrganizationID)
	}
	orgs, err := o.WithContext(ctx).Select(o.ID, o.Name).Where(o.ID.In(ids...)).Find()
	if err != nil {
		return result, err
	}
	names := map[uint64]string{}
	for _, org := range orgs {
		names[org.ID] = org.Name
	}
	result.Total = total
	for _, row := range rows {
		result.Items = append(
			result.Items,
			dto.PlatformServiceRequest{
				ServiceRequest:   requestSummary(row),
				OrganizationID:   row.OrganizationID,
				OrganizationName: names[row.OrganizationID],
				Operator:         row.Operator,
			},
		)
	}
	return result, nil
}
