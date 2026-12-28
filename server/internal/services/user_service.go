package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountDisabled    = errors.New("account disabled")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrInvalidRole        = httpx.NewError(httpx.CodeInvalidParam, "invalid role ID")
	ErrInvalidPermission  = httpx.NewError(httpx.CodeInvalidParam, "invalid permission code")
	ErrAdminPermission    = httpx.NewError(
		httpx.CodeInvalidParam,
		"admin role permissions cannot be modified",
	)
	ErrCannotDisableSelf = httpx.NewError(httpx.CodeInvalidParam, "cannot disable current user")
	ErrLastEnabledAdmin  = httpx.NewError(
		httpx.CodeInvalidParam,
		"组织至少需要保留一名已启用的超级管理员",
	)
)

var UserService = newUserService()

type userService struct{ database *gorm.DB }

func (s *userService) db() *gorm.DB {
	if s.database != nil {
		return s.database
	}
	return sqls.DB()
}
func (s *userService) query() *repositories.Query { return repositories.Use(s.db()) }

func newUserService() *userService {
	return &userService{}
}

func (s *userService) Login(
	ctx context.Context,
	account, password string,
	meta dto.RequestMeta,
) (dto.LoginResponse, error) {
	return s.LoginForType(ctx, account, password, meta, enums.UserTypeUser)
}

// LoginByEmail authenticates tenant users using their bound email address.
func (s *userService) LoginByEmail(
	ctx context.Context,
	email, password string,
	meta dto.RequestMeta,
) (dto.LoginResponse, error) {
	return s.LoginByEmailForType(ctx, email, password, meta, enums.UserTypeUser)
}

// LoginByEmailForType authenticates an email for the requested entry type.
func (s *userService) LoginByEmailForType(
	ctx context.Context,
	email, password string,
	meta dto.RequestMeta,
	userType enums.UserType,
) (dto.LoginResponse, error) {
	return s.loginWithAccount(ctx, email, password, meta, userType, true)
}

func (s *userService) LoginForType(
	ctx context.Context,
	account, password string,
	meta dto.RequestMeta,
	userType enums.UserType,
) (dto.LoginResponse, error) {
	return s.loginWithAccount(ctx, account, password, meta, userType, false)
}

func (s *userService) loginWithAccount(
	ctx context.Context,
	account, password string,
	meta dto.RequestMeta,
	userType enums.UserType,
	byEmail bool,
) (dto.LoginResponse, error) {
	if !enums.IsValidUserType(string(userType)) {
		return dto.LoginResponse{}, ErrInvalidCredentials
	}
	account = strings.TrimSpace(account)
	q := s.query()
	entry := userEntryConditions(q, userType)
	match := q.User.Username.Eq(account)
	if byEmail {
		match = q.User.Email.Eq(account)
	}
	user, err := q.User.Where(match).Where(entry...).First()
	// Resolve a username first, even when it looks like an email address.
	// Never retry another identity after a status or password failure.
	if !byEmail && strings.Contains(account, "@") && errors.Is(err, gorm.ErrRecordNotFound) {
		user, err = q.User.Where(q.User.Email.Eq(account)).Where(entry...).First()
	}
	if userType == enums.UserTypeAdmin {
		l := q.LoginCredentialLog
		attempts := l.Where(l.Account.Eq(account))
		// Username and email attempts share the same limit for a matched administrator.
		if err == nil {
			attempts = attempts.Or(l.UserID.Eq(user.ID))
		}
		failures, e := l.Where(attempts, l.Success.Is(false), l.CreatedAt.Gt(time.Now().Add(-time.Minute))).
			Count()
		if e != nil {
			return dto.LoginResponse{}, e
		}
		if failures >= 8 {
			return dto.LoginResponse{}, httpx.NewError(httpx.CodeTooManyRequests, "尝试次数过多，请一分钟后重试")
		}
	}
	if err != nil {
		s.logCredential(nil, account, false, constant.CredentialFailureInvalidCredentials, meta)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.LoginResponse{}, ErrInvalidCredentials
		}
		return dto.LoginResponse{}, err
	}
	if !s.accountEnabledForEntry(*user, userType) {
		s.logCredential(&user.ID, account, false, constant.CredentialFailureAccountDisabled, meta)
		return dto.LoginResponse{}, ErrAccountDisabled
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		s.logCredential(
			&user.ID,
			account,
			false,
			constant.CredentialFailureInvalidCredentials,
			meta,
		)
		return dto.LoginResponse{}, ErrInvalidCredentials
	}

	return s.issueSession(ctx, user, meta, userType, "password", nil)
}

