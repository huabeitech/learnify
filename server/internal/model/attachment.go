package model

import "time"

type Attachment struct {
	ID             uint64    `gorm:"primaryKey"`                                // 附件ID
	OrganizationID uint64    `gorm:"not null;index"`                            // 所属组织ID
	Name           string    `gorm:"not null"`                                  // 文件名
	Size           int64     `gorm:"not null"`                                  // 文件大小（字节）
	ContentType    string    `gorm:"not null"`                                  // 媒体类型
	StorageType    string    `gorm:"not null;uniqueIndex:uk_attachment_object"` // 存储类型
	ObjectKey      string    `gorm:"not null;uniqueIndex:uk_attachment_object"` // 对象存储键
	CreatedBy      string    `gorm:"not null;type:uuid"`                        // 创建人ID
	CreatedAt      time.Time `gorm:"not null"`                                  // 创建时间
	UpdatedBy      string    `gorm:"not null;type:uuid"`                        // 更新人ID
	UpdatedAt      time.Time `gorm:"not null"`                                  // 更新时间
}
