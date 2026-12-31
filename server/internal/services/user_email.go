package services

import (
	"errors"
	"strings"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// 用户名优先于邮箱登录，检查占用时必须同时匹配两个字段。
func emailLoginAccount(tx *gorm.DB, email string) (*model.User, error) {
	q := repositories.Use(tx).User
	address := strings.ToLower(email)
	u, err := q.Where(q.Email.Lower().Eq(address)).Or(q.Username.Lower().Eq(address)).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return u, err
}

func changeEmailTarget(id, raw string) (emailTarget, error) {
	email, err := validatedEmail(raw)
	return emailTarget{
		purpose: enums.EmailVerificationPurposeChangeEmail,
		userID:  id,
		email:   email,
	}, err
}

// 仅登录标识查重跨组织，实际更新时锁定当前用户。
func emailChangeUser(tx *gorm.DB, target emailTarget) (*model.User, error) {
	q := repositories.Use(tx).User
	user, err := q.Clauses(lock).
		Where(q.ID.Eq(target.userID), q.Status.Eq(int16(constant.UserStatusEnabled))).
		First()
	if err != nil {
		return nil, err
	}
	if user.Email != nil && strings.EqualFold(*user.Email, target.email) {
		return nil, invalid("新邮箱与当前邮箱相同")
	}
	global := tx.WithContext(tenant.WithOrganization(tx.Statement.Context, 0))
	account, err := emailLoginAccount(global, target.email)
	if err != nil {
		return nil, err
	}
	if account != nil {
		return nil, invalid("该邮箱已被使用")
	}
	return user, nil
}

func (s *userService) SendEmailChangeCode(id, raw, ip string) error {
	target, err := changeEmailTarget(id, raw)
	if err != nil {
		return err
	}
	if _, err = emailChangeUser(s.db(), target); err != nil {
		return err
	}
	return EmailVerificationService.Send(s.db(), target, ip)
}

func (s *userService) ChangeEmail(id string, in dto.ChangeEmailRequest) error {
	target, err := changeEmailTarget(id, in.Email)
	if err != nil {
		return err
	}
	if in.CurrentPassword == "" {
		return invalid("请输入当前密码")
	}
	err = EmailVerificationService.VerifyAndConsume(
		s.db(),
		target,
		in.Code,
		func(tx *gorm.DB) error {
			user, e := emailChangeUser(tx, target)
			if e != nil {
				return e
			}
			if bcrypt.CompareHashAndPassword(
				[]byte(user.PasswordHash),
				[]byte(in.CurrentPassword),
			) != nil {
				return verificationRejected{invalid("当前密码错误")}
			}
			u := repositories.Use(tx).User
			return sqls.Affected(u.Where(u.ID.Eq(id)).UpdateSimple(u.Email.Value(target.email)))
		},
	)
	return s.userWriteError(err, id, "", httpx.CodeInvalidParam)
}