func (s *userService) issueSession(
	ctx context.Context,
	user *model.User,
	meta dto.RequestMeta,
	userType enums.UserType,
	method string,
	externalIdentityID *uint64,
) (dto.LoginResponse, error) {
	token, err := newToken()
	if err != nil {
		return dto.LoginResponse{}, err
	}
	now := time.Now()
	expiresAt := now.Add(config.Current().SessionTTL())
	err = s.db().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		session := model.LoginSession{Entry: string(userType),
			ExternalIdentityID: externalIdentityID, UserID: user.ID, TokenHash: hashToken(token), UserAgent: meta.UserAgent,
			ClientIP: meta.ClientIP, ExpiresAt: expiresAt,
		}
		if err := q.LoginSession.Create(&session); err != nil {
			return err
		}
		if _, err := q.User.Where(q.User.ID.Eq(user.ID)).Update(q.User.LastLoginAt, now); err != nil {
			return err
		}
		return q.LoginCredentialLog.Create(
			&model.LoginCredentialLog{
				UserID:    &user.ID,
				Account:   user.Username,
				Method:    method,
				Success:   true,
				ClientIP:  meta.ClientIP,
				UserAgent: meta.UserAgent,
				CreatedAt: now,
			},
		)
	})
	if err != nil {
		return dto.LoginResponse{}, err
	}
	user.LastLoginAt = &now
	detail, err := s.userDetailForEntry(*user, userType)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	return dto.LoginResponse{AccessToken: token, ExpiresAt: expiresAt, User: detail}, nil
}

func (s *userService) CurrentUser(token string) (dto.UserResponse, *model.LoginSession, error) {
	return s.CurrentUserForType(token, "")
}

// CurrentUserForType renders permissions for the requested entry without mutating service scope.
func (s *userService) CurrentUserForType(
	token string,
	userType enums.UserType,
) (dto.UserResponse, *model.LoginSession, error) {
	q := s.query()
	session, err := q.LoginSession.Where(q.LoginSession.TokenHash.Eq(hashToken(token)), q.LoginSession.RevokedAt.IsNull(), q.LoginSession.ExpiresAt.Gt(time.Now())).
		First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.UserResponse{}, nil, ErrUnauthorized
		}
		return dto.UserResponse{}, nil, err
	}
	if session.Entry == "" || userType == enums.UserTypeAdmin && session.ExternalIdentityID != nil {
		return dto.UserResponse{}, nil, ErrUnauthorized
	}
	user, err := q.User.Where(q.User.ID.Eq(session.UserID)).First()
	if err != nil {
		return dto.UserResponse{}, nil, ErrUnauthorized
	}
	if !s.accountEnabled(*user) ||
		(userType == enums.UserTypeUser && user.TenantID() != 0 && !s.organizationEnabled(user.TenantID())) {
		return dto.UserResponse{}, nil, ErrUnauthorized
	}
	detail, err := s.userDetailForEntry(*user, userType)
	return detail, session, err
}

func (s *userService) Logout(sessionID uint64) error {
	now := time.Now()
	q := s.query()
	_, err := q.LoginSession.Where(q.LoginSession.ID.Eq(sessionID), q.LoginSession.RevokedAt.IsNull()).
		Update(q.LoginSession.RevokedAt, now)
	return err
}

