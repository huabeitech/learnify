package services

import (
	"fmt"
	"log/slog"
	"slices"

	"strings"
	"unicode/utf8"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func permissionDenied() error {
	return httpx.NewError(httpx.CodeForbidden, "没有操作权限或目标超出可委派范围")
}

func (s *userService) ListUsersAuthorized(
	actorID string,
	page dto.PageQuery,
	keyword string,
	departmentID, roleID uint64,
	excludeRole bool,
) (dto.PageResult[dto.UserResponse], error) {
	actor, err := s.actor(actorID, "user:view")
	if err != nil {
		return dto.PageResult[dto.UserResponse]{}, err
	}
	users, err := s.pageUsers(page, keyword, departmentID, roleID, excludeRole)
	if err != nil {
		return dto.PageResult[dto.UserResponse]{}, err
	}
	for i := range users.Items {
		users.Items[i].Manageable = s.targetUser(actor, users.Items[i].ID) == nil
	}
	return users, nil
}

func (s *userService) actor(id string, permission string) (dto.UserResponse, error) {
	q := s.query()
	user, err := q.User.Where(q.User.ID.Eq(id)).First()
	if err != nil {
		return dto.UserResponse{}, err
	}
	detail, err := s.userDetail(*user, true)
	if err != nil {
		return detail, err
	}
	if user.Status != constant.UserStatusEnabled ||
		!constant.HasPermission(detail.IsOrgAdmin, detail.Permissions, permission) {
		return detail, permissionDenied()
	}
	return detail, nil
}

// The built-in role row serializes governance writes, including concurrent last-admin changes.
func (s *userService) govern(
	actorID string,
	permission string,
	targetID any,
	action func(*userService, dto.UserResponse) error,
) error {
	err := s.db().Transaction(func(tx *gorm.DB) error {
		scoped := &userService{database: tx}
		q := scoped.query()
		if _, err := q.Role.Clauses(clause.Locking{Strength: "UPDATE"}).Where(q.Role.RoleType.Eq(string(enums.RoleTypeOrgAdmin))).First(); err != nil {
			return err
		}
		actor, err := scoped.actor(actorID, permission)
		if err != nil {
			return err
		}
		return action(scoped, actor)
	})
	slog.Info(
		"permission governance",
		"actorId",
		actorID,
		"operation",
		permission,
		"targetId",
		targetID,
		"success",
		err == nil,
	)
	return err
}

func canDelegate(actor dto.UserResponse, codes []string) bool {
	if actor.IsOrgAdmin {
		return true
	}
	for _, code := range codes {
		p, ok := constant.Permission(code)
		if !ok || !p.Delegable ||
			!constant.HasPermission(actor.IsOrgAdmin, actor.Permissions, code) {
			return false
		}
	}
	return true
}

func (s *userService) targetUser(actor dto.UserResponse, id string) error {
	q := s.query()
	user, err := q.User.Where(q.User.ID.Eq(id)).First()
	if err != nil {
		return err
	}
	// Tenant governance must not let another account take over a platform administrator.
	if user.UserType == enums.UserTypeAdmin && actor.ID != user.ID {
		return permissionDenied()
	}
	target, err := s.userDetail(*user, true)
	if err != nil {
		return err
	}
	if !actor.IsOrgAdmin &&
		(target.IsOrgAdmin || !canDelegate(actor, target.Permissions)) {
		return permissionDenied()
	}
	return nil
}

func (s *userService) roleDelegable(actor dto.UserResponse, role *model.Role) error {
	if actor.IsOrgAdmin {
		return nil
	}
	if role.RoleType == enums.RoleTypeOrgAdmin {
		return permissionDenied()
	}
	codes, err := s.RolePermissionCodes(role.ID)
	if err != nil {
		return err
	}
	if !canDelegate(actor, codes) {
		return permissionDenied()
	}
	return nil
}

func (s *userService) CreateUser(
	actorID string,
	input dto.CreateUserRequest,
) (result dto.UserResponse, err error) {
	err = s.govern(
		actorID,
		"user:create",
		0,
		func(scoped *userService, actor dto.UserResponse) error {
			var createErr error
			result, createErr = scoped.createUser(input)
			return createErr
		},
	)
	return result, s.userWriteError(err, "", input.Username, httpx.CodeConflict)
}

func (s *userService) UpdateUser(
	actorID, userID string,
	input dto.UpdateUserRequest,
) (result dto.UserResponse, err error) {
	err = s.govern(
		actorID,
		"user:update",
		userID,
		func(scoped *userService, actor dto.UserResponse) error {
			if err := scoped.targetUser(actor, userID); err != nil {
				return err
			}
			var updateErr error
			result, updateErr = scoped.updateUser(userID, input)
			return updateErr
		},
	)
	return result, s.userWriteError(err, userID, "", httpx.CodeConflict)
}

func (s *userService) SetUserStatus(actorID, userID string, status constant.UserStatus) error {
	return s.govern(
		actorID,
		"user:status_update",
		userID,
		func(scoped *userService, actor dto.UserResponse) error {
			if err := scoped.targetUser(actor, userID); err != nil {
				return err
			}
			return scoped.setUserStatus(actorID, userID, status)
		},
	)
}

func (s *userService) ResetPassword(actorID, userID string, password string) error {
	return s.govern(
		actorID,
		"user:password_reset",
		userID,
		func(scoped *userService, actor dto.UserResponse) error {
			if err := scoped.targetUser(actor, userID); err != nil {
				return err
			}
			return scoped.resetPassword(userID, password)
		},
	)
}

func (s *userService) CreateRole(
	actorID string,
	input dto.CreateRoleRequest,
) (result model.Role, err error) {
	err = s.govern(
		actorID,
		"role:create",
		0,
		func(scoped *userService, actor dto.UserResponse) error {
			var createErr error
			result, createErr = scoped.createRole(input)
			return createErr
		},
	)
	return
}

func (s *userService) UpdateRole(
	actorID string,
	roleID uint64,
	input dto.UpdateRoleRequest,
) (result model.Role, err error) {
	err = s.govern(
		actorID,
		constant.Permission_RoleUpdate.Code,
		roleID,
		func(scoped *userService, actor dto.UserResponse) error {
			q := scoped.query().Role
			role, err := q.Where(q.ID.Eq(roleID)).First()
			if err != nil {
				return err
			}
			if role.RoleType == enums.RoleTypeOrgAdmin {
				return httpx.NewError(httpx.CodeForbidden, "系统角色不可编辑")
			}
			name := strings.TrimSpace(input.Name)
			if name == "" || utf8.RuneCountInString(name) > 128 {
				return httpx.NewError(httpx.CodeInvalidParam, "角色名称须为 1 至 128 个字符")
			}
			if _, err := q.Where(q.ID.Eq(roleID)).UpdateSimple(q.Name.Value(name), q.Description.Value(strings.TrimSpace(input.Description))); err != nil {
				return err
			}
			updated, err := q.Where(q.ID.Eq(roleID)).First()
			if err == nil {
				result = *updated
			}
			return err
		},
	)
	return
}

// Older clients omit the snapshot. An empty array is an explicit empty selection.
func selectionChanged[T ~string | ~uint64](current, expected []T) bool {
	return expected != nil &&
		!slices.Equal(slices.Sorted(slices.Values(current)), slices.Sorted(slices.Values(expected)))
}

func (s *userService) UpdateRolePermissions(
	actorID string,
	roleID uint64,
	in dto.UpdateRolePermissionsRequest,
) error {
	codes := in.PermissionCodes
	if codes == nil {
		return fmt.Errorf("%w: permissionCodes array is required", ErrInvalidPermission)
	}
	for _, code := range codes {
		p, ok := constant.Permission(code)
		if !ok {
			return fmt.Errorf("%w: %s", ErrInvalidPermission, code)
		}
		for _, dep := range p.Dependencies {
			if !slices.Contains(codes, dep) {
				return fmt.Errorf("%w: %s requires %s", ErrInvalidPermission, code, dep)
			}
		}
	}
	return s.govern(
		actorID,
		"role:permission_assign",
		roleID,
		func(scoped *userService, actor dto.UserResponse) error {
			q := scoped.query()
			role, err := q.Role.Where(q.Role.ID.Eq(roleID)).First()
			if err != nil {
				return err
			}
			if role.RoleType == enums.RoleTypeOrgAdmin {
				return ErrAdminPermission
			}
			if !actor.IsOrgAdmin &&
				slices.Contains(actor.RoleIDs, role.ID) {
				return permissionDenied()
			}
			if err := scoped.roleDelegable(actor, role); err != nil {
				return err
			}
			if !canDelegate(actor, codes) {
				return permissionDenied()
			}
			before, err := scoped.RolePermissionCodes(roleID)
			if err != nil {
				return err
			}
			if selectionChanged(before, in.ExpectedPermissionCodes) {
				return httpx.NewError(httpx.CodeConflict, "角色权限已更新，请重新加载后再修改")
			}
			if err := scoped.updateRolePermissions(roleID, codes); err != nil {
				return err
			}
			slog.Info(
				"role permissions changed",
				"actorId",
				actorID,
				"roleId",
				roleID,
				"before",
				before,
				"after",
				codes,
			)
			return nil
		},
	)
}

func (s *userService) AssignRoles(actorID, userID string, in dto.AssignRolesRequest) error {
	ids := in.RoleIDs
	if ids == nil {
		return fmt.Errorf("%w: roleIds array is required", ErrInvalidRole)
	}
	return s.govern(
		actorID,
		"user:role_assign",
		userID,
		func(scoped *userService, actor dto.UserResponse) error {
			if !actor.IsOrgAdmin && actorID == userID {
				return permissionDenied()
			}
			if err := scoped.targetUser(actor, userID); err != nil {
				return err
			}
			q := scoped.query()
			ids = slices.Clone(ids)
			slices.Sort(ids)
			ids = slices.Compact(ids)
			var roles []*model.Role
			if len(ids) > 0 {
				var err error
				roles, err = q.Role.Where(q.Role.ID.In(ids...)).Find()
				if err != nil {
					return err
				}
				if len(roles) != len(ids) {
					return ErrInvalidRole
				}
			}
			for _, role := range roles {
				if err := scoped.roleDelegable(actor, role); err != nil {
					return err
				}
			}
			beforeUser, err := q.User.Where(q.User.ID.Eq(userID)).First()
			if err != nil {
				return err
			}
			before, err := scoped.userDetail(*beforeUser, false)
			if err != nil {
				return err
			}
			if selectionChanged(before.RoleIDs, in.ExpectedRoleIDs) {
				return httpx.NewError(httpx.CodeConflict, "用户角色已更新，请重新打开分配窗口")
			}
			if err := scoped.assignRoles(userID, roles); err != nil {
				return err
			}
			slog.Info(
				"user roles changed",
				"actorId",
				actorID,
				"userId",
				userID,
				"before",
				before.RoleIDs,
				"after",
				ids,
			)
			return nil
		},
	)
}

func (s *userService) SetRoleMember(actorID, userID string, roleID uint64, add bool) error {
	return s.govern(
		actorID,
		constant.Permission_UserRoleAssign.Code,
		userID,
		func(scoped *userService, actor dto.UserResponse) error {
			if !actor.IsOrgAdmin && actorID == userID {
				return permissionDenied()
			}
			if err := scoped.targetUser(actor, userID); err != nil {
				return err
			}
			role, err := scoped.GetRole(roleID)
			if err != nil {
				return err
			}
			if err := scoped.roleDelegable(actor, role); err != nil {
				return err
			}
			link := scoped.query().UserRole
			if add {
				return link.Clauses(clause.OnConflict{DoNothing: true}).
					Create(&model.UserRole{UserID: userID, RoleID: roleID})
			}
			if role.RoleType == enums.RoleTypeOrgAdmin {
				if err := scoped.ensureCanDisableUser(scoped.query(), userID); err != nil {
					return err
				}
			}
			_, err = link.Where(link.UserID.Eq(userID), link.RoleID.Eq(roleID)).Delete()
			return err
		},
	)
}

func (s *userService) RoleOptions(actorID string) ([]model.Role, error) {
	actor, err := s.actor(actorID, "user:role_assign")
	if err != nil {
		return nil, err
	}
	roles, err := s.ListRoles()
	if err != nil {
		return nil, err
	}
	result := []model.Role{}
	for _, role := range roles {
		if err := s.roleDelegable(actor, &role); err == nil {
			result = append(result, role)
		}
	}
	return result, nil
}

func CheckImportPermission(db *gorm.DB, user, permission string) error {
	q := repositories.Use(db).Organization
	org, err := q.Where(q.ID.Eq(tenant.ID(db))).First()
	if err != nil {
		return err
	}
	if !org.Enabled {
		return permissionDenied()
	}
	_, err = (&userService{database: db}).actor(user, permission)
	return err
}
