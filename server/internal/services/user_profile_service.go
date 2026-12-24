package services

import (
	"errors"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"gorm.io/gorm"
)

func (s *userService) UsernameAvailable(userID, username string) (bool, error) {
	username = strings.TrimSpace(username)
	if username == "" || utf8.RuneCountInString(username) > 64 ||
		strings.ContainsFunc(username, unicode.IsSpace) {
		return false, httpx.NewError(httpx.CodeInvalidParam, "登录账号需为 1–64 个字符，且不能包含空白字符")
	}
	// Account names are globally unique, so this availability-only query intentionally crosses tenants.
	q := repositories.Use(s.db().WithContext(tenant.WithOrganization(s.db().Statement.Context, 0)))
	query := q.User.Where(q.User.Username.Eq(username))
	if userID != "" {
		query = query.Where(q.User.ID.Neq(userID))
	}
	count, err := query.Count()
	return count == 0, err
}

func (s *userService) UpdateProfile(userID string, input dto.UpdateProfileRequest) error {
	input.Username = strings.TrimSpace(input.Username)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.Email = strings.TrimSpace(input.Email)
	input.Phone = strings.TrimSpace(input.Phone)
	if err := s.checkUsername(userID, input.Username); err != nil {
		return err
	}
	if err := validateProfileFields(input.DisplayName, input.Email, input.Phone); err != nil {
		return err
	}
	err := s.db().Transaction(func(tx *gorm.DB) error {
		scoped := &userService{database: tx}
		if _, err := scoped.updateUser(userID, dto.UpdateUserRequest{DisplayName: input.DisplayName, Email: input.Email, Phone: input.Phone}); err != nil {
			return err
		}
		q := scoped.query()
		return affected(
			q.User.Where(q.User.ID.Eq(userID)).UpdateSimple(q.User.Username.Value(input.Username)),
		)
	})
	return s.userWriteError(err, userID, input.Username, httpx.CodeInvalidParam)
}

func (s *userService) userWriteError(err error, userID, username string, code int) error {
	if err == nil {
		return nil
	}
	// Check availability after rollback, when the transaction is usable again.
	if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(err.Error(), "23505") ||
		strings.Contains(strings.ToLower(err.Error()), "unique constraint") ||
		strings.Contains(err.Error(), "duplicate key") {
		if username != "" {
			available, checkErr := s.UsernameAvailable(userID, username)
			if checkErr != nil {
				return httpx.NewError(code, "用户名或邮箱已被使用")
			}
			if !available {
				return httpx.NewError(code, "该登录账号已被使用")
			}
		}
		return httpx.NewError(code, "该邮箱已被使用")
	}
	return err
}

func validateProfileFields(name, email, phone string) error {
	if name == "" || utf8.RuneCountInString(name) > 64 ||
		utf8.RuneCountInString(phone) > 32 ||
		len(email) > 128 {
		return httpx.NewError(httpx.CodeInvalidParam, "姓名不能为空，姓名、邮箱或手机号长度超出限制")
	}
	if email != "" {
		address, err := mail.ParseAddress(email)
		if err != nil || address.Address != email {
			return httpx.NewError(httpx.CodeInvalidParam, "邮箱格式错误")
		}
	}
	return nil
}

func (s *userService) checkUsername(userID, username string) error {
	available, err := s.UsernameAvailable(userID, username)
	if err != nil {
		return err
	}
	if !available {
		return httpx.NewError(httpx.CodeInvalidParam, "该登录账号已被使用")
	}
	return nil
}