func (s *userService) ChangePassword(userID string, currentPassword, newPassword string) error {
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	q := s.query()
	user, err := q.User.Where(q.User.ID.Eq(userID)).First()
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)) != nil {
		return ErrInvalidCredentials
	}
	if user.MustChangePassword && newPassword == currentPassword {
		return httpx.NewError(httpx.CodeInvalidParam, "新密码不能与初始密码相同")
	}
	return s.updatePassword(userID, newPassword, false)
}

func (s *userService) ListUsers() ([]dto.UserResponse, error) {
	items, err := s.query().User.Order(s.query().User.ID).Find()
	if err != nil {
		return nil, err
	}
	return s.renderUsers(items)
}

func (s *userService) pageUsers(
	page dto.PageQuery,
	keyword string,
	departmentID, roleID uint64,
	excludeRole bool,
) (dto.PageResult[dto.UserResponse], error) {
	u := s.query().User
	query := u.Order(u.ID)
	if roleID != 0 {
		if _, err := s.GetRole(roleID); err != nil {
			return dto.PageResult[dto.UserResponse]{}, err
		}
		link := s.query().UserRole
		member := gen.Exists(
			link.Where(
				link.UserID.EqCol(u.ID),
				link.RoleID.Eq(roleID),
				link.OrganizationID.Eq(tenant.ID(s.db())),
			),
		)
		if excludeRole {
			query = query.Not(member)
		} else {
			query = query.Where(member)
		}
	}
	if departmentID != 0 {
		query = query.Where(u.DepartmentID.Eq(departmentID))
	}
	if keyword = strings.ToLower(strings.TrimSpace(keyword)); keyword != "" {
		query = query.Where(field.Or(
			repositories.SearchContains(u.Username.Lower(), keyword),
			repositories.SearchContains(u.DisplayName.Lower(), keyword),
			repositories.SearchContains(u.Email.Lower(), keyword),
			repositories.SearchContains(u.Phone.Lower(), keyword),
		))
	}
	items, total, err := query.FindByPage(page.Offset(), page.PageSize)
	if err != nil {
		return dto.PageResult[dto.UserResponse]{}, err
	}
	users, err := s.renderUsers(items)
	return dto.NewPageResult(users, total), err
}

func (s *userService) renderUsers(items []*model.User) ([]dto.UserResponse, error) {
	result := make([]dto.UserResponse, 0, len(items))
	for _, user := range items {
		detail, err := s.userDetail(*user, false)
		if err != nil {
			return nil, err
		}
		result = append(result, detail)
	}
	return result, nil
}

