package services

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"strings"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	mailer "learnify/server/internal/mail"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type registrationService struct {
	send func(context.Context, string, string) error
}

var RegistrationService = &registrationService{send: mailer.SendRegistrationCode}

func registrationEmail(raw string) (string, error) {
	if !config.Current().CloudRegistration {
		return "", invalid("当前站点未开放自助注册")
	}
	email := strings.ToLower(strings.TrimSpace(raw))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 128 ||
		strings.ContainsAny(email, "\r\n") {
		return "", invalid("请输入有效的邮箱")
	}
	return email, nil
}

func codeDigest(email, code string) string {
	mac := hmac.New(sha256.New, []byte(config.Current().MailEncryptionKey))
	fmt.Fprintf(mac, "registration\x00%s\x00%s", email, code)
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *registrationService) SendCode(ctx context.Context, raw, ip string) error {
	email, err := registrationEmail(raw)
	if err != nil {
		return err
	}
	if mailer.Validate() != nil {
		return invalid("邮件服务暂不可用，请联系管理员")
	}
	number, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", number.Int64())
	db := sqls.DB().WithContext(ctx)
	err = db.Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx).RegistrationChallenge
		source := hashToken(ip)
		// 同一来源跨实例串行计数，避免并发邮件轰炸。
		if tx.Dialector.Name() == "postgres" {
			if e := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "register:"+source).Error; e != nil {
				return e
			}
		}
		now := time.Now()
		count, e := q.Where(q.Source.Eq(source), q.SentAt.Gt(now.Add(-10*time.Minute))).Count()
		if e != nil {
			return e
		}
		if count >= 10 {
			return httpx.NewError(httpx.CodeTooManyRequests, "发送过于频繁，请稍后再试")
		}
		if e = q.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.RegistrationChallenge{Email: email}); e != nil {
			return e
		}
		row, e := q.Clauses(lock).Where(q.Email.Eq(email)).First()
		if e != nil {
			return e
		}
		if now.Sub(row.SentAt) < time.Minute {
			return httpx.NewError(httpx.CodeTooManyRequests, "请在 60 秒后重新发送")
		}
		row.SentAt, row.Source = now, source
		row.CodeHash, row.TicketHash, row.Attempts = codeDigest(email, code), "", 0
		row.ExpiresAt = now.Add(10 * time.Minute)
		if e = q.Save(row); e != nil {
			return e
		}
		_, e = q.Where(q.ExpiresAt.Lt(now.Add(-24 * time.Hour))).Delete()
		return e
	})
	if err != nil {
		return err
	}
	if err = s.send(ctx, email, code); err != nil {
		return invalid("验证码发送失败，请稍后重试")
	}
	return nil
}

// 邮箱所有权验证通过后才返回账号状态。登录时用户名优先，需同时检查两个字段。
func registrationAccount(tx *gorm.DB, email string) (dto.RegistrationProof, error) {
	q := repositories.Use(tx).User
	u, err := q.Where(q.Email.Lower().Eq(email)).Or(q.Username.Lower().Eq(email)).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.RegistrationProof{}, nil
	}
	if err != nil {
		return dto.RegistrationProof{}, err
	}
	return dto.RegistrationProof{
		Existing:          true,
		PendingActivation: u.Status == constant.UserStatusPendingActivation,
	}, nil
}

func (*registrationService) Verify(
	ctx context.Context,
	in dto.Registration,
) (dto.RegistrationProof, error) {
	var out dto.RegistrationProof
	email, err := registrationEmail(in.Email)
	if err != nil {
		return out, err
	}
	bad := invalid("验证码错误或已失效，请检查后重试或重新发送")
	if len(in.Code) != 6 {
		return out, bad
	}
	err = sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx).RegistrationChallenge
		row, e := q.Clauses(lock).Where(q.Email.Eq(email)).First()
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return bad
		}
		if e != nil {
			return e
		}
		if row.CodeHash == "" || row.Attempts >= 5 || !row.ExpiresAt.After(time.Now()) {
			return bad
		}
		if !hmac.Equal([]byte(row.CodeHash), []byte(codeDigest(email, in.Code))) {
			// 先提交失败次数，再向调用方报告验证失败。
			row.Attempts++
			return q.Save(row)
		}
		out, e = registrationAccount(tx, email)
		if e != nil {
			return e
		}
		row.CodeHash = ""
		if !out.Existing {
			out.Ticket, e = newToken()
			if e != nil {
				return e
			}
			row.TicketHash = hashToken(out.Ticket)
			row.ExpiresAt = time.Now().Add(15 * time.Minute)
		}
		return q.Save(row)
	})
	if err == nil && !out.Existing && out.Ticket == "" {
		err = bad
	}
	return out, err
}

func cloudPlan(tx *gorm.DB, edition enums.PlanEdition) (entitlement.Service, error) {
	p := repositories.Use(tx).Plan
	row, err := p.Clauses(clause.Locking{Strength: "SHARE"}).
		Where(p.Code.Eq(string(edition))).
		First()
	if err != nil {
		return entitlement.Service{}, err
	}
	service, err := entitlement.FromPlan(tx, row.ID, entitlement.Today())
	if err != nil || service.Edition != edition || row.ID == 0 {
		return service, invalid("当前套餐暂不可用")
	}
	return service, nil
}

func (*registrationService) Complete(
	ctx context.Context,
	in dto.Registration,
	meta dto.RequestMeta,
) (dto.LoginResponse, error) {
	var out dto.LoginResponse
	email, err := registrationEmail(in.Email)
	if err != nil {
		return out, err
	}
	err = sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		r := q.RegistrationChallenge
		row, e := r.Clauses(lock).Where(r.Email.Eq(email)).First()
		if e != nil && !errors.Is(e, gorm.ErrRecordNotFound) {
			return e
		}
		if e != nil || in.Ticket == "" || row.TicketHash != hashToken(in.Ticket) ||
			!row.ExpiresAt.After(time.Now()) {
			return invalid("邮箱验证已失效，请重新验证")
		}
		match, e := registrationAccount(tx, email)
		if e != nil {
			return e
		}
		if match.Existing {
			return conflict("此邮箱已注册，请直接登录")
		}
		free, e := cloudPlan(tx, enums.PlanEditionFree)
		if e != nil {
			return e
		}
		input := dto.PlatformOrganizationRequest{
			Name:           in.Name,
			PlanID:         free.PlanID,
			ActivationMode: "password",
			Admin: dto.CreateUserRequest{
				Username:    "user_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16],
				Email:       email,
				Password:    in.Password,
				DisplayName: "组织管理员",
			},
		}
		org, _, e := OrganizationService.provision(tx, ctx, input, dto.UserResponse{}, "")
		if e != nil {
			return e
		}
		user, e := q.User.Where(q.User.OrganizationID.Eq(org.ID), q.User.Username.Eq(input.Admin.Username)).
			First()
		if e != nil {
			return e
		}
		out, e = AuthService.withDB(tx).
			issueSession(ctx, user, meta, enums.UserTypeUser, "password", nil)
		if e != nil {
			return e
		}
		row.TicketHash = ""
		return r.Save(row)
	})
	return out, err
}
