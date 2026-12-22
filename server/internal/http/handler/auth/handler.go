package auth

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Login(c *gin.Context) error {
	return login(c, enums.UserTypeUser)
}

func AdminLogin(c *gin.Context) error {
	return login(c, enums.UserTypeAdmin)
}

func login(c *gin.Context, userType enums.UserType) error {
	var request dto.LoginRequest
	if err := params.ReadBody(c, &request); err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "登录参数错误")
	}
	account := strings.TrimSpace(request.Account)
	email := strings.TrimSpace(request.Email)
	var result dto.LoginResponse
	var err error
	if userType == enums.UserTypeUser && request.Account != "" {
		if account == "" || utf8.RuneCountInString(account) > 128 || email != "" ||
			request.Password == "" {
			return httpx.NewError(httpx.CodeInvalidParam, "请输入用户名或邮箱和密码")
		}
		result, err = services.UserService.Login(
			c.Request.Context(), account, request.Password, requestMeta(c),
		)
	} else {
		// Platform login and existing email-only clients never resolve a username.
		address, parseErr := mail.ParseAddress(email)
		if request.Account != "" || parseErr != nil || address.Address != email || request.Password == "" {
			return httpx.NewError(httpx.CodeInvalidParam, "请输入有效的邮箱和密码")
		}
		result, err = services.UserService.LoginByEmailForType(
			c.Request.Context(), email, request.Password, requestMeta(c), userType,
		)
	}
	if err != nil {
		if e, ok := err.(*httpx.CodeError); ok {
			return e
		}
		if errors.Is(err, services.ErrInvalidCredentials) ||
			errors.Is(err, services.ErrAccountDisabled) {
			return httpx.NewError(httpx.CodeUnauthorized, "账号或密码错误")
		}
		return internalError(err)
	}
	if userType == enums.UserTypeAdmin {
		auditAccount(c, result.User, "login")
	}
	return httpx.WriteJSON(c, result)
}

func Logout(c *gin.Context) error {
	sessionID, ok := middleware.CurrentSessionID(c)
	if !ok {
		return httpx.NewError(httpx.CodeUnauthorized, "未登录或登录已过期")
	}
	if err := services.UserService.WithContext(c.Request.Context()).
		Logout(sessionID); err != nil {
		return internalError(err)
	}
	return httpx.WriteJSON(c, nil)
}

func Me(c *gin.Context) error {
	user, ok := middleware.CurrentUser(c)
	if !ok {
		return httpx.NewError(httpx.CodeUnauthorized, "未登录或登录已过期")
	}
	return httpx.WriteJSON(c, user)
}

func ChangePassword(c *gin.Context) error {
	var request dto.ChangePasswordRequest
	if err := params.ReadBody(c, &request); err != nil {
		return err
	}
	user, _ := middleware.CurrentUser(c)
	if err := services.UserService.WithContext(c.Request.Context()).
		ChangePassword(user.ID, request.CurrentPassword, request.NewPassword); err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			return httpx.NewError(httpx.CodeInvalidParam, "当前密码错误")
		}
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func ListUsers(c *gin.Context) error {
	query := params.NewQueryParams(c)
	page, err := query.Page()
	if err != nil {
		return err
	}
	var departmentID, roleID uint64
	if err := query.ReadFilters(params.Filter("departmentId", &departmentID, params.PositiveUint64("部门 ID 无效"))); err != nil {
		return err
	}
	_, excludeRole := query.Lookup("excludeRoleId")
	roleParam := "roleId"
	if excludeRole {
		if _, exists := query.Lookup(roleParam); exists {
			return httpx.NewError(httpx.CodeInvalidParam, "角色筛选条件冲突")
		}
		roleParam = "excludeRoleId"
	}
	if err := query.ReadFilters(params.Filter(roleParam, &roleID, params.PositiveUint64("角色 ID 无效"))); err != nil {
		return err
	}
	users, err := services.UserService.WithContext(c.Request.Context()).
		ListUsersAuthorized(actorID(c), page, query.Get("keyword"), departmentID, roleID, excludeRole)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return httpx.NewError(httpx.CodeNotFound, "角色不存在")
	}
	if err != nil {
		return internalError(err)
	}
	return httpx.WriteJSON(c, users)
}

