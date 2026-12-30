package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/mail"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func queueTrialDecision(tx *gorm.DB, row *model.ServiceRequest, p entitlement.Service) error {
	record := model.MailRecord{
		OrganizationID: row.OrganizationID, BusinessID: row.ID, Recipient: row.Email, OperatorName: row.Operator,
		Type: enums.MailTypeTrialRejected, Subject: "【青禾学院】专业版试用申请未通过",
	}
	if row.Accepted {
		record.Type = enums.MailTypeTrialApproved
		record.Subject = "【青禾学院】专业版试用申请已通过"
	}
	return queueServiceMail(tx, &record, p, row)
}

func queueProActivation(
	tx *gorm.DB,
	id uint64,
	version int64,
	actor string,
	p entitlement.Service,
) error {
	// 支持未配置邮件的独立部署。已过期的历史套餐不发送开通通知。
	if config.Current().SMTP.Host == "" || p.End < entitlement.Today() {
		return nil
	}
	q := repositories.Use(tx)
	u, ur, r := q.User, q.UserRole, q.Role
	admin, err := u.Select(u.Email).
		Join(ur, ur.UserID.EqCol(u.ID), ur.OrganizationID.EqCol(u.OrganizationID)).
		Join(r, r.ID.EqCol(ur.RoleID), r.OrganizationID.EqCol(ur.OrganizationID)).
		Where(u.OrganizationID.Eq(id), r.RoleType.Eq(string(enums.RoleTypeOrgAdmin)), u.Email.Neq(""),
			u.Status.In(int16(constant.UserStatusEnabled), int16(constant.UserStatusPendingActivation)),
		).
		Order(u.CreatedAt, u.ID).Take()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	// 邮件唯一键由业务 ID 和版本组成。正版本用于激活，零用于试用决定，负版本用于组织权益。
	record := model.MailRecord{
		OrganizationID: id, BusinessID: id, BusinessVersion: -version, Recipient: *admin.Email, OperatorName: actor,
		Type: enums.MailTypeProActivated, Subject: "【青禾学院】专业版服务已开通",
		NextAttemptAt: entitlement.Date(p.Start),
	}
	return queueServiceMail(tx, &record, p, nil)
}

func queueServiceMail(
	tx *gorm.DB,
	record *model.MailRecord,
	p entitlement.Service,
	row *model.ServiceRequest,
) error {
	validate := mail.ValidateDashboard
	if record.Type == enums.MailTypeTrialRejected {
		validate = mail.ValidateSMTP
	}
	if err := validate(); err != nil {
		return err
	}
	q := repositories.Use(tx)
	o := q.Organization
	org, err := o.Select(o.Name).Where(o.ID.Eq(record.OrganizationID)).Take()
	if err != nil {
		return err
	}
	var c mail.Content
	switch record.Type {
	case enums.MailTypeTrialRejected:
		c = mail.Content{Title: "专业版试用申请未通过",
			Intro:     "您好，" + row.Contact + "。您为「" + org.Name + "」提交的青禾学院专业版试用申请未通过审核。",
			Highlight: &mail.Field{Label: "未通过原因", Value: row.Feedback},
			Note:      "如需再次申请，请登录青禾学院，在组织管理端首页提交申请。"}
	case enums.MailTypeTrialApproved:
		c = serviceContent(p)
		c.Title = "试用申请已通过"
		c.Intro = row.Contact + "，您好！您为「" + org.Name + "」申请的青禾学院专业版试用已开通。"
		c.Note = "试用到期后，组织将自动转为免费版。如需继续使用专业版，请在试用期内联系销售开通。"
	case enums.MailTypeProActivated:
		c = serviceContent(p)
		c.Title = "专业版服务已开通"
		c.Intro = "您好！「" + org.Name + "」购买的青禾学院专业版已生效。您现在可以进入组织管理端，邀请成员并安排培训。"
		c.Note = "请使用有管理权限的组织账号登录。如套餐信息与订单不符，请联系销售人员核对。"
	}
	content, err := json.Marshal(c)
	if err != nil {
		return err
	}
	smtp := config.Current().SMTP
	record.OrganizationName = org.Name
	record.Sender, record.SenderName = smtp.From, smtp.FromName
	record.Content = string(content)
	record.MessageID = "<" + uuid.NewString() + "@" + strings.SplitN(smtp.From, "@", 2)[1] + ">"
	record.Status = enums.MailStatusPending
	if now := time.Now(); record.NextAttemptAt.Before(now) {
		record.NextAttemptAt = now
	}
	return q.MailRecord.Create(record)
}

func serviceContent(p entitlement.Service) mail.Content {
	start, end := entitlement.Date(p.Start), entitlement.Date(p.End)
	layout := "2006 年 1 月 2 日"
	endLayout := layout
	if start.Year() == end.Year() {
		endLayout = "1 月 2 日"
	}
	period := &mail.Field{
		Label: "服务有效期",
		Value: start.Format(layout) + "至 " + end.Format(endLayout),
	}
	plan := mail.Field{Label: "购买套餐", Value: p.Name}
	prefix := "每月 "
	if p.Edition == enums.PlanEditionTrial {
		period.Label = fmt.Sprintf("试用有效期（%d 天）", int(end.Sub(start).Hours()/24)+1)
		plan = mail.Field{Label: "成员上限", Value: fmt.Sprintf("%d 人", p.Members)}
		if p.Members < 0 {
			plan.Value = "不限"
		}
		prefix = "共 "
	}
	storage := fmt.Sprintf("%d MB", p.Storage)
	if p.Storage < 0 {
		storage = "不限"
	} else if p.Storage%1024 == 0 {
		storage = fmt.Sprintf("%d GB", p.Storage/1024)
	}
	scorm := "未开通"
	if slices.Contains(p.Features, entitlement.Scorm) {
		scorm = "已开通"
	}
	whole := fmt.Sprint(p.CreditUnits / entitlement.Unit)
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if rem := p.CreditUnits % entitlement.Unit; rem != 0 {
		whole += strings.TrimRight(fmt.Sprintf(".%04d", rem), "0")
	}
	return mail.Content{Highlight: period, Action: "进入组织管理端", Fields: []mail.Field{
		plan, {Label: "存储空间", Value: storage}, {Label: "AI 积分", Value: prefix + whole + " 积分"}, {Label: "SCORM 课件", Value: scorm},
	}}
}
