package services

import (
	"context"
	"crypto/hmac"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	mailer "learnify/server/internal/mail"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"

	"gorm.io/gorm"
)

const passwordResetTTL = 30 * time.Minute

var resetWorkers = make(chan struct{}, 32)
var invalidReset = invalid("重置链接已失效，请重新申请")

// 所有合法邮箱先按相同规则限频，账号查询和投递均在响应路径之外。
func (s *authService) RequestPasswordReset(raw, ip string) error {
	email, err := validatedEmail(raw)
	if err != nil {
		return err
	}
	db := s.db()
	if db == nil || mailer.ValidateDashboard() != nil {
		return invalid("邮件服务暂不可用，请联系管理员")
	}
	select {
	case resetWorkers <- struct{}{}:
	default:
		return httpx.NewError(httpx.CodeTooManyRequests, "系统繁忙，请稍后重试")
	}
	go func() {
		defer func() { <-resetWorkers }()
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		recipient, ticket, err := issuePasswordReset(db.WithContext(ctx), email, ip)
		if err == nil && ticket != "" {
			err = mailer.SendPasswordReset(ctx, recipient, ticket)
		}
		var code *httpx.CodeError
		if err != nil && !(errors.As(err, &code) && code.Code == httpx.CodeTooManyRequests) {
			slog.Error("密码重置邮件处理失败")
		}
	}()
	return nil
}

func issuePasswordReset(db *gorm.DB, email, ip string) (string, string, error) {
	var row model.EmailVerification
	var ticket string
	err := db.Transaction(func(tx *gorm.DB) error {
		target := emailTarget{
			purpose: enums.EmailVerificationPurposeResetPassword,
			email:   strings.ToLower(email),
		}
		if err := target.recordSend(tx, ip, passwordResetTTL, &row); err != nil {
			return err
		}
		// 不可找回的账号仅保留限频记录。只向账号实际绑定的邮箱投递。
		user, err := emailLoginAccount(tx, email)
		if err != nil || user == nil {
			return err
		}
		if !canResetPassword(tx, user) {
			return nil
		}
		token, err := newToken()
		if err != nil {
			return err
		}
		row.UserID = user.ID
		row.TicketHash = hashToken(token)
		row.Email = *user.Email
		ticket = strconv.FormatUint(row.ID, 10) + "." + token
		return repositories.Use(tx).EmailVerification.Save(&row)
	})
	return row.Email, ticket, err
}

// 双身份账号与平台入口共用密码，不能通过组织入口重置。
func canResetPassword(tx *gorm.DB, user *model.User) bool {
	return user.UserType == enums.UserTypeUser &&
		AuthService.withDB(tx).accountEnabledForEntry(*user, enums.UserTypeUser)
}

func resetCredential(tx *gorm.DB, ticket string, consume bool) (*model.EmailVerification, error) {
	raw, token, ok := strings.Cut(ticket, ".")
	id, err := strconv.ParseUint(raw, 10, 64)
	if !ok || err != nil || id == 0 || len(token) != 43 {
		return nil, invalidReset
	}
	q := repositories.Use(tx)
	v, u := q.EmailVerification, q.User
	records := v.Where(
		v.ID.Eq(id),
		v.Purpose.Eq(string(enums.EmailVerificationPurposeResetPassword)),
		v.ConsumedAt.IsNull(),
	)
	if consume {
		records = records.Clauses(lock)
	}
	row, err := records.First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, invalidReset
	}
	if err != nil {
		return nil, err
	}
	if !row.ExpiresAt.After(time.Now()) ||
		!hmac.Equal([]byte(row.TicketHash), []byte(hashToken(token))) {
		return nil, invalidReset
	}
	users := u.Where(u.ID.Eq(row.UserID), u.Email.Eq(row.Email))
	if consume {
		users = users.Clauses(lock)
	}
	user, err := users.First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, invalidReset
	}
	if err != nil {
		return nil, err
	}
	if !canResetPassword(tx, user) ||
		user.PasswordChangedAt != nil && !user.PasswordChangedAt.Before(row.SentAt) {
		return nil, invalidReset
	}
	return row, nil
}

func (s *authService) VerifyPasswordReset(ctx context.Context, ticket string) error {
	_, err := resetCredential(s.db().WithContext(ctx), ticket, false)
	return err
}

func (s *authService) ConfirmPasswordReset(ctx context.Context, ticket, password string) error {
	if err := validatePassword(password); err != nil {
		return err
	}
	email, err := s.resetPasswordWithTicket(s.db().WithContext(ctx), ticket, password)
	if err != nil {
		return err
	}
	go func() {
		if err := mailer.SendPasswordChanged(context.Background(), email); err != nil {
			slog.Error("密码变更通知发送失败")
		}
	}()
	return nil
}

func (s *authService) resetPasswordWithTicket(
	db *gorm.DB,
	ticket, password string,
) (string, error) {
	var email string
	err := db.Transaction(func(tx *gorm.DB) error {
		row, err := resetCredential(tx, ticket, true)
		if err != nil {
			return err
		}
		if err = UserService.WithDB(tx).updatePassword(row.UserID, password, false); err != nil {
			return err
		}
		now := time.Now()
		row.ConsumedAt = &now
		row.TicketHash = ""
		email = row.Email
		return repositories.Use(tx).EmailVerification.Save(row)
	})
	return email, err
}
