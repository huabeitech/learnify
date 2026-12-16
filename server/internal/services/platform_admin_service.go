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
	"learnify/server/internal/pkg/enums"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// EnsurePlatformAdmin provisions once; existing accounts and passwords are never overwritten.
func (s *userService) EnsurePlatformAdmin(
	ctx context.Context,
	input config.InitialAdminConfig,
) error {
	username := strings.TrimSpace(input.Username)
	email := strings.TrimSpace(input.Email)
	q := s.query()
	if username == "" && input.Password == "" && email == "" {
		count, err := q.User.WithContext(ctx).
			Where(q.User.UserType.Eq(string(enums.UserTypeAdmin))).
			Count()
		if err != nil {
			return err
		}
		if count == 0 {
			return errors.New(
				"configure auth.initialAdmin username, email and password to create the first platform administrator",
			)
		}
		return nil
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
	if err := validatePassword(input.Password); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now()
	user := &model.User{
		Username:          username,
		DisplayName:       username,
		UserType:          enums.UserTypeAdmin,
		Status:            constant.UserStatusEnabled,
		PasswordHash:      string(hash),
		PasswordChangedAt: &now,
	}
	user.Email = &email
	return q.User.WithContext(ctx).Create(user)
}
