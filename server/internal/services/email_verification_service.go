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
	mailer "learnify/server/internal/mail"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"

	"gorm.io/gorm"
)

const (
	emailCodeTTL      = 10 * time.Minute
	emailTicketTTL    = 15 * time.Minute
	emailSendInterval = time.Minute
	emailSourceLimit  = 10
	emailAttemptLimit = 5
	emailCodeLength   = 6
)

type emailVerificationService struct {
	deliver func(context.Context, enums.EmailVerificationPurpose, string, string) error
}

var EmailVerificationService = emailVerificationService{deliver: mailer.SendVerificationCode}

// 验证用途和关联身份仅由业务入口指定，不接受客户端传入的用途。
type emailTarget struct {
	purpose      enums.EmailVerificationPurpose
	email        string
	userID       string
	invitationID uint64
}

func (t emailTarget) digest(code string) string {
	mac := hmac.New(sha256.New, []byte(config.Current().MailEncryptionKey))
	fmt.Fprintf(
		mac,
		"%s\x00%s\x00%d\x00%s\x00%s",
		t.purpose,
		t.userID,
		t.invitationID,
		t.email,
		code,
	)
	return hex.EncodeToString(mac.Sum(nil))
}

func validatedEmail(raw string) (string, error) {
	email := strings.TrimSpace(raw)
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 128 ||
		strings.ContainsAny(email, "\r\n") {
		return "", invalid("请输入有效的邮箱")
	}
	return email, nil
}

// 注册和邀请沿用同一限频范围，换绑单独按账号和收件人限频。
func (t emailTarget) reserve(tx *gorm.DB, source string, row *model.EmailVerification) error {
	q := repositories.Use(tx).EmailVerification
	address := strings.ToLower(t.email)
	group := "onboarding:"
	purposes := []string{
		string(enums.EmailVerificationPurposeRegister),
		string(enums.EmailVerificationPurposeInvitation),
	}
	recipient := q.Where(q.Email.Lower().Eq(address))
	switch t.purpose {
	case enums.EmailVerificationPurposeResetPassword:
		group = "reset-password:"
		purposes = []string{string(t.purpose)}
	case enums.EmailVerificationPurposeChangeEmail:
		group = "change-email:"
		purposes = []string{string(t.purpose)}
		recipient = recipient.Or(q.UserID.Eq(t.userID))
	}
	// 多实例按固定顺序串行检查，首次发送时也没有并发插入窗口。
	if tx.Dialector.Name() == "postgres" {
		keys := []string{"source:" + source, "email:" + address}
		if t.userID != "" {
			keys = append(keys, "user:"+t.userID)
		}
		for _, key := range keys {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", group+key).Error; err != nil {
				return err
			}
		}
	}
	now := time.Now()
	count, err := q.Where(q.Purpose.In(purposes...), q.Source.Eq(source), q.SentAt.Gt(now.Add(-emailCodeTTL))).
		Count()
	if err != nil {
		return err
	}
	if count >= emailSourceLimit {
		return httpx.NewError(httpx.CodeTooManyRequests, "发送过于频繁，请稍后再试")
	}
	recent, err := q.Where(q.Purpose.In(purposes...), recipient, q.SentAt.Gt(now.Add(-emailSendInterval))).
		Count()
	if err != nil {
		return err
	}
	if recent > 0 {
		return httpx.NewError(httpx.CodeTooManyRequests, "请在 60 秒后重新发送")
	}
	// 重发只淘汰本用途组内的旧凭据。
	previous := q.Where(q.Email.Eq(t.email))
	if t.purpose == enums.EmailVerificationPurposeResetPassword {
		previous = recipient
	} else if t.userID != "" {
		previous = q.Where(q.UserID.Eq(t.userID))
	}
	if _, err = q.Where(q.Purpose.In(purposes...), previous, q.ConsumedAt.IsNull()).UpdateSimple(q.CodeHash.Value(""), q.TicketHash.Value(""), q.ConsumedAt.Value(now)); err != nil {
		return err
	}
	if _, err = q.Where(q.ExpiresAt.Lt(now), q.SentAt.Lt(now.Add(-emailCodeTTL))).Delete(); err != nil {
		return err
	}
	row.Purpose = t.purpose
	row.Email = t.email
	row.UserID = t.userID
	row.InvitationID = t.invitationID
	row.Source = source
	row.SentAt = now
	row.ExpiresAt = now.Add(emailCodeTTL)
	if t.purpose == enums.EmailVerificationPurposeResetPassword {
		row.ExpiresAt = now.Add(passwordResetTTL)
	}
	return q.Create(row)
}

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
		return t.reserve(tx, hashToken(ip), &model.EmailVerification{CodeHash: t.digest(code)})
	}); err != nil {
		return err
	}
	if err = s.deliver(db.Statement.Context, t.purpose, t.email, code); err != nil {
		return invalid("验证码发送失败，请稍后重试")
	}
	return nil
}

