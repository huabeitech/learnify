package services

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// EnsurePlatformAdmin provisions once; existing accounts and passwords are never overwritten.
func (s *userService) EnsurePlatformAdmin(ctx context.Context) error {
	input := config.Current().Auth.InitialAdmin
	username := strings.TrimSpace(input.Username)
	email := strings.TrimSpace(input.Email)
	q := s.query()
	// 初始管理员可以改名，不能再根据配置中的旧用户名重复初始化。
	count, err := q.User.WithContext(ctx).
		Where(q.User.UserType.Eq(string(enums.UserTypeAdmin))).
		Count()
	if err != nil || count > 0 {
		return err
	}
	if username == "" && input.Password == "" && email == "" {
		return errors.New(
			"configure auth.initialAdmin username, email and password to create the first platform administrator",
		)
	}
	if username == "" || input.Password == "" {
		return errors.New(
			"platform administrator username and password must be configured together",
		)
	}
	existing, err := q.User.WithContext(ctx).Where(q.User.Username.Eq(username)).First()
	if err == nil {
		if existing.UserType != enums.UserTypeAdmin {
			return errors.New("platform administrator username is already a tenant user")
		}
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return errors.New(
			"a valid auth.initialAdmin.email is required for platform administrator login",
		)
	}
	_, err = s.createAdministrator(ctx, username, username, email, "", input.Password)
	return err
}

func (s *userService) createAdministrator(
	ctx context.Context,
	username, name, email, phone, password string,
) (string, error) {
	if err := validatePassword(password); err != nil {
		return "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	now := time.Now()
	user := &model.User{
		Username: username, DisplayName: name, Email: &email, Phone: phone,
		UserType: enums.UserTypeAdmin, Status: constant.UserStatusEnabled,
		PasswordHash: string(hash), PasswordChangedAt: &now,
	}
	err = s.query().User.WithContext(ctx).Create(user)
	return user.ID, err
}

func (s *platformService) SaveAdministrator(
	ctx context.Context,
	id string,
	in dto.CreateUserRequest,
) (string, error) {
	name, email, phone := strings.TrimSpace(
		in.DisplayName,
	), strings.TrimSpace(
		in.Email,
	), strings.TrimSpace(
		in.Phone,
	)
	if email == "" {
		return id, httpx.NewError(httpx.CodeInvalidParam, "请填写登录邮箱")
	}
	if err := validateProfileFields(name, email, phone); err != nil {
		return id, err
	}
	svc := UserService.WithDB(sqls.DB().WithContext(ctx))
	username := strings.TrimSpace(in.Username)
	if err := svc.checkUsername(id, username); err != nil {
		return id, err
	}
	if id != "" {
		u := svc.query().User
		err := affected(u.WithContext(ctx).
			Where(u.ID.Eq(id), u.UserType.Eq(string(enums.UserTypeAdmin))).
			UpdateSimple(u.Username.Value(username), u.DisplayName.Value(name), u.Email.Value(email), u.Phone.Value(phone)),
		)
		return id, svc.userWriteError(err, id, username, httpx.CodeInvalidParam)
	}
	id, err := svc.createAdministrator(ctx, username, name, email, phone, in.Password)
	return id, svc.userWriteError(err, "", username, httpx.CodeInvalidParam)
}

func (s *platformService) ResetAdministratorPassword(
	ctx context.Context,
	actor, id, password string,
) error {
	if actor == id {
		return httpx.NewError(httpx.CodeInvalidParam, "请在个人资料中修改自己的密码")
	}
	if err := validatePassword(password); err != nil {
		return err
	}
	u := repositories.Use(sqls.DB()).User
	if _, err := u.WithContext(ctx).Where(u.ID.Eq(id), u.UserType.Eq(string(enums.UserTypeAdmin))).First(); err != nil {
		return err
	}
	return UserService.WithDB(sqls.DB().WithContext(ctx)).updatePassword(id, password, false)
}

func (s *platformService) SetAdministratorStatus(
	ctx context.Context,
	actor, id string,
	status constant.UserStatus,
) error {
	if status != constant.UserStatusEnabled && status != constant.UserStatusDisabled {
		return httpx.NewError(httpx.CodeInvalidParam, "管理员状态无效")
	}
	if actor == id {
		return httpx.NewError(httpx.CodeInvalidParam, "不能停用当前管理员")
	}
	return sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		u := q.User
		// 按固定顺序锁定操作者与目标，防止两名管理员并发互相停用。
		rows, err := u.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(u.UserType.Eq(string(enums.UserTypeAdmin)), u.ID.In(actor, id)).
			Order(u.ID).
			Find()
		if err != nil {
			return err
		}
		if len(rows) != 2 {
			return gorm.ErrRecordNotFound
		}
		for _, row := range rows {
			if row.ID == actor && row.Status != constant.UserStatusEnabled {
				return httpx.NewError(httpx.CodeForbidden, "当前管理员已停用")
			}
		}
		if err := affected(u.Where(u.ID.Eq(id)).UpdateSimple(u.Status.Value(int16(status)))); err != nil {
			return err
		}
		if status == constant.UserStatusDisabled {
			l := q.LoginSession
			_, err = l.Where(l.UserID.Eq(id), l.RevokedAt.IsNull()).Update(l.RevokedAt, time.Now())
		}
		return err
	})
}