func SetRoleMember(c *gin.Context) error {
	userID, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return err
	}
	roleID, err := httpx.GetPathUint64(c, "roleId")
	if err != nil || roleID == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "角色 ID 无效")
	}
	err = services.UserService.WithContext(c.Request.Context()).
		SetRoleMember(actorID(c), userID, roleID, c.Request.Method == http.MethodPut)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return httpx.NewError(httpx.CodeNotFound, "用户或角色不存在")
	}
	if errors.Is(err, services.ErrLastEnabledAdmin) {
		return httpx.NewError(httpx.CodeInvalidParam, "至少需要保留一名启用的单位管理员")
	}
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func CreateUser(c *gin.Context) error {
	var request dto.CreateUserRequest
	if err := params.ReadBody(c, &request); err != nil {
		return err
	}
	user, err := services.UserService.WithContext(c.Request.Context()).
		CreateUser(actorID(c), request)
	if err != nil {
		return err
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, user)
}

func UpdateUser(c *gin.Context) error {
	userID, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "用户 ID 错误")
	}
	var request dto.UpdateUserRequest
	if err := params.ReadBody(c, &request); err != nil {
		return err
	}
	user, err := services.UserService.WithContext(c.Request.Context()).
		UpdateUser(actorID(c), userID, request)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, user)
}

func UpdateUserStatus(c *gin.Context) error {
	userID, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "用户 ID 错误")
	}
	var request dto.UpdateUserStatusRequest
	if err := params.ReadBody(c, &request); err != nil {
		return err
	}
	currentUser, ok := middleware.CurrentUser(c)
	if !ok {
		return httpx.NewError(httpx.CodeUnauthorized, "未登录或登录已过期")
	}
	if err := services.UserService.WithContext(c.Request.Context()).
		SetUserStatus(currentUser.ID, userID, request.Status); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func ResetPassword(c *gin.Context) error {
	userID, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "用户 ID 错误")
	}
	var request dto.ResetPasswordRequest
	if err := params.ReadBody(c, &request); err != nil {
		return err
	}
	if err := services.UserService.WithContext(c.Request.Context()).
		ResetPassword(actorID(c), userID, request.Password); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func ListRoles(c *gin.Context) error {
	roles, err := services.UserService.WithContext(c.Request.Context()).
		ListRoles()
	if err != nil {
		return internalError(err)
	}
	return httpx.WriteJSON(c, dto.RolesFromModels(roles))
}

func CreateRole(c *gin.Context) error {
	var request dto.CreateRoleRequest
	if err := params.ReadBody(c, &request); err != nil {
		return err
	}
	role, err := services.UserService.WithContext(c.Request.Context()).
		CreateRole(actorID(c), request)
	if err != nil {
		return err
	}
	return httpx.WriteHTTPStatusJSON(
		c,
		http.StatusCreated,
		dto.RolesFromModels([]model.Role{role})[0],
	)
}

func GetRole(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "角色 ID 错误")
	}
	role, err := services.UserService.WithContext(c.Request.Context()).GetRole(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return httpx.NewError(httpx.CodeNotFound, "角色不存在")
	}
	if err != nil {
		return internalError(err)
	}
	return httpx.WriteJSON(c, dto.RolesFromModels([]model.Role{*role})[0])
}

func UpdateRole(c *gin.Context) error {
	roleID, err := httpx.GetPathUint64(c, "id")
	if err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "角色 ID 错误")
	}
	var request dto.UpdateRoleRequest
	if err := params.ReadBody(c, &request); err != nil {
		return err
	}
	role, err := services.UserService.WithContext(c.Request.Context()).
		UpdateRole(actorID(c), roleID, request)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return httpx.NewError(httpx.CodeNotFound, "角色不存在")
	}
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, dto.RolesFromModels([]model.Role{role})[0])
}

