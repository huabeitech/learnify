package services

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"learnify/server/internal/pkg/enums"
	"net/mail"
	"strings"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	mailer "learnify/server/internal/mail"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func issueActivation(
	tx *gorm.DB,
	org *model.Organization,
	u *model.User,
	a *model.AccountActivation,
	actor dto.UserResponse,
) (uint64, error) {
	if e := mailer.Validate(); e != nil {
		return 0, e
	}
	token, e := newToken()
	if e != nil {
		return 0, e
	}
	a.Version++
	a.TokenHash = hashToken(token)
	a.CreatedBy = actor.ID
	a.ExpiresAt = time.Now().Add(72 * time.Hour)
	q := repositories.Use(tx)
	if e = q.AccountActivation.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}}, UpdateAll: true}).Create(a); e != nil {
		return 0, e
	}
	plan, _, e := entitlement.Load(tx, org.ID, false)
	if e != nil {
		return 0, e
	}
	end := plan.End
	if end == "" {
		end = "长期有效"
	}
	content, e := json.Marshal(mailer.Content{
		Title: "您的组织已开通", Intro: "您好，" + u.DisplayName + "。欢迎使用青禾学院！",
		Highlight: &mailer.Field{Label: "账号激活", Value: "请在 72 小时内点击下方按钮设置登录密码，完成管理员账号激活。"},
		Fields: []mailer.Field{
			{Label: "组织名称", Value: org.Name},
			{Label: "登录账号", Value: cmp.Or(u.UsernameText(), text(u.Email))},
			{Label: "服务套餐", Value: plan.Name},
			{Label: "服务到期时间", Value: end},
		},
		Action: "激活账号并设置密码", Note: "如您未申请开通此账号，请忽略此邮件。"})
	if e != nil {
		return 0, e
	}
	smtp := config.Current().SMTP
	r := &model.MailRecord{
		Type:             enums.MailTypeActivation,
		BusinessID:       a.ID,
		BusinessVersion:  a.Version,
		OrganizationID:   org.ID,
		OrganizationName: org.Name,
		Sender:           smtp.From,
		SenderName:       smtp.FromName,
		Recipient:        a.Email,
		Subject:          "【青禾学院】您的组织已开通，请激活管理员账号",
		MessageID:        "<" + uuid.NewString() + "@" + strings.SplitN(smtp.From, "@", 2)[1] + ">",
		Status:           enums.MailStatusPending,
		NextAttemptAt:    time.Now(),
		Content:          string(content),
		OperatorID:       actor.ID,
		OperatorName:     actor.DisplayName,
	}
	if r.OperatorName == "" {
		r.OperatorName = actor.Username
	}
	if e = mailer.Seal(r, token); e != nil {
		return 0, e
	}
	e = q.MailRecord.Create(r)
	return r.ID, e
}

func cancelPending(q *repositories.Query, id uint64) error {
	m := q.MailRecord
	_, e := m.Where(m.BusinessID.Eq(id), m.Type.Eq(string(enums.MailTypeActivation)), m.Status.In(string(enums.MailStatusPending), string(enums.MailStatusRetrying), string(enums.MailStatusSending))).
		UpdateSimple(m.Status.Value(string(enums.MailStatusCancelled)), m.PayloadEncrypted.Value(""))
	return e
}

type ActivationChange struct {
	OrganizationID uint64
	UserID         string
	RecordID       uint64
	Action         string
	Email          string
	Password       string
}

