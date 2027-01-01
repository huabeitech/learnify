package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"learnify/server/internal/config"
	mailer "learnify/server/internal/mail"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/repositories"

	"gorm.io/gorm"
)

const (
	emailCodeTTL      = 10 * time.Minute
	emailTicketTTL    = 15 * time.Minute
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

// Verify 在验证码正确后才执行业务校验。需要继续开户或入组时签发凭据，否则直接消费。
func (emailVerificationService) Verify(
	db *gorm.DB,
	t emailTarget,
	code string,
	onVerified func(*gorm.DB) (bool, error),
) (string, error) {
	if len(code) != emailCodeLength {
		return "", invalid("请输入 6 位验证码")
	}
	expired := invalid("验证码已失效，请重新获取")
	var ticket string
	var rejected error
	err := db.Transaction(func(tx *gorm.DB) error {
		row, err := t.active(tx)
		if err != nil {
			return err
		}
		if row == nil || row.CodeHash == "" {
			return expired
		}
		q := repositories.Use(tx).EmailVerification

		// 身份校验失败要提交尝试次数，事务提交后再返回业务错误。
		reject := func(reason error) error {
			rejected = reason
			row.Attempts++
			if row.Attempts >= emailAttemptLimit {
				rejected = expired
			}
			return q.Save(row)
		}
		if !hmac.Equal([]byte(row.CodeHash), []byte(t.digest(code))) {
			return reject(invalid("验证码错误，请重新输入"))
		}
		issueTicket, err := onVerified(tx)
		if failure, ok := err.(verificationRejected); ok {
			return reject(failure.error)
		}
		if err != nil {
			return err
		}

		now := time.Now()
		row.CodeHash = ""
		row.Attempts = 0
		if issueTicket {
			ticket, err = newToken()
			if err != nil {
				return err
			}
			row.TicketHash = hashToken(ticket)
			row.ExpiresAt = now.Add(emailTicketTTL)
		} else {
			row.ConsumedAt = &now
		}
		return q.Save(row)
	})
	if err != nil {
		return "", err
	}
	return ticket, rejected
}

func (s emailVerificationService) VerifyAndConsume(
	db *gorm.DB,
	t emailTarget,
	code string,
	apply func(*gorm.DB) error,
) error {
	_, err := s.Verify(db, t, code, func(tx *gorm.DB) (bool, error) {
		return false, apply(tx)
	})
	return err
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
