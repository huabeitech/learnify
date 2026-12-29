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
	MailTypeActivation MailType = "activation"
)

var mailTypeLabelMap = map[MailType]string{
	MailTypeActivation: "账号激活",
}

func (value MailStatus) Valid() bool {
	_, ok := mailStatusLabelMap[value]
	return ok
}
