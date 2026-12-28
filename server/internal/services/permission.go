package services

import (
	"log/slog"

	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// accountScope 仅绑定当前操作的数据库会话，事务内的权限校验与写入共用该会话。
type accountScope struct{ database *gorm.DB }

func (s *accountScope) db() *gorm.DB {
	if s.database != nil {
		return s.database
	}
	return sqls.DB()
}

func (s *accountScope) query() *repositories.Query { return repositories.Use(s.db()) }

func permissionDenied() error {
	return httpx.NewError(httpx.CodeForbidden, "没有操作权限或目标超出可委派范围")
}

func (s *accountScope) actor(id string, permission string) (dto.UserResponse, error) {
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
func (s *accountScope) govern(
	actorID string,
	permission string,
	targetID any,
	action func(accountScope, dto.UserResponse) error,
) error {
	err := s.db().Transaction(func(tx *gorm.DB) error {
		scoped := accountScope{database: tx}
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

func (s *accountScope) targetUser(actor dto.UserResponse, id string) error {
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

func (s *accountScope) ensureCanDisableUser(q *repositories.Query, userID string) error {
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

func CheckImportPermission(db *gorm.DB, user, permission string) error {
	q := repositories.Use(db).Organization
	org, err := q.Where(q.ID.Eq(tenant.ID(db))).First()
	if err != nil {
		return err
	}
	if !org.Enabled {
		return permissionDenied()
	}
	_, err = (&accountScope{database: db}).actor(user, permission)
	return err
}