func (s *userService) createUser(input dto.CreateUserRequest) (dto.UserResponse, error) {
	input.Username = strings.TrimSpace(input.Username)
	input.Email = strings.TrimSpace(input.Email)
	input.Phone = strings.TrimSpace(input.Phone)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if input.Username == "" {
		return dto.UserResponse{}, httpx.NewError(httpx.CodeInvalidParam, "username is required")
	}
	if err := validatePassword(input.Password); err != nil {
		return dto.UserResponse{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.UserResponse{}, err
	}
	var email *string
	if input.Email != "" {
		email = &input.Email
	}
	if input.DisplayName == "" {
		input.DisplayName = input.Username
	}
	now := time.Now()
	user := model.User{
		UserType:          enums.UserTypeUser,
		Username:          input.Username,
		Email:             email,
		Phone:             input.Phone,
		DisplayName:       input.DisplayName,
		PasswordHash:      string(hash),
		Status:            constant.UserStatusEnabled,
		PasswordChangedAt: &now,
	}
	if input.DepartmentID != nil && *input.DepartmentID > 0 {
		q := s.query()
		if _, err := q.Department.Where(q.Department.ID.Eq(*input.DepartmentID)).First(); err != nil {
			return dto.UserResponse{}, err
		}
		user.DepartmentID = input.DepartmentID
	}
	err = s.query().User.Create(&user)
	if err != nil {
		return dto.UserResponse{}, err
	}
	return s.userDetail(user, false)
}

func (s *userService) updateUser(
	userID string,
	input dto.UpdateUserRequest,
) (dto.UserResponse, error) {
	input.Email = strings.TrimSpace(input.Email)
	input.Phone = strings.TrimSpace(input.Phone)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if input.DisplayName == "" {
		return dto.UserResponse{}, httpx.NewError(httpx.CodeInvalidParam, "displayName is required")
	}
	var email *string
	if input.Email != "" {
		email = &input.Email
	}
	q := s.query()
	user, err := q.User.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where(q.User.ID.Eq(userID)).
		First()
	if err != nil {
		return dto.UserResponse{}, err
	}
	if user.Status == constant.UserStatusPendingActivation {
		return dto.UserResponse{}, permissionDenied()
	}
	// Login and password changes also update UpdatedAt. Only compare editable fields.
	if input.Expected != nil {
		current := dto.UserEditSnapshot{DisplayName: user.DisplayName, Phone: user.Phone}
		if user.DepartmentID != nil {
			current.DepartmentID = *user.DepartmentID
		}
		if user.Email != nil {
			current.Email = *user.Email
		}
		if current != *input.Expected {
			return dto.UserResponse{}, httpx.NewError(httpx.CodeConflict, "用户资料已更新，请重新打开编辑")
		}
	}
	assignments := []field.AssignExpr{
		q.User.DisplayName.Value(input.DisplayName),
		q.User.Phone.Value(input.Phone),
	}
	if email == nil {
		assignments = append(assignments, q.User.Email.Null())
	} else {
		assignments = append(assignments, q.User.Email.Value(*email))
	}
	if input.DepartmentID != nil {
		if *input.DepartmentID == 0 {
			assignments = append(assignments, q.User.DepartmentID.Null())
			user.DepartmentID = nil
		} else {
			if _, err := q.Department.Where(q.Department.ID.Eq(*input.DepartmentID)).First(); err != nil {
				return dto.UserResponse{}, err
			}
			assignments = append(assignments, q.User.DepartmentID.Value(*input.DepartmentID))
			user.DepartmentID = input.DepartmentID
		}
	}
	if err := affected(q.User.Where(q.User.ID.Eq(userID)).UpdateSimple(assignments...)); err != nil {
		return dto.UserResponse{}, err
	}
	user.DisplayName = input.DisplayName
	user.Phone = input.Phone
	user.Email = email
	return s.userDetail(*user, false)
}

func (s *userService) setUserStatus(actorID, userID string, status constant.UserStatus) error {
	if status != constant.UserStatusEnabled && status != constant.UserStatusDisabled {
		return httpx.NewError(httpx.CodeInvalidParam, "invalid user status")
	}
	if status == constant.UserStatusDisabled && actorID == userID {
		return ErrCannotDisableSelf
	}
	q := s.query()
	if status == constant.UserStatusDisabled {
		if err := s.ensureCanDisableUser(q, userID); err != nil {
			return err
		}
	}
	// 待激活账号只能通过激活链接转为启用，不能先停用再启用来跳过验证。
	if err := affected(q.User.Where(q.User.ID.Eq(userID),
		q.User.Status.In(int16(constant.UserStatusEnabled), int16(constant.UserStatusDisabled)),
	).UpdateSimple(q.User.Status.Value(int16(status)))); err != nil {
		return err
	}
	if status == constant.UserStatusDisabled {
		now := time.Now()
		_, err := q.LoginSession.Where(q.LoginSession.UserID.Eq(userID), q.LoginSession.RevokedAt.IsNull()).
			Update(q.LoginSession.RevokedAt, now)
		return err
	}
	return nil
}

func (s *userService) ensureCanDisableUser(q *repositories.Query, userID string) error {
	user, err := q.User.Where(q.User.ID.Eq(userID)).First()
	if err != nil {
		return err
	}
	roles, err := q.Role.Select(q.Role.RoleType).
		Join(q.UserRole, q.UserRole.RoleID.EqCol(q.Role.ID)).
		Where(q.UserRole.UserID.Eq(user.ID), q.UserRole.OrganizationID.Eq(user.TenantID())).
		Find()
	if err != nil {
		return err
	}
	isAdmin := false
	for _, role := range roles {
		if role.RoleType == enums.RoleTypeOrgAdmin {
			isAdmin = true
			break
		}
	}
	if !isAdmin {
		return nil
	}
	count, err := q.User.
		Join(q.UserRole, q.UserRole.UserID.EqCol(q.User.ID)).
		Join(q.Role, q.Role.ID.EqCol(q.UserRole.RoleID)).
		Where(q.User.Status.Eq(int16(constant.UserStatusEnabled)), q.Role.RoleType.Eq(string(enums.RoleTypeOrgAdmin))).
		Count()
	if err != nil {
		return err
	}
	if count <= 1 {
		return ErrLastEnabledAdmin
	}
	return nil
}

func (s *userService) resetPassword(userID string, password string) error {
	if err := validatePassword(password); err != nil {
		return err
	}
	q := s.query()
	user, err := q.User.Where(q.User.ID.Eq(userID)).First()
	if err != nil {
		return err
	}
	if user.UserType == enums.UserTypeAdmin || user.Status == constant.UserStatusPendingActivation {
		return permissionDenied()
	}
	return s.updatePassword(userID, password, true)
}

func (s *userService) GetRole(id uint64) (*model.Role, error) {
	q := s.query().Role
	return q.Where(q.ID.Eq(id)).First()
}

func (s *userService) ListRoles() ([]model.Role, error) {
	items, err := s.query().Role.Order(s.query().Role.ID).Find()
	if err != nil {
		return nil, err
	}
	roles := make([]model.Role, 0, len(items))
	for _, item := range items {
		roles = append(roles, *item)
	}
	return roles, nil
}

func (s *userService) createRole(input dto.CreateRoleRequest) (model.Role, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > 128 {
		return model.Role{}, httpx.NewError(httpx.CodeInvalidParam, "角色名称须为 1 至 128 个字符")
	}
	role := model.Role{
		RoleType:    enums.RoleTypeCustom,
		Name:        name,
		Description: strings.TrimSpace(input.Description),
	}
	err := s.query().Role.Create(&role)
	return role, err
}

func (s *userService) ListPermissions() ([]model.Permission, error) {
	items, err := s.query().
		Permission.Order(s.query().Permission.Module, s.query().Permission.Code).
		Find()
	if err != nil {
		return nil, err
	}
	permissions := make([]model.Permission, 0, len(items))
	for _, definition := range constant.BuiltinPermissions() {
		for _, item := range items {
			if item.Code == definition.Code {
				permissions = append(permissions, *item)
				break
			}
		}
	}
	return permissions, nil
}

func (s *userService) RolePermissionCodes(roleID uint64) ([]string, error) {
	q := s.query()
	role, err := q.Role.Where(q.Role.ID.Eq(roleID)).First()
	if err != nil {
		return nil, err
	}
	if role.RoleType == enums.RoleTypeOrgAdmin {
		return constant.PermissionCodes(), nil
	}
	codes := make([]string, 0)
	err = q.Permission.Select(q.Permission.Code).
		Join(q.RolePermission, q.RolePermission.PermissionID.EqCol(q.Permission.ID)).
		Where(q.RolePermission.RoleID.Eq(roleID)).
		Order(q.Permission.Code).
		Scan(&codes)
	return constant.EffectivePermissions(false, codes), err
}

func (s *userService) updateRolePermissions(roleID uint64, permissionCodes []string) error {
	permissionCodes = uniqueTrimmedValues(permissionCodes)
	return s.db().Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		role, err := q.Role.Where(q.Role.ID.Eq(roleID)).First()
		if err != nil {
			return err
		}
		if role.RoleType == enums.RoleTypeOrgAdmin {
			return ErrAdminPermission
		}
		if _, err := q.RolePermission.Where(q.RolePermission.RoleID.Eq(roleID)).Delete(); err != nil {
			return err
		}
		if len(permissionCodes) == 0 {
			return nil
		}
		permissions, err := q.Permission.Where(q.Permission.Code.In(permissionCodes...)).Find()
		if err != nil {
			return err
		}
		if len(permissions) != len(permissionCodes) {
			return ErrInvalidPermission
		}
		bindings := make([]*model.RolePermission, 0, len(permissions))
		for _, permission := range permissions {
			bindings = append(bindings, &model.RolePermission{
				RoleID:       roleID,
				PermissionID: permission.ID,
			})
		}
		return q.RolePermission.CreateInBatches(bindings, len(bindings))
	})
}

