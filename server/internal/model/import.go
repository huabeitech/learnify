package model

import "time"

type ImportTask struct {
	ID                 uint64     `gorm:"primaryKey"`                                                      // 导入任务ID
	OrganizationID     uint64     `gorm:"not null;uniqueIndex:uk_import_request;index:idx_import_history"` // 所属组织ID
	CreatedBy          string     `gorm:"type:uuid;not null;uniqueIndex:uk_import_request"`                // 创建人ID
	RequestKey         string     `gorm:"type:uuid;not null;uniqueIndex:uk_import_request"`                // 请求幂等键
	RequestHash        string     // 请求内容哈希
	Kind               string     `gorm:"index:idx_import_history"` // 导入类型
	SchemaVersion      int        // 导入格式版本
	CommitMode         string     // 提交模式
	Options            string     `gorm:"type:jsonb"` // 导入选项
	SourceAttachmentID uint64     // 源文件附件ID
	SourceFileName     string     // 源文件名
	Status             string     `gorm:"index:idx_import_queue"` // 导入状态
	TotalCount         int        // 总条数
	SuccessCount       int        // 成功条数
	FailureCount       int        // 失败条数
	ErrorMessage       string     // 失败信息
	AttemptCount       int        // 已尝试次数
	NextRunAt          time.Time  `gorm:"index:idx_import_queue"` // 下次执行时间
	CreatedAt          time.Time  // 创建时间
	UpdatedAt          time.Time  // 更新时间
	ExpiresAt          *time.Time `gorm:"index"` // 过期时间
	FinishedAt         *time.Time // 执行结束时间
}

type ImportTaskItem struct {
	ID             uint64 // 导入明细ID
	OrganizationID uint64 `gorm:"not null;index"`                      // 所属组织ID
	TaskID         uint64 `gorm:"uniqueIndex:uk_import_item;not null"` // 导入任务ID
	ItemNo         int    `gorm:"uniqueIndex:uk_import_item;not null"` // 明细序号
	SourceRow      int    // 源文件行号
	Status         string // 导入状态
	ErrorMessage   string // 失败信息
}
