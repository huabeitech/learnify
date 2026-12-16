package enums

// UserType distinguishes tenant users from platform administrators.
type UserType string

const (
	UserTypeUser  UserType = "user"
	UserTypeAdmin UserType = "admin"
)

var UserTypeValues = []UserType{UserTypeUser, UserTypeAdmin}

var userTypeLabelMap = map[UserType]string{
	UserTypeUser:  "普通用户",
	UserTypeAdmin: "平台管理员",
}

func GetUserTypeLabel(value UserType) string { return userTypeLabelMap[value] }

func IsValidUserType(value string) bool {
	for _, item := range UserTypeValues {
		if string(item) == value {
			return true
		}
	}
	return false
}
