package services

import (
	"context"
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

var (
	ErrInvalidRole       = httpx.NewError(httpx.CodeInvalidParam, "invalid role ID")
	ErrInvalidPermission = httpx.NewError(httpx.CodeInvalidParam, "invalid permission code")
	ErrAdminPermission   = httpx.NewError(
		httpx.CodeInvalidParam,
		"admin role permissions cannot be modified",
	)
)

var RoleService = &roleService{}

type roleService struct{ accountScope }

func (s *roleService) WithContext(ctx context.Context) *roleService {
	return &roleService{accountScope{database: tenant.DB(s.db(), ctx)}}
}

func (s *roleService) Get(id uint64) (*model.Role, error) {
	q := s.query().Role
	return q.Where(q.ID.Eq(id)).First()
}

func (s *roleService) List() ([]model.Role, error) {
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

func (s *roleService) Create(
	actorID string,
	input dto.SaveRoleRequest,
) (result model.Role, err error) {
	err = govern(
		s.db(),
		actorID,
		constant.PermissionRoleCreate,
		0,
		func(scope accountScope, actor dto.UserResponse) error {
			scoped := &roleService{scope}
			var createErr error
			result, createErr = scoped.createRole(input)
			return createErr
		},
	)
	return
}

func (s *roleService) createRole(input dto.SaveRoleRequest) (model.Role, error) {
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

func (s *roleService) Update(
	actorID string,
	roleID uint64,
	input dto.SaveRoleRequest,
) (result model.Role, err error) {
	err = govern(
		s.db(),
		actorID,
		constant.PermissionRoleUpdate,
		roleID,
		func(scope accountScope, actor dto.UserResponse) error {
			scoped := &roleService{scope}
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

func (s *roleService) ListPermissions() ([]model.Permission, error) {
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

func (s *roleService) PermissionCodes(roleID uint64) ([]string, error) {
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

// Older clients omit the snapshot. An empty array is an explicit empty selection.
func selectionChanged[T ~string | ~uint64](current, expected []T) bool {
	return expected != nil &&
		!slices.Equal(slices.Sorted(slices.Values(current)), slices.Sorted(slices.Values(expected)))
}

func (s *roleService) UpdatePermissions(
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
	return govern(
		s.db(),
		actorID,
		constant.PermissionRolePermissionAssign,
		roleID,
		func(scope accountScope, actor dto.UserResponse) error {
			scoped := &roleService{scope}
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
			before, err := scoped.PermissionCodes(roleID)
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

func (s *roleService) updateRolePermissions(roleID uint64, permissionCodes []string) error {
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

func (s *roleService) Assign(actorID, userID string, in dto.AssignRolesRequest) error {
	ids := in.RoleIDs
	if ids == nil {
		return fmt.Errorf("%w: roleIds array is required", ErrInvalidRole)
	}
	return govern(
		s.db(),
		actorID,
		constant.PermissionUserRoleAssign,
		userID,
		func(scope accountScope, actor dto.UserResponse) error {
			scoped := &roleService{scope}
			if !actor.IsOrgAdmin && actorID == userID {
				return permissionDenied()
			}
			if err := checkTargetUser(scoped.db(), actor, userID); err != nil {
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
			before, err := userDetail(scoped.db(), *beforeUser, false)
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

func (s *roleService) assignRoles(userID string, roles []*model.Role) error {
	q := s.query()
	hasAdmin := false
	for _, role := range roles {
		if role.RoleType == enums.RoleTypeOrgAdmin {
			hasAdmin = true
			break
		}
	}
	if !hasAdmin {
		if err := ensureCanDisableUser(q, userID); err != nil {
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

func (s *roleService) SetMember(actorID, userID string, roleID uint64, add bool) error {
	return govern(
		s.db(),
		actorID,
		constant.PermissionUserRoleAssign,
		userID,
		func(scope accountScope, actor dto.UserResponse) error {
			scoped := &roleService{scope}
			if !actor.IsOrgAdmin && actorID == userID {
				return permissionDenied()
			}
			if err := checkTargetUser(scoped.db(), actor, userID); err != nil {
				return err
			}
			role, err := scoped.Get(roleID)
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
				if err := ensureCanDisableUser(scoped.query(), userID); err != nil {
					return err
				}
			}
			_, err = link.Where(link.UserID.Eq(userID), link.RoleID.Eq(roleID)).Delete()
			return err
		},
	)
}

func (s *roleService) Options(actorID string) ([]model.Role, error) {
	actor, err := authorizedActor(s.db(), actorID, constant.PermissionUserRoleAssign)
	if err != nil {
		return nil, err
	}
	roles, err := s.List()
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

func (s *roleService) roleDelegable(actor dto.UserResponse, role *model.Role) error {
	if actor.IsOrgAdmin {
		return nil
	}
	if role.RoleType == enums.RoleTypeOrgAdmin {
		return permissionDenied()
	}
	codes, err := s.PermissionCodes(role.ID)
	if err != nil {
		return err
	}
	if !canDelegate(actor, codes) {
		return permissionDenied()
	}
	return nil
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
