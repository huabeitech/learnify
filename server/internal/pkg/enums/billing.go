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
