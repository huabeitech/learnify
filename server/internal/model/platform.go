package model

import "time"

// PlatformOperationLog 只记录平台操作对象和结果，不保存请求体。
type PlatformOperationLog struct {
	ID             uint64    `gorm:"primaryKey"         json:"id"`
	OperatorID     string    `gorm:"type:uuid;not null" json:"operatorId"`
	OperatorName   string    `gorm:"size:128;not null"  json:"operatorName"`
	OrganizationID uint64    `gorm:"index"              json:"organizationId"`
	Action         string    `gorm:"size:64;not null"   json:"action"`
	Target         string    `gorm:"size:128"           json:"target"`
	Success        bool      `                          json:"success"`
	ClientIP       string    `gorm:"size:64"            json:"clientIp"`
	CreatedAt      time.Time `                          json:"createdAt"`
}
