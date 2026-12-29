package enums

type CreditEntryType string

const (
	CreditEntryTypePlan       CreditEntryType = "plan"
	CreditEntryTypeGift       CreditEntryType = "gift"
	CreditEntryTypePurchase   CreditEntryType = "purchase"
	CreditEntryTypeAdjustment CreditEntryType = "adjustment"
	CreditEntryTypeUsage      CreditEntryType = "usage"
	CreditEntryTypeExpiry     CreditEntryType = "expiry"
)

var creditEntryTypeLabelMap = map[CreditEntryType]string{
	CreditEntryTypePlan:       "套餐积分发放",
	CreditEntryTypeGift:       "赠送积分",
	CreditEntryTypePurchase:   "线下增购",
	CreditEntryTypeAdjustment: "积分调整",
	CreditEntryTypeUsage:      "AI 消耗",
	CreditEntryTypeExpiry:     "到期或套餐变更",
}

type PlanEdition string

const (
	PlanEditionFree    PlanEdition = "free"
	PlanEditionTrial   PlanEdition = "trial"
	PlanEditionPro     PlanEdition = "pro"
	PlanEditionPrivate PlanEdition = "private"
	PlanEditionCustom  PlanEdition = "custom"
)

var planEditionLabelMap = map[PlanEdition]string{
	PlanEditionFree:    "免费版",
	PlanEditionTrial:   "专业版试用",
	PlanEditionPro:     "专业版",
	PlanEditionPrivate: "私有化部署版",
	PlanEditionCustom:  "自定义",
}

type CreditMode string

const (
	CreditModeOnce      CreditMode = "once"
	CreditModeMonthly   CreditMode = "monthly"
	CreditModeUnlimited CreditMode = "unlimited"
)

var creditModeLabelMap = map[CreditMode]string{
	CreditModeOnce:      "一次性",
	CreditModeMonthly:   "每个服务月",
	CreditModeUnlimited: "不限",
}

func (value CreditMode) Valid() bool {
	_, ok := creditModeLabelMap[value]
	return ok
}

func (value PlanEdition) Valid() bool {
	_, ok := planEditionLabelMap[value]
	return ok
}
