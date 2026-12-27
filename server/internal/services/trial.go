package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services/entitlement"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TrialContact struct {
	Name    string `json:"name"`
	Contact string `json:"contact"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
}
type TrialForm struct {
	TrialContact
	Size        string `json:"size"`
	Description string `json:"description"`
}
type TrialAction struct {
	TrialContact
	Action  string `json:"action"`
	Remark  string `json:"remark"`
	Version int64  `json:"version"`
}
type TrialRow struct {
	TrialForm
	ID             uint64    `json:"id"`
	Status         string    `json:"status"`
	Remark         string    `json:"remark"`
	OrganizationID *uint64   `json:"organizationId"`
	CreatedAt      time.Time `json:"createdAt"`
	Pending        bool      `json:"pending"`
}
type Delivery struct {
	Token          string `json:"token,omitempty"`
	Email          string `json:"-"`
	OrganizationID uint64 `json:"organizationId"`
	Message        string `json:"message"`
}

var phoneRE = regexp.MustCompile("^[+]?[0-9]{7,15}$")

func (a *TrialContact) validate() error {
	a.Name = strings.TrimSpace(a.Name)
	a.Contact = strings.TrimSpace(a.Contact)
	a.Phone = strings.TrimSpace(a.Phone)
	a.Email = strings.ToLower(strings.TrimSpace(a.Email))
	addr, e := mail.ParseAddress(a.Email)
	if a.Name == "" || len([]rune(a.Name)) > 128 || a.Contact == "" ||
		len([]rune(a.Contact)) > 64 ||
		!phoneRE.MatchString(a.Phone) ||
		len(a.Email) > 128 ||
		e != nil ||
		addr.Address != a.Email {
		return entitlement.Invalid("请检查组织名称、联系人、手机号和邮箱")
	}
	return nil
}
func ApplyTrial(ctx context.Context, a TrialForm) error {
	if e := a.validate(); e != nil {
		return e
	}
	if len([]rune(a.Description)) > 1000 || len([]rune(a.Size)) > 32 {
		return entitlement.Invalid("人数或需求描述过长")
	}
	q := repositories.Use(sqls.DB()).TrialApplication
	return q.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&model.TrialApplication{
			OrganizationName: a.Name, ContactName: a.Contact, Phone: a.Phone,
			Email: a.Email, ActiveEmail: &a.Email, EstimatedSize: a.Size,
			Description: a.Description, Status: "pending",
		})
}

func Trials(
	ctx context.Context,
	page dto.PageQuery,
	keyword, status string,
) ([]TrialRow, int64, error) {
	q := repositories.Use(sqls.DB())
	a := q.TrialApplication
	query := a.WithContext(ctx)
	if keyword != "" {
		k := "%" + keyword + "%"
		query = query.Where(
			a.WithContext(ctx).
				Where(a.OrganizationName.Like(k)).
				Or(a.ContactName.Like(k)).
				Or(a.Phone.Like(k)).
				Or(a.Email.Like(k)),
		)
	}
	if status != "" {
		query = query.Where(a.Status.Eq(status))
	}
	rows, total, e := query.Order(a.ID.Desc()).FindByPage(page.Offset(), page.PageSize)
	if e != nil {
		return nil, 0, e
	}
	ids := []string{}
	for _, r := range rows {
		if r.AdminUserID != "" {
			ids = append(ids, r.AdminUserID)
		}
	}
	pending := map[string]bool{}
	if len(ids) > 0 {
		u := q.User
		users, e := u.WithContext(ctx).
			Select(u.ID, u.Status).
			Where(u.ID.In(ids...)).
			Find()
		if e != nil {
			return nil, 0, e
		}
		for _, user := range users {
			pending[user.ID] = user.Status == constant.UserStatusPendingActivation
		}
	}
	result := []TrialRow{}
	for _, r := range rows {
		result = append(
			result,
			TrialRow{
				TrialForm: TrialForm{
					TrialContact: TrialContact{r.OrganizationName, r.ContactName, r.Email, r.Phone},
					Size:         r.EstimatedSize,
					Description:  r.Description,
				},
				ID:             r.ID,
				Status:         r.Status,
				Remark:         r.Remark,
				OrganizationID: r.OpenedOrganizationID,
				CreatedAt:      r.CreatedAt,
				Pending:        pending[r.AdminUserID],
			},
		)
	}
	return result, total, nil
}
func randomTrialKey(n int) string {
	buf := make([]byte, n)
	rand.Read(buf)
	return hex.EncodeToString(buf)
}

func trialTokenHash(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func ProcessTrial(
	ctx context.Context,
	id uint64,
	operator string,
	v TrialAction,
) (Delivery, error) {
	var out Delivery
	if len([]rune(v.Remark)) > 1000 {
		return out, entitlement.Invalid("备注最多 1000 字")
	}
	err := sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		a := q.TrialApplication
		row, e := a.Clauses(clause.Locking{Strength: "UPDATE"}).Where(a.ID.Eq(id)).First()
		if e != nil {
			return e
		}
		now := time.Now()
		switch v.Action {
		case "remark":
			row.Remark = v.Remark
		case "close":
			if row.Status != "pending" {
				return entitlement.Invalid("申请已处理")
			}
			row.Status = "closed"
			row.ActiveEmail = nil
			row.Remark = v.Remark
		case "open":
			if row.Status != "pending" {
				return entitlement.Invalid("申请已处理，请刷新列表")
			}
			if e = v.validate(); e != nil {
				return e
			}
			p := q.Plan
			plan, e := p.Clauses(clause.Locking{Strength: "SHARE"}).
				Where(p.Code.Eq("trial")).
				First()
			if e != nil {
				return e
			}
			if plan.Version != v.Version {
				return entitlement.Invalid("试用套餐已更新，请刷新确认")
			}
			var count int64
			if e = tx.Model(&model.User{}).
				Where("lower(email)=? OR lower(username)=?", v.Email, v.Email).
				Count(&count).Error; e != nil {
				return e
			}
			if count != 0 {
				return entitlement.Invalid("邮箱已被使用，请核对已有账号")
			}
			user := dto.CreateUserRequest{
				Username:    "u_" + randomTrialKey(8),
				DisplayName: v.Contact,
				Phone:       v.Phone,
				Email:       v.Email,
				Password:    randomTrialKey(24) + "a1",
			}
			org, e := provisionOrganization(
				ctx,
				tx,
				"org_"+randomTrialKey(8),
				v.Name,
				user,
				plan.ID,
				constant.UserStatusPendingActivation,
			)
			if e != nil {
				return e
			}
			u := q.User
			created, e := u.Where(u.OrganizationID.Eq(org.ID), u.Username.Eq(user.Username)).First()
			if e != nil {
				return e
			}
			row.OpenedOrganizationID = &org.ID
			row.AdminUserID = created.ID
			row.Status = "opened"
			row.ActiveEmail = nil
			row.ContactName = v.Contact
			row.Phone = v.Phone
			row.Email = v.Email
			row.OrganizationName = v.Name
			row.Remark = v.Remark
		case "link", "resend":
			if row.Status != "opened" {
				return entitlement.Invalid("请先开通组织")
			}
		default:
			return entitlement.Invalid("不支持的操作")
		}
		if row.OpenedOrganizationID != nil {
			out.OrganizationID = *row.OpenedOrganizationID
		}
		if v.Action == "open" || v.Action == "link" || v.Action == "resend" {
			u := q.User
			user, e := u.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where(u.ID.Eq(row.AdminUserID), u.OrganizationID.Eq(out.OrganizationID)).
				First()
			if e != nil {
				return e
			}
			if user.Status != constant.UserStatusPendingActivation || user.Email == nil ||
				*user.Email != row.Email {
				return entitlement.Invalid("账号已激活或邮箱已变更")
			}
			out.Email = row.Email
			out.Token = randomTrialKey(32)
			upsert := clause.OnConflict{
				Columns: []clause.Column{{Name: "user_id"}},
				DoUpdates: clause.AssignmentColumns(
					[]string{"token_hash", "expires_at", "created_at"},
				),
			}
			activation := &model.AccountActivation{
				UserID: user.ID, TokenHash: trialTokenHash(out.Token),
				ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now,
			}
			if e = q.AccountActivation.Clauses(upsert).Create(activation); e != nil {
				return e
			}
		}
		row.ProcessedAt = &now
		row.OperatorID = operator
		return tx.Save(row).Error
	})
	return out, err
}
func ActivateTrial(ctx context.Context, token, password string, confirm bool) (string, error) {
	invalid := entitlement.Invalid("链接已失效或账号已激活，请联系平台或直接登录")
	if len(token) != 64 {
		return "", invalid
	}
	var email string
	err := sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		a := q.AccountActivation
		row, e := a.Where(a.TokenHash.Eq(trialTokenHash(token)), a.UsedAt.IsNull(), a.ExpiresAt.Gt(time.Now())).
			First()
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return invalid
		}
		if e != nil {
			return e
		}
		u := q.User
		user, e := u.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(u.ID.Eq(row.UserID), u.Status.Eq(int16(constant.UserStatusPendingActivation))).
			First()
		if e != nil || user.Email == nil {
			return invalid
		}
		o := q.Organization
		if _, e = o.Where(o.ID.Eq(user.TenantID()), o.Enabled.Is(true)).First(); e != nil {
			return invalid
		}
		app := q.TrialApplication
		if _, e = app.Where(app.AdminUserID.Eq(user.ID), app.Email.Eq(*user.Email)).First(); e != nil {
			return invalid
		}
		email = *user.Email
		if !confirm {
			return nil
		}
		if e = validatePassword(password); e != nil {
			return e
		}
		hash, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if e != nil {
			return e
		}
		now := time.Now()
		res, e := a.Where(a.ID.Eq(row.ID), a.TokenHash.Eq(row.TokenHash), a.UsedAt.IsNull(), a.ExpiresAt.Gt(now)).
			UpdateSimple(a.UsedAt.Value(now))
		if e != nil {
			return e
		}
		if res.RowsAffected != 1 {
			return invalid
		}
		_, e = u.Where(u.ID.Eq(user.ID)).
			UpdateSimple(
				u.Status.Value(int16(constant.UserStatusEnabled)),
				u.PasswordHash.Value(string(hash)),
				u.PasswordChangedAt.Value(now), u.MustChangePassword.Value(false),
			)
		return e
	})
	return email, err
}