func ListPermissions(c *gin.Context) error {
	permissions, err := services.UserService.WithContext(c.Request.Context()).
		ListPermissions()
	if err != nil {
		return internalError(err)
	}
	return httpx.WriteJSON(c, dto.PermissionsFromModels(permissions))
}

func RolePermissions(c *gin.Context) error {
	roleID, err := httpx.GetPathUint64(c, "id")
	if err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "角色 ID 错误")
	}
	permissionCodes, err := services.UserService.WithContext(c.Request.Context()).
		RolePermissionCodes(roleID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.NewError(httpx.CodeNotFound, "角色不存在")
		}
		return err
	}
	return httpx.WriteJSON(c, dto.RolePermissionsResponse{PermissionCodes: permissionCodes})
}

func UpdateRolePermissions(c *gin.Context) error {
	roleID, err := httpx.GetPathUint64(c, "id")
	if err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "角色 ID 错误")
	}
	var request dto.UpdateRolePermissionsRequest
	if err := params.ReadBody(c, &request); err != nil {
		return err
	}
	if err := services.UserService.WithContext(c.Request.Context()).
		UpdateRolePermissions(actorID(c), roleID, request.PermissionCodes); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.NewError(httpx.CodeNotFound, "角色不存在")
		}
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func AssignRoles(c *gin.Context) error {
	userID, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "用户 ID 错误")
	}
	var request dto.AssignRolesRequest
	if err := params.ReadBody(c, &request); err != nil {
		return err
	}
	if err := services.UserService.WithContext(c.Request.Context()).
		AssignRoles(actorID(c), userID, request.RoleIDs); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func requestMeta(c *gin.Context) dto.RequestMeta {
	return dto.RequestMeta{ClientIP: c.ClientIP(), UserAgent: c.Request.UserAgent()}
}

func internalError(err error) error {
	return fmt.Errorf("auth handler: %w", err)
}

func actorID(c *gin.Context) string { user, _ := middleware.CurrentUser(c); return user.ID }

func RoleOptions(c *gin.Context) error {
	roles, err := services.UserService.WithContext(c.Request.Context()).
		RoleOptions(actorID(c))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, dto.RolesFromModels(roles))
}

func auditAccount(c *gin.Context, user dto.UserResponse, action string) {
	if err := services.PlatformService.Record(user, 0, action, user.ID, c.ClientIP(), true); err != nil {
		slog.Error("平台日志写入失败", "error", err)
	}
}
func AdminLogout(c *gin.Context) error {
	user, _ := middleware.CurrentUser(c)
	id, _ := middleware.CurrentSessionID(c)
	if err := services.UserService.Logout(id); err != nil {
		return internalError(err)
	}
	auditAccount(c, user, "logout")
	return httpx.WriteJSON(c, nil)
}
func AdminChangePassword(c *gin.Context) error {
	var input dto.ChangePasswordRequest
	if err := params.ReadBody(c, &input); err != nil {
		return err
	}
	user, _ := middleware.CurrentUser(c)
	if err := services.UserService.ChangePassword(user.ID, input.CurrentPassword, input.NewPassword); err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			return httpx.NewError(httpx.CodeInvalidParam, "当前密码错误")
		}
		return err
	}
	auditAccount(c, user, "password:change")
	return httpx.WriteJSON(c, nil)
}

func UpdateProfile(c *gin.Context) error {
	var input dto.UpdateProfileRequest
	if err := params.ReadBody(c, &input); err != nil {
		return err
	}
	err := services.UserService.WithContext(c.Request.Context()).UpdateProfile(actorID(c), input)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func UsernameAvailable(c *gin.Context) error {
	available, err := services.UserService.WithContext(c.Request.Context()).
		UsernameAvailable(actorID(c), c.Query("username"))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, available)
}
