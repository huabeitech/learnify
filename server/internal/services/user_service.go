package services

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"io"
	"log/slog"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrCannotDisableSelf = httpx.NewError(httpx.CodeInvalidParam, "cannot disable current user")
	ErrLastEnabledAdmin  = httpx.NewError(
		httpx.CodeInvalidParam,
		"组织至少需要保留一名已启用的超级管理员",
	)
)

var UserService = &userService{}

type userService struct{ accountScope }

func (s *userService) WithContext(ctx context.Context) *userService {
	return s.WithDB(tenant.DB(s.db(), ctx))
}

func (s *userService) WithDB(db *gorm.DB) *userService {
	return &userService{accountScope{database: db}}
}

func (s *userService) List(
	actorID string,
	page dto.PageQuery,
	keyword string,
	departmentID, roleID uint64,
	excludeRole bool,
) (dto.PageResult[dto.UserResponse], error) {
	actor, err := authorizedActor(s.db(), actorID, constant.PermissionUserView)
	if err != nil {
		return dto.PageResult[dto.UserResponse]{}, err
	}
	users, err := s.pageUsers(page, keyword, departmentID, roleID, excludeRole)
	if err != nil {
		return dto.PageResult[dto.UserResponse]{}, err
	}
	for i := range users.Items {
		users.Items[i].Manageable = checkTargetUser(s.db(), actor, users.Items[i].ID) == nil
	}
	return users, nil
}

func (s *userService) listAll() ([]dto.UserResponse, error) {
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
		if _, err := (&roleService{s.accountScope}).Get(roleID); err != nil {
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
		detail, err := userDetail(s.db(), *user, false)
		if err != nil {
			return nil, err
		}
		result = append(result, detail)
	}
	return result, nil
}

func (s *userService) Create(
	actorID string,
	input dto.CreateUserRequest,
) (result dto.UserResponse, err error) {
	err = govern(
		s.db(),
		actorID,
		constant.PermissionUserCreate,
		0,
		func(scope accountScope, actor dto.UserResponse) error {
			scoped := &userService{scope}
			user, createErr := scoped.createUser(input, nil)
			if createErr != nil {
				return createErr
			}
			result, createErr = userDetail(scoped.db(), *user, false)
			return createErr
		},
	)
	return result, s.userWriteError(err, "", input.Username, httpx.CodeConflict)
}

func (s *userService) createUser(
	input dto.CreateUserRequest,
	invitationID *uint64,
) (*model.User, error) {
	input.Username = normalizeUsername(input.Username)
	input.Email = strings.TrimSpace(input.Email)
	input.Phone = strings.TrimSpace(input.Phone)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if input.Username == "" && input.Email == "" {
		return nil, invalid("登录账号和邮箱至少填写一项")
	}
	if input.Username != "" && !usernamePattern.MatchString(input.Username) {
		return nil, invalid(usernameFormatError)
	}
	if input.DisplayName == "" {
		input.DisplayName = input.Username
	}
	if err := validateProfileFields(input.DisplayName, input.Email, input.Phone); err != nil {
		return nil, err
	}
	if err := validatePassword(input.Password); err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	var email *string
	if input.Email != "" {
		email = &input.Email
	}
	now := time.Now()
	user := model.User{
		InvitationID:      invitationID,
		UserType:          enums.UserTypeUser,
		Username:          optionalUsername(input.Username),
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
			return nil, err
		}
		user.DepartmentID = input.DepartmentID
	}
	if err := entitlement.CheckMemberSlot(s.db(), tenant.ID(s.db())); err != nil {
		return nil, err
	}
	err = s.query().User.Create(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *userService) Update(
	actorID, userID string,
	input dto.UpdateUserRequest,
) (result dto.UserResponse, err error) {
	err = govern(
		s.db(),
		actorID,
		constant.PermissionUserUpdate,
		userID,
		func(scope accountScope, actor dto.UserResponse) error {
			scoped := &userService{scope}
			if err := checkTargetUser(scoped.db(), actor, userID); err != nil {
				return err
			}
			var updateErr error
			// 邮箱可用于找回密码，换绑需具备同等管理权限。
			result, updateErr = scoped.updateUser(
				userID,
				input,
				actor.HasPermission(constant.PermissionUserPasswordReset),
			)
			return updateErr
		},
	)
	return result, s.userWriteError(
		err,
		userID,
		normalizeUsername(stringValue(input.Username)),
		httpx.CodeConflict,
	)
}