func (s *userService) assignRoles(userID string, roles []*model.Role) error {
	q := s.query()
	hasAdmin := false
	for _, role := range roles {
		if role.RoleType == enums.RoleTypeOrgAdmin {
			hasAdmin = true
			break
		}
	}
	if !hasAdmin {
		if err := s.ensureCanDisableUser(q, userID); err != nil {
			return err
		}
	}
	if _, err := q.UserRole.Where(q.UserRole.UserID.Eq(userID)).Delete(); err != nil {
		return err
	}
	for _, role := range roles {
		if err := q.UserRole.Create(&model.UserRole{UserID: userID, RoleID: role.ID}); err != nil {
			return err
		}
	}
	return nil
}

func (s *userService) userDetail(user model.User, withPermissions bool) (dto.UserResponse, error) {
	if user.TenantID() != 0 {
		s = s.WithDB(
			tenant.DB(
				s.db(),
				tenant.WithOrganization(s.db().Statement.Context, user.TenantID()),
			),
		)
	}
	if user.UserType == enums.UserTypeAdmin && user.TenantID() == 0 {
		return dto.UserResponse{
			AvatarURL: user.AvatarURL, ID: user.ID,
			UserType:     user.UserType,
			Username:     user.Username,
			Email:        user.Email,
			DepartmentID: user.DepartmentID,
			DisplayName:  user.DisplayName,
			Phone:        user.Phone,
			Status:       user.Status,
			LastLoginAt:  user.LastLoginAt,
			CreatedAt:    user.CreatedAt,
			RoleIDs:      []uint64{},
			RoleNames:    []string{},
			Permissions:  []string{},
		}, nil
	}
	q := s.query()
	roles, err := q.Role.Select(q.Role.ID, q.Role.RoleType, q.Role.Name).
		Join(q.UserRole, q.UserRole.RoleID.EqCol(q.Role.ID)).
		Where(q.UserRole.UserID.Eq(user.ID), q.UserRole.OrganizationID.Eq(user.TenantID())).
		Order(q.Role.ID).
		Find()
	if err != nil {
		return dto.UserResponse{}, err
	}
	org, err := q.Organization.Where(q.Organization.ID.Eq(user.TenantID())).First()
	if err != nil {
		return dto.UserResponse{}, err
	}
	detail := dto.UserResponse{
		MustChangePassword: user.MustChangePassword, OrganizationName: org.Name,
		OrganizationID: user.OrganizationID,
		UserType:       user.UserType,
		RoleNames:      []string{},
		ID:             user.ID,
		Username:       user.Username,
		Email:          user.Email,
		Phone:          user.Phone,
		DepartmentID:   user.DepartmentID,
		DisplayName:    user.DisplayName,
		AvatarURL:      user.AvatarURL,
		Status:         user.Status,
		LastLoginAt:    user.LastLoginAt,
		RoleIDs:        make([]uint64, 0, len(roles)),
		Permissions:    []string{},
		CreatedAt:      user.CreatedAt,
	}
	for _, role := range roles {
		detail.RoleIDs = append(detail.RoleIDs, role.ID)
		detail.RoleNames = append(detail.RoleNames, role.Name)
		if role.RoleType == enums.RoleTypeOrgAdmin {
			detail.IsOrgAdmin = true
		}
	}
	if withPermissions {
		permissions := []string{}
		err := q.Permission.Distinct(q.Permission.Code).
			Join(q.RolePermission, q.RolePermission.PermissionID.EqCol(q.Permission.ID)).
			Join(q.UserRole, q.UserRole.RoleID.EqCol(q.RolePermission.RoleID)).
			Where(q.UserRole.UserID.Eq(user.ID), q.UserRole.OrganizationID.Eq(user.TenantID())).
			Order(q.Permission.Code).
			Scan(&permissions)
		if err != nil {
			return dto.UserResponse{}, err
		}
		detail.Permissions = constant.EffectivePermissions(detail.IsOrgAdmin, permissions)
	}
	return detail, nil
}

