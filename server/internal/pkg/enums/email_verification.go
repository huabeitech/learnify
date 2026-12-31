package enums

type EmailVerificationPurpose string

const (
	EmailVerificationPurposeRegister    EmailVerificationPurpose = "register"
	EmailVerificationPurposeInvitation  EmailVerificationPurpose = "invitation"
	EmailVerificationPurposeChangeEmail EmailVerificationPurpose = "change_email"
)

var emailVerificationPurposeLabelMap = map[EmailVerificationPurpose]string{
	EmailVerificationPurposeRegister:    "组织注册",
	EmailVerificationPurposeInvitation:  "邀请入组",
	EmailVerificationPurposeChangeEmail: "邮箱换绑",
}