func ChangeActivation(
	ctx context.Context,
	c ActivationChange,
	actor dto.UserResponse,
) (uint64, error) {
	var id uint64
	err := sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		a := q.AccountActivation
		query := a.Clauses(clause.Locking{Strength: "UPDATE"})
		if c.RecordID != 0 {
			m := q.MailRecord
			r, e := m.Where(m.ID.Eq(c.RecordID), m.Type.Eq(string(enums.MailTypeActivation)), m.Status.In(string(enums.MailStatusSent), string(enums.MailStatusFailed))).
				First()
			if e != nil {
				return e
			}
			query = query.Where(a.ID.Eq(r.BusinessID), a.Version.Eq(r.BusinessVersion))
		} else {
			query = query.Where(a.OrganizationID.Eq(c.OrganizationID), a.UserID.Eq(c.UserID))
		}
		row, e := query.Where(a.UsedAt.IsNull(), a.RevokedAt.IsNull()).First()
		if e != nil {
			return e
		}
		org, user, e := activationTarget(q, row)
		if e != nil {
			return e
		}
		if c.Action == "password" {
			return completeActivation(q, row, c.Password, true)
		}
		if c.Action == "email" {
			addr := strings.TrimSpace(c.Email)
			parsed, err := mail.ParseAddress(addr)
			if err != nil || parsed.Address != addr || len(addr) > 128 || addr == row.Email {
				return entitlement.Invalid("请填写有效的新邮箱")
			}
			if _, e = q.User.Where(q.User.ID.Eq(row.UserID)).UpdateSimple(q.User.Email.Value(addr)); e != nil {
				return entitlement.Invalid("邮箱已使用或无法更新")
			}
			row.Email = addr
		} else if c.Action == "resend" {
			if time.Since(row.UpdatedAt) < time.Minute {
				return entitlement.Invalid("请在上次发送 60 秒后重试")
			}
			m := q.MailRecord
			n, err := m.Where(m.BusinessID.Eq(row.ID), m.BusinessVersion.Eq(row.Version), m.Status.In(string(enums.MailStatusPending), string(enums.MailStatusRetrying), string(enums.MailStatusSending))).Count()
			if err != nil {
				return err
			}
			if n > 0 {
				return entitlement.Invalid("邮件正在发送或等待重试")
			}
		} else {
			return entitlement.Invalid("无效操作")
		}
		if e = cancelPending(q, row.ID); e != nil {
			return e
		}
		row.UpdatedAt = time.Now()
		id, e = issueActivation(tx, org, user, row, actor)
		return e
	})
	return id, err
}

func activationTarget(
	q *repositories.Query,
	row *model.AccountActivation,
) (*model.Organization, *model.User, error) {
	o, u := q.Organization, q.User
	org, e := o.Clauses(clause.Locking{Strength: "SHARE"}).
		Where(o.ID.Eq(row.OrganizationID)).
		First()
	if e != nil {
		return nil, nil, e
	}
	if !org.Enabled {
		return nil, nil, entitlement.Invalid("组织已停用，请联系平台管理员")
	}
	user, e := u.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where(u.ID.Eq(row.UserID), u.OrganizationID.Eq(org.ID), u.Email.Eq(row.Email), u.Status.Eq(int16(constant.UserStatusPendingActivation))).
		First()
	return org, user, e
}

func Activate(
	ctx context.Context,
	token, password string,
	confirm bool,
) (dto.ActivationInfo, error) {
	var result dto.ActivationInfo
	err := sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		a := q.AccountActivation
		row, e := a.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(a.TokenHash.Eq(hashToken(token))).
			First()
		if errors.Is(e, gorm.ErrRecordNotFound) || (e == nil && row.RevokedAt != nil) {
			return entitlement.Invalid("激活链接无效，请使用最新邮件中的链接")
		}
		if e != nil {
			return e
		}
		if row.UsedAt != nil {
			return entitlement.Invalid("账号已激活，请直接登录")
		}
		if !time.Now().Before(row.ExpiresAt) {
			return entitlement.Invalid("激活链接已过期，请联系平台管理员重新发送")
		}
		org, user, e := activationTarget(q, row)
		if e != nil {
			return e
		}
		result = dto.ActivationInfo{
			Organization: org.Name,
			Username:     cmp.Or(user.UsernameText(), text(user.Email)),
		}
		if !confirm {
			return nil
		}
		return completeActivation(q, row, password, false)
	})
	return result, err
}

func completeActivation(
	q *repositories.Query,
	row *model.AccountActivation,
	password string,
	manual bool,
) error {
	if validatePassword(password) != nil {
		return entitlement.Invalid("密码至少 8 位，包含字母和数字，最多 72 字节")
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if e != nil {
		return e
	}
	if err := entitlement.CheckMemberSlot(q.UnderlyingDB(), row.OrganizationID); err != nil {
		return err
	}
	u, a := q.User, q.AccountActivation
	now := time.Now()
	pending := u.Where(
		u.ID.Eq(row.UserID),
		u.Status.Eq(int16(constant.UserStatusPendingActivation)),
	)
	if err := sqls.Affected(pending.UpdateSimple(
		u.PasswordHash.Value(string(hash)),
		u.Status.Value(int16(constant.UserStatusEnabled)),
		u.PasswordChangedAt.Value(now),
		u.MustChangePassword.Value(manual),
	)); err != nil {
		return err
	}
	mark := a.UsedAt.Value(now)
	if manual {
		mark = a.RevokedAt.Value(now)
	}
	if _, e = a.Where(a.ID.Eq(row.ID)).UpdateSimple(mark); e != nil {
		return e
	}
	return cancelPending(q, row.ID)
}
