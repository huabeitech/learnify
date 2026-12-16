package enums

type RoleType string

const (
	RoleTypeCustom   RoleType = "custom"
	RoleTypeOrgAdmin RoleType = "org_admin"
)

var roleTypeLabelMap = map[RoleType]string{
	RoleTypeCustom:   "自定义角色",
	RoleTypeOrgAdmin: "内置单位管理员",
}