func (s *userService) updateUser(
	userID string,
	input dto.UpdateUserRequest,
	canEditEmail bool,
) (dto.UserResponse, error) {
	email := strings.TrimSpace(stringValue(input.Email))
	input.Phone = strings.TrimSpace(input.Phone)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if err := validateProfileFields(input.DisplayName, email, input.Phone); err != nil {
		return dto.UserResponse{}, err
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
		expected := *input.Expected
		expected.Username = nil
		if current != expected ||
			(input.Expected.Username != nil && *input.Expected.Username != user.UsernameText()) {
			return dto.UserResponse{}, httpx.NewError(httpx.CodeConflict, "用户资料已更新，请重新打开编辑")
		}
	}
	assignments := []field.AssignExpr{
		q.User.DisplayName.Value(input.DisplayName),
		q.User.Phone.Value(input.Phone),
	}
	username := user.UsernameText()
	currentEmail := stringValue(user.Email)
	if input.Username != nil {
		username = normalizeUsername(*input.Username)
	}
	emailChanged := input.Email != nil && email != currentEmail
	if user.UserType == enums.UserTypeAdmin && (username != user.UsernameText() || emailChanged) {
		return dto.UserResponse{}, permissionDenied()
	}
	if emailChanged && !canEditEmail {
		return dto.UserResponse{}, invalid("请在个人中心验证新邮箱")
	}
	if input.Email == nil {
		email = currentEmail
	}
	if (input.Username != nil || input.Email != nil) && username == "" && email == "" {
		return dto.UserResponse{}, invalid("登录账号和邮箱至少填写一项")
	}
	if username != user.UsernameText() {
		if username == "" {
			assignments = append(assignments, q.User.Username.Null())
		} else {
			if err := s.checkUsername(userID, username); err != nil {
				return dto.UserResponse{}, err
			}
			assignments = append(assignments, q.User.Username.Value(username))
		}
		user.Username = optionalUsername(username)
	}
	if emailChanged {
		if email == "" {
			assignments = append(assignments, q.User.Email.Null())
			user.Email = nil
		} else {
			global := s.db().WithContext(tenant.WithOrganization(s.db().Statement.Context, 0))
			account, err := emailLoginAccount(global, email)
			if err != nil {
				return dto.UserResponse{}, err
			}
			if account != nil && account.ID != userID {
				return dto.UserResponse{}, invalid("该邮箱已被使用")
			}
			assignments = append(assignments, q.User.Email.Value(email))
			user.Email = &email
		}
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
	if err := sqls.Affected(q.User.Where(q.User.ID.Eq(userID)).UpdateSimple(assignments...)); err != nil {
		return dto.UserResponse{}, err
	}
	user.DisplayName = input.DisplayName
	user.Phone = input.Phone

	return userDetail(s.db(), *user, false)
}

func (s *userService) SetStatus(actorID, userID string, status constant.UserStatus) error {
	return govern(
		s.db(),
		actorID,
		constant.PermissionUserStatusUpdate,
		userID,
		func(scope accountScope, actor dto.UserResponse) error {
			scoped := &userService{scope}
			if err := checkTargetUser(scoped.db(), actor, userID); err != nil {
				return err
			}
			return scoped.setUserStatus(actorID, userID, status)
		},
	)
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
		if err := ensureCanDisableUser(q, userID); err != nil {
			return err
		}
	} else {
		user, err := q.User.Clauses(lock).Where(q.User.ID.Eq(userID)).First()
		if err != nil {
			return err
		}
		if user.Status == constant.UserStatusDisabled && user.UserType == enums.UserTypeUser {
			if err := entitlement.CheckMemberSlot(s.db(), tenant.ID(s.db())); err != nil {
				return err
			}
		}
	}
	// 待激活账号只能通过激活链接转为启用，不能先停用再启用来跳过验证。
	if err := sqls.Affected(q.User.Where(q.User.ID.Eq(userID),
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

func (s *userService) ResetPassword(actorID, userID string, password string) error {
	return govern(
		s.db(),
		actorID,
		constant.PermissionUserPasswordReset,
		userID,
		func(scope accountScope, actor dto.UserResponse) error {
			scoped := &userService{scope}
			if err := checkTargetUser(scoped.db(), actor, userID); err != nil {
				return err
			}
			return scoped.resetPassword(userID, password)
		},
	)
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

const usernameFormatError = "登录账号需为 4–32 位字母、数字、下划线或短横线"

var usernamePattern = regexp.MustCompile(`^[a-z0-9_-]{4,32}$`)

func normalizeUsername(raw string) string { return strings.ToLower(strings.TrimSpace(raw)) }

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func optionalUsername(name string) *string {
	if name == "" {
		return nil
	}
	return &name
}

func (s *userService) UsernameAvailable(userID, username string) (bool, error) {
	username = normalizeUsername(username)
	if !usernamePattern.MatchString(username) {
		return false, invalid(usernameFormatError)
	}
	// 登录账号全局唯一，只有查重时跨组织查询。
	q := repositories.Use(s.db().WithContext(tenant.WithOrganization(s.db().Statement.Context, 0)))
	query := q.User.Where(q.User.Username.Eq(username))
	if userID != "" {
		query = query.Where(q.User.ID.Neq(userID))
	}
	count, err := query.Count()
	return count == 0, err
}

func (s *userService) UpdateProfile(userID string, input dto.UpdateProfileRequest) error {
	return s.db().Transaction(func(tx *gorm.DB) error {
		request := dto.UpdateUserRequest{DisplayName: input.DisplayName, Phone: input.Phone}
		if strings.TrimSpace(input.Email) != "" {
			request.Email = &input.Email
		}
		_, err := s.WithDB(tx).updateUser(userID, request, false)
		return err
	})
}

func (s *userService) ChangeUsername(userID, username, password string) error {
	username = normalizeUsername(username)
	if err := s.checkUsername(userID, username); err != nil {
		return err
	}
	if password == "" {
		return invalid("请输入当前密码")
	}
	err := s.db().Transaction(func(tx *gorm.DB) error {
		u := repositories.Use(tx).User
		user, err := u.Clauses(lock).
			Where(u.ID.Eq(userID), u.Status.Eq(int16(constant.UserStatusEnabled))).
			First()
		if err != nil {
			return err
		}
		if user.UsernameText() == username {
			return invalid("新登录账号与当前账号相同")
		}
		if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
			return invalid("当前密码错误")
		}
		return sqls.Affected(u.Where(u.ID.Eq(userID)).UpdateSimple(u.Username.Value(username)))
	})
	if err != nil {
		return s.userWriteError(err, userID, username, httpx.CodeInvalidParam)
	}
	slog.Info("用户更新登录账号", "userID", userID)
	return nil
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

const avatarPath = "/api/v1/org/auth/avatar/"

// The portal crops photos before upload. Re-encode the bounded PNG to store only pixels.
func (s *userService) UpdateAvatar(user dto.UserResponse, data []byte) (string, error) {
	format, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || format.Width > 512 || format.Height > 512 {
		return "", httpx.NewError(httpx.CodeInvalidParam, "头像必须为不超过 512 × 512 的 PNG 图片")
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return "", httpx.NewError(httpx.CodeInvalidParam, "头像图片损坏")
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		return "", err
	}
	previous, err := s.avatarUser(user.ID, user.AvatarURL)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", httpx.NewError(httpx.CodeConflict, "头像已变更，请刷新后重试")
	}
	if err != nil {
		return "", err
	}
	ctx := s.db().Statement.Context
	location, err := storage.Upload(
		ctx,
		encoded.Bytes(),
		storage.UploadOptions{Purpose: storage.UserAvatar, Extension: "png"},
	)
	if err != nil {
		return "", err
	}
	url := avatarPath + uuid.NewString()
	q := s.query().User
	result, err := q.Where(q.ID.Eq(user.ID), q.AvatarURL.Eq(user.AvatarURL)).UpdateSimple(
		q.AvatarURL.Value(url),
		q.AvatarStorageType.Value(location.Provider),
		q.AvatarObjectKey.Value(location.ObjectKey),
	)
	if err == nil && result.RowsAffected == 0 {
		err = httpx.NewError(httpx.CodeConflict, "头像已变更，请刷新后重试")
	}
	if err != nil {
		return "", errors.Join(err, location.Delete(context.WithoutCancel(ctx)))
	}
	if old, ok := avatarLocation(previous); ok {
		if err := old.Delete(context.WithoutCancel(ctx)); err != nil {
			slog.Warn("obsolete avatar cleanup failed", "error", err)
		}
	}
	return url, nil
}

func (s *userService) OpenAvatar(user dto.UserResponse, id string) (io.ReadCloser, error) {
	if uuid.Validate(id) != nil {
		return nil, httpx.NewError(httpx.CodeNotFound, "头像不存在")
	}
	url := avatarPath + id
	q := s.query()
	u := q.User
	query := u.Select(u.AvatarURL, u.AvatarStorageType, u.AvatarObjectKey).
		Where(u.AvatarURL.Eq(url))
	if user.AvatarURL == url {
		query = query.Where(u.ID.Eq(user.ID))
	} else {
		if !user.HasPermission(constant.PermissionCourseManage) || user.OrganizationID == nil {
			return nil, httpx.NewError(httpx.CodeNotFound, "头像不存在")
		}
		e := q.CourseEnrollment
		query = query.Join(e, e.UserID.EqCol(u.ID), e.OrganizationID.EqCol(u.OrganizationID)).
			Where(e.OrganizationID.Eq(*user.OrganizationID))
	}
	return s.openStoredAvatar(query.First())
}

func (s *userService) OpenMemberAvatar(id string) (io.ReadCloser, error) {
	organizationID := tenant.ID(s.db())
	if organizationID == 0 {
		return nil, httpx.NewError(httpx.CodeNotFound, "头像不存在")
	}
	u := s.query().User
	return s.openStoredAvatar(u.Select(u.AvatarURL, u.AvatarStorageType, u.AvatarObjectKey).
		Where(u.ID.Eq(id), u.OrganizationID.Eq(organizationID)).First())
}

func (s *userService) openStoredAvatar(current *model.User, err error) (io.ReadCloser, error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, httpx.NewError(httpx.CodeNotFound, "头像不存在")
	}
	if err != nil {
		return nil, err
	}
	location, ok := avatarLocation(current)
	if !ok {
		return nil, httpx.NewError(httpx.CodeNotFound, "头像不存在")
	}
	return location.Open(s.db().Statement.Context)
}

func (s *userService) avatarUser(id, url string) (*model.User, error) {
	q := s.query().User
	return q.Select(q.AvatarURL, q.AvatarStorageType, q.AvatarObjectKey).
		Where(q.ID.Eq(id), q.AvatarURL.Eq(url)).First()
}

func avatarLocation(user *model.User) (storage.Location, bool) {
	if user.AvatarStorageType != "" && user.AvatarObjectKey != "" {
		return storage.Location{
			Provider:  user.AvatarStorageType,
			ObjectKey: user.AvatarObjectKey,
		}, true
	}
	return storage.Location{}, false
}

func organizationUserQuery(db *gorm.DB, user model.User) *repositories.Query {
	ctx := tenant.WithOrganization(db.Statement.Context, user.TenantID())
	return repositories.Use(tenant.DB(db, ctx))
}

func userDetail(db *gorm.DB, user model.User, withPermissions bool) (dto.UserResponse, error) {
	if user.UserType == enums.UserTypeAdmin && user.TenantID() == 0 {
		return dto.UserResponse{
			AvatarURL: user.AvatarURL, ID: user.ID,
			UserType:     user.UserType,
			Username:     user.UsernameText(),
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
	q := organizationUserQuery(db, user)
	org, err := q.Organization.Where(q.Organization.ID.Eq(user.TenantID())).First()
	if err != nil {
		return dto.UserResponse{}, err
	}
	return organizationUserDetail(q, user, org.Name, withPermissions)
}

func organizationUserDetail(
	q *repositories.Query,
	user model.User,
	orgName string,
	withPermissions bool,
) (dto.UserResponse, error) {
	roles, err := q.Role.Select(q.Role.ID, q.Role.RoleType, q.Role.Name).
		Join(q.UserRole, q.UserRole.RoleID.EqCol(q.Role.ID)).
		Where(q.UserRole.UserID.Eq(user.ID), q.UserRole.OrganizationID.Eq(user.TenantID())).
		Order(q.Role.ID).
		Find()
	if err != nil {
		return dto.UserResponse{}, err
	}
	detail := dto.UserResponse{
		MustChangePassword: user.MustChangePassword,
		OrganizationName:   orgName,
		OrganizationID:     user.OrganizationID,
		UserType:           user.UserType,
		RoleNames:          []string{},
		ID:                 user.ID,
		Username:           user.UsernameText(),
		Email:              user.Email,
		Phone:              user.Phone,
		DepartmentID:       user.DepartmentID,
		DisplayName:        user.DisplayName,
		AvatarURL:          user.AvatarURL,
		Status:             user.Status,
		LastLoginAt:        user.LastLoginAt,
		RoleIDs:            make([]uint64, 0, len(roles)),
		Permissions:        []string{},
		CreatedAt:          user.CreatedAt,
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