func uniqueTrimmedValues(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func (s *userService) updatePassword(userID string, password string, force bool) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now()
	return s.db().Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		if _, err := q.User.Where(q.User.ID.Eq(userID)).UpdateSimple(
			q.User.PasswordHash.Value(string(hash)), q.User.MustChangePassword.Value(force),
			q.User.PasswordChangedAt.Value(now),
		); err != nil {
			return err
		}
		_, err := q.LoginSession.Where(q.LoginSession.UserID.Eq(userID), q.LoginSession.RevokedAt.IsNull()).
			Update(q.LoginSession.RevokedAt, now)
		return err
	})
}

func (s *userService) logCredential(
	userID *string,
	account string,
	success bool,
	failureReason string,
	meta dto.RequestMeta,
) {
	_ = s.query().LoginCredentialLog.Create(
		&model.LoginCredentialLog{
			UserID:        userID,
			Account:       account,
			Success:       success,
			FailureReason: failureReason,
			ClientIP:      meta.ClientIP,
			UserAgent:     meta.UserAgent,
			CreatedAt:     time.Now(),
		},
	)
}

func validatePassword(password string) error {
	if len(password) > 72 {
		return httpx.NewError(httpx.CodeInvalidParam, "password cannot exceed 72 bytes")
	}
	if len(password) < 8 {
		return httpx.NewError(httpx.CodeInvalidParam, "password must contain at least 8 characters")
	}
	hasLetter := false
	hasDigit := false
	for _, value := range password {
		if unicode.IsLetter(value) {
			hasLetter = true
		}
		if unicode.IsDigit(value) {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return httpx.NewError(
			httpx.CodeInvalidParam,
			"password must contain at least one letter and one number",
		)
	}
	return nil
}

func newToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func hashToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return fmt.Sprintf("%x", digest[:])
}

