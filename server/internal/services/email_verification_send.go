package services

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"

	mailer "learnify/server/internal/mail"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"

	"gorm.io/gorm"
)

const (
	emailSendInterval = time.Minute
	emailSourceWindow = 10 * time.Minute
	emailSourceLimit  = 10
)

func (s emailVerificationService) Send(db *gorm.DB, t emailTarget, ip string) error {
	if mailer.Validate() != nil {
		return invalid("邮件服务暂不可用，请联系管理员")
	}
	number, err := rand.Int(rand.Reader, big.NewInt(1e6))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%0*d", emailCodeLength, number.Int64())
	if err = db.Transaction(func(tx *gorm.DB) error {
		row := model.EmailVerification{CodeHash: t.digest(code)}
		return t.recordSend(tx, ip, emailCodeTTL, &row)
	}); err != nil {
		return err
	}
	if err = s.deliver(db.Statement.Context, t.purpose, t.email, code); err != nil {
		return invalid("验证码发送失败，请稍后重试")
	}
	return nil
}

// 注册和邀请共用发送额度和旧凭据失效范围，换绑和密码重置各自独立。
func (t emailTarget) sendGroup() (string, []string) {
	switch t.purpose {
	case enums.EmailVerificationPurposeRegister, enums.EmailVerificationPurposeInvitation:
		return "onboarding:", []string{
			string(enums.EmailVerificationPurposeRegister),
			string(enums.EmailVerificationPurposeInvitation),
		}
	default:
		return strings.ReplaceAll(string(t.purpose), "_", "-") + ":", []string{string(t.purpose)}
	}
}

// 先锁定限频维度，再读取时间和发送记录，避免多个实例同时通过首次发送检查。
func (t emailTarget) recordSend(
	tx *gorm.DB,
	ip string,
	ttl time.Duration,
	row *model.EmailVerification,
) error {
	group, purposes := t.sendGroup()
	source := hashToken(ip)
	keys := []string{group + "source:" + source, group + "email:" + strings.ToLower(t.email)}
	if t.userID != "" {
		keys = append(keys, group+"user:"+t.userID)
	}
	if err := sqls.LockTransactionKeys(tx, keys...); err != nil {
		return err
	}
	now := time.Now()
	if err := t.checkRateLimit(tx, purposes, source, now); err != nil {
		return err
	}
	if err := t.invalidatePrevious(tx, purposes, now); err != nil {
		return err
	}

	row.Purpose = t.purpose
	row.Email = t.email
	row.UserID = t.userID
	row.InvitationID = t.invitationID
	row.Source = source
	row.SentAt = now
	row.ExpiresAt = now.Add(ttl)
	return repositories.Use(tx).EmailVerification.Create(row)
}

func (t emailTarget) checkRateLimit(
	tx *gorm.DB,
	purposes []string,
	source string,
	now time.Time,
) error {
	q := repositories.Use(tx).EmailVerification
	count, err := q.Where(q.Purpose.In(purposes...), q.Source.Eq(source), q.SentAt.Gt(now.Add(-emailSourceWindow))).
		Count()
	if err != nil {
		return err
	}
	if count >= emailSourceLimit {
		return httpx.NewError(httpx.CodeTooManyRequests, "发送过于频繁，请稍后再试")
	}

	// 换绑时，更换目标邮箱也不能绕过同一账号的发送间隔。
	recipient := q.Where(q.Email.Lower().Eq(strings.ToLower(t.email)))
	if t.purpose == enums.EmailVerificationPurposeChangeEmail {
		recipient = recipient.Or(q.UserID.Eq(t.userID))
	}
	recent, err := q.Where(q.Purpose.In(purposes...), recipient, q.SentAt.Gt(now.Add(-emailSendInterval))).
		Count()
	if err != nil {
		return err
	}
	if recent > 0 {
		return httpx.NewError(httpx.CodeTooManyRequests, "请在 60 秒后重新发送")
	}
	return nil
}

func (t emailTarget) invalidatePrevious(tx *gorm.DB, purposes []string, now time.Time) error {
	q := repositories.Use(tx).EmailVerification
	previous := q.Where(q.Email.Eq(t.email))
	switch t.purpose {
	case enums.EmailVerificationPurposeResetPassword:
		previous = q.Where(q.Email.Lower().Eq(strings.ToLower(t.email)))
	case enums.EmailVerificationPurposeChangeEmail:
		previous = q.Where(q.UserID.Eq(t.userID))
	}
	_, err := q.Where(q.Purpose.In(purposes...), previous, q.ConsumedAt.IsNull()).
		UpdateSimple(q.CodeHash.Value(""), q.TicketHash.Value(""), q.ConsumedAt.Value(now))
	return err
}

// 即使凭据已经失效，也要保留限频窗口内的发送记录。
func (emailVerificationService) Cleanup(ctx context.Context, db *gorm.DB) error {
	q := repositories.Use(db.WithContext(ctx)).EmailVerification
	now := time.Now()
	_, err := q.Where(q.ExpiresAt.Lt(now), q.SentAt.Lt(now.Add(-max(emailSourceWindow, emailSendInterval)))).
		Delete()
	return err
}