func (t emailTarget) active(tx *gorm.DB) (*model.EmailVerification, error) {
	q := repositories.Use(tx).EmailVerification
	row, err := q.Clauses(lock).
		Where(q.Purpose.Eq(string(t.purpose)), q.Email.Eq(t.email), q.UserID.Eq(t.userID), q.InvitationID.Eq(t.invitationID), q.ConsumedAt.IsNull()).
		Order(q.ID.Desc()).
		First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !row.ExpiresAt.After(time.Now()) || row.Attempts >= emailAttemptLimit {
		return nil, nil
	}
	return row, nil
}

// 业务侧的第二项身份校验失败时，同样计入本次验证码的尝试次数。
type verificationRejected struct{ error }

func (emailVerificationService) verify(
	db *gorm.DB,
	t emailTarget,
	code string,
	success func(*gorm.DB, *model.EmailVerification) error,
) error {
	expired := invalid("验证码已失效，请重新获取")
	if len(code) != emailCodeLength {
		return invalid("请输入 6 位验证码")
	}
	var rejected error
	err := db.Transaction(func(tx *gorm.DB) error {
		row, e := t.active(tx)
		if e != nil {
			return e
		}
		if row == nil || row.CodeHash == "" {
			return expired
		}
		q := repositories.Use(tx).EmailVerification
		if hmac.Equal([]byte(row.CodeHash), []byte(t.digest(code))) {
			e = success(tx, row)
			if e == nil {
				row.CodeHash = ""
				row.Attempts = 0
				if row.TicketHash == "" {
					now := time.Now()
					row.ConsumedAt = &now
				}
				return q.Save(row)
			}
			failure, ok := e.(verificationRejected)
			if !ok {
				return e
			}
			rejected = failure.error
		} else {
			rejected = invalid("验证码错误，请重新输入")
		}
		// 提交错误计数后再返回业务错误，避免因事务回滚而无限重试。
		row.Attempts++
		if row.Attempts >= emailAttemptLimit {
			rejected = expired
		}
		return q.Save(row)
	})
	if err != nil {
		return err
	}
	return rejected
}

// 分步验证在确认邮箱归属后才检查业务资格，只有需要继续办理时才签发凭据。
func (s emailVerificationService) Verify(
	db *gorm.DB,
	t emailTarget,
	code string,
	needsTicket func(*gorm.DB) (bool, error),
) (string, error) {
	var ticket string
	err := s.verify(db, t, code, func(tx *gorm.DB, row *model.EmailVerification) error {
		issue, err := needsTicket(tx)
		if err != nil || !issue {
			return err
		}
		ticket, err = newToken()
		if err != nil {
			return err
		}
		row.TicketHash = hashToken(ticket)
		row.ExpiresAt = time.Now().Add(emailTicketTTL)
		return nil
	})
	return ticket, err
}

func (s emailVerificationService) VerifyAndConsume(
	db *gorm.DB,
	t emailTarget,
	code string,
	apply func(*gorm.DB) error,
) error {
	return s.verify(
		db,
		t,
		code,
		func(tx *gorm.DB, _ *model.EmailVerification) error { return apply(tx) },
	)
}

// 与开户、入组共用事务，业务失败时允许用原凭据重试。
func (emailVerificationService) Consume(tx *gorm.DB, t emailTarget, ticket string) error {
	row, err := t.active(tx)
	if err != nil {
		return err
	}
	if row == nil || ticket == "" || row.TicketHash != hashToken(ticket) {
		return invalid("邮箱验证已失效，请重新验证")
	}
	now := time.Now()
	row.TicketHash = ""
	row.ConsumedAt = &now
	return repositories.Use(tx).EmailVerification.Save(row)
}