func (s *userService) organizationEnabled(id uint64) bool {
	if id == 0 {
		return false
	}
	q := s.query()
	org, err := q.Organization.Where(q.Organization.ID.Eq(id), q.Organization.Enabled.Is(true)).
		First()
	return err == nil && org != nil
}

func (s *userService) accountEnabled(user model.User) bool {
	if user.Status != constant.UserStatusEnabled {
		return false
	}
	switch user.UserType {
	case enums.UserTypeAdmin:
		return user.OrganizationID == nil || user.TenantID() > 0
	case enums.UserTypeUser:
		return s.organizationEnabled(user.TenantID())
	default:
		return false
	}
}

// userEntryConditions separates platform privilege from tenant membership.
func userEntryConditions(q *repositories.Query, entry enums.UserType) []gen.Condition {
	if entry == enums.UserTypeAdmin {
		return []gen.Condition{q.User.UserType.Eq(string(enums.UserTypeAdmin))}
	}
	return []gen.Condition{
		q.User.UserType.In(string(enums.UserTypeUser), string(enums.UserTypeAdmin)),
		q.User.OrganizationID.Gt(0),
	}
}

func (s *userService) accountEnabledForEntry(user model.User, entry enums.UserType) bool {
	if !s.accountEnabled(user) {
		return false
	}
	if entry == enums.UserTypeAdmin {
		return user.UserType == enums.UserTypeAdmin
	}
	return s.organizationEnabled(user.TenantID())
}

func (s *userService) userDetailForEntry(
	user model.User,
	entry enums.UserType,
) (dto.UserResponse, error) {
	if entry == enums.UserTypeAdmin && user.UserType == enums.UserTypeAdmin {
		// Platform responses do not load tenant roles or inject a tenant scope.
		user.OrganizationID = nil
	}
	return s.userDetail(user, true)
}
