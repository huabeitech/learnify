package model

import "time"

type Attachment struct {
	ID             uint64    `gorm:"primaryKey"`
	OrganizationID uint64    `gorm:"not null;index"`
	Name           string    `gorm:"not null"`
	Size           int64     `gorm:"not null"`
	ContentType    string    `gorm:"not null"`
	StorageType    string    `gorm:"not null;uniqueIndex:uk_attachment_object"`
	ObjectKey      string    `gorm:"not null;uniqueIndex:uk_attachment_object"`
	CreatedBy      string    `gorm:"not null;type:uuid"`
	CreatedAt      time.Time `gorm:"not null"`
	UpdatedBy      string    `gorm:"not null;type:uuid"`
	UpdatedAt      time.Time `gorm:"not null"`
}
