package constant

import "slices"

type PermissionDefinition struct {
	Code         string
	Name         string
	Module       string
	ModuleName   string
	Description  string
	Dependencies []string
	Delegable    bool
}

const (
	RoleSuperAdminName                  = "超级管理员"
	RoleSuperAdminDescription           = "超级管理员角色，拥有所有权限，不可修改和删除"
	CredentialFailureInvalidCredentials = "invalid_credentials"
	CredentialFailureAccountDisabled    = "account_disabled"
)

type UserStatus int16

const (
	UserStatusEnabled           UserStatus = 1
	UserStatusDisabled          UserStatus = 2
	UserStatusPendingActivation UserStatus = 3
)

var (
	Permission_UserView = PermissionDefinition{
		Code:         "user:view",
		Name:         "查看用户",
		Module:       "user",
		ModuleName:   "用户管理",
		Description:  "查看用户",
		Dependencies: []string{},
		Delegable:    false,
	}
	Permission_UserCreate = PermissionDefinition{
		Code:         "user:create",
		Name:         "新增用户",
		Module:       "user",
		ModuleName:   "用户管理",
		Description:  "新增用户",
		Dependencies: []string{"user:view"},
		Delegable:    false,
	}
	Permission_UserUpdate = PermissionDefinition{
		Code:         "user:update",
		Name:         "编辑用户",
		Module:       "user",
		ModuleName:   "用户管理",
		Description:  "编辑用户",
		Dependencies: []string{"user:view"},
		Delegable:    false,
	}
	Permission_UserStatusUpdate = PermissionDefinition{
		Code:         "user:status_update",
		Name:         "启停用户",
		Module:       "user",
		ModuleName:   "用户管理",
		Description:  "启停用户",
		Dependencies: []string{"user:view"},
		Delegable:    false,
	}
	Permission_UserPasswordReset = PermissionDefinition{
		Code:         "user:password_reset",
		Name:         "重置用户密码",
		Module:       "user",
		ModuleName:   "用户管理",
		Description:  "重置用户密码",
		Dependencies: []string{"user:view"},
		Delegable:    false,
	}
	Permission_UserRoleAssign = PermissionDefinition{
		Code:         "user:role_assign",
		Name:         "分配用户角色",
		Module:       "user",
		ModuleName:   "用户管理",
		Description:  "分配用户角色",
		Dependencies: []string{"user:view"},
		Delegable:    false,
	}
	Permission_RoleView = PermissionDefinition{
		Code:         "role:view",
		Name:         "查看角色权限",
		Module:       "role",
		ModuleName:   "权限管理",
		Description:  "查看角色权限",
		Dependencies: []string{},
		Delegable:    false,
	}
	Permission_RoleCreate = PermissionDefinition{
		Code:         "role:create",
		Name:         "新增角色",
		Module:       "role",
		ModuleName:   "权限管理",
		Description:  "新增角色",
		Dependencies: []string{"role:view"},
		Delegable:    false,
	}
	Permission_RoleUpdate = PermissionDefinition{
		Code:         "role:update",
		Name:         "编辑角色",
		Module:       "role",
		ModuleName:   "权限管理",
		Description:  "修改角色名称和描述",
		Dependencies: []string{"role:view"},
		Delegable:    false,
	}
	Permission_RolePermissionAssign = PermissionDefinition{
		Code:         "role:permission_assign",
		Name:         "分配角色权限",
		Module:       "role",
		ModuleName:   "权限管理",
		Description:  "分配角色权限",
		Dependencies: []string{"role:view"},
		Delegable:    false,
	}
)

var builtinPermissions = []PermissionDefinition{
	{
		Code:        "certificate:manage",
		Name:        "证书管理",
		Module:      "certificate",
		ModuleName:  "证书管理",
		Description: "设计、配置、颁发、查验、导出及撤销本组织证书，查看相关成员与达标依据",
		Delegable:   true,
	},
	{
		Code:        "exam:manage",
		Name:        "管理考试",
		Module:      "exam",
		ModuleName:  "考试管理",
		Description: "创建、发布和启停本组织考试",
		Delegable:   true,
	},
	{
		Code:        "exam:results",
		Name:        "查看考试成绩",
		Module:      "exam",
		ModuleName:  "考试管理",
		Description: "查看本组织应考名单、成绩与答卷",
		Delegable:   true,
	},
	{
		Code:         "exam:integrity",
		Name:         "复核考试异常",
		Module:       "exam",
		ModuleName:   "考试管理",
		Description:  "核实本组织已交卷的异常记录并填写复核意见",
		Dependencies: []string{"exam:results"},
		Delegable:    true,
	},
	{
		Code:        "exam:grade",
		Name:        "阅卷评分",
		Module:      "exam",
		ModuleName:  "考试管理",
		Description: "查看并评阅本组织已交卷的答卷",
		Delegable:   true,
	},
	{
		Code:        "practice:manage",
		Name:        "管理练习",
		Module:      "practice",
		ModuleName:  "练习管理",
		Description: "选题、发布练习、配置参与范围及查看参与情况",
		Delegable:   true,
	},
	{
		Code:        "course:manage",
		Name:        "管理课程",
		Module:      "course",
		ModuleName:  "课程管理",
		Description: "编排和发布课程，管理课程上下架",
		Delegable:   true,
	},
	{
		Code:        "training:content",
		Name:        "维护题库与试卷",
		Module:      "training",
		ModuleName:  "题库管理",
		Description: "管理题库和试卷",
	},
	{
		Code:        "department:manage",
		Name:        "维护部门",
		Module:      "user",
		ModuleName:  "用户管理",
		Description: "维护本组织部门",
	},
	Permission_UserView,
	Permission_UserCreate,
	Permission_UserUpdate,
	Permission_UserStatusUpdate,
	Permission_UserPasswordReset,
	Permission_UserRoleAssign,
	Permission_RoleView,
	Permission_RoleCreate,
	Permission_RoleUpdate,
	Permission_RolePermissionAssign,
}

func BuiltinPermissions() []PermissionDefinition {
	result := append([]PermissionDefinition(nil), builtinPermissions...)
	for i := range result {
		result[i].Dependencies = append([]string{}, result[i].Dependencies...)
	}
	return result
}

func Permission(code string) (PermissionDefinition, bool) {
	for _, p := range builtinPermissions {
		if p.Code == code {
			return p, true
		}
	}
	return PermissionDefinition{}, false
}

func PermissionCodes() []string {
	result := make([]string, 0, len(builtinPermissions))
	for _, p := range builtinPermissions {
		result = append(result, p.Code)
	}
	return result
}

// HasPermission rejects unknown codes even for administrators and enforces dependencies.
func HasPermission(isOrgAdmin bool, codes []string, code string) bool {
	p, ok := Permission(code)
	if !ok {
		return false
	}
	if isOrgAdmin {
		return true
	}
	if !slices.Contains(codes, code) {
		return false
	}
	for _, dep := range p.Dependencies {
		if !HasPermission(isOrgAdmin, codes, dep) {
			return false
		}
	}
	return true
}

func EffectivePermissions(isOrgAdmin bool, codes []string) []string {
	result := []string{}
	for _, p := range builtinPermissions {
		if HasPermission(isOrgAdmin, codes, p.Code) {
			result = append(result, p.Code)
		}
	}
	return result
}
