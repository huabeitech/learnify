package enums

type MailStatus string

const (
	MailStatusPending   MailStatus = "pending"
	MailStatusSending   MailStatus = "sending"
	MailStatusRetrying  MailStatus = "retrying"
	MailStatusFailed    MailStatus = "failed"
	MailStatusSent      MailStatus = "sent"
	MailStatusCancelled MailStatus = "cancelled"
)

var mailStatusLabelMap = map[MailStatus]string{
	MailStatusPending:   "等待发送",
	MailStatusSending:   "发送中",
	MailStatusRetrying:  "重试中",
	MailStatusFailed:    "发送失败",
	MailStatusSent:      "已发送",
	MailStatusCancelled: "已取消",
}

type MailType string

const (
	MailTypeActivation    MailType = "activation"
	MailTypeTrialApproved MailType = "trial_approved"
	MailTypeProActivated  MailType = "pro_activated"
	MailTypeTrialRejected MailType = "trial_rejected"
)

var mailTypeLabelMap = map[MailType]string{
	MailTypeActivation:    "账号激活",
	MailTypeTrialApproved: "试用申请已通过",
	MailTypeProActivated:  "专业版服务已开通",
	MailTypeTrialRejected: "试用申请未通过",
}

func (value MailType) Valid() bool {
	_, ok := mailTypeLabelMap[value]
	return ok
}

func (value MailStatus) Valid() bool {
	_, ok := mailStatusLabelMap[value]
	return ok
}
