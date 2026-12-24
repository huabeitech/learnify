package model

import "time"

type QuestionGeneration struct {
	ID             uint64     `gorm:"primaryKey"`                                // 出题单ID
	OrganizationID uint64     `gorm:"not null;index:idx_qgen_history"`           // 所属组织ID
	CreatedBy      string     `gorm:"type:uuid;not null;index:idx_qgen_history"` // 创建人ID
	Title          string     // 试卷标题
	Sources        string     `gorm:"type:jsonb;not null"` // 资料文字快照
	CourseBased    bool       // 是否引用课程
	Status         string     // 生成状态
	ActiveTaskID   *uint64    `gorm:"uniqueIndex"` // 执行中的任务ID
	Revision       int        // 当前试卷版本
	PaperID        *uint64    // 入库生成的试卷ID
	PublishedAt    *time.Time // 确认入库时间
	ExpiresAt      time.Time  `gorm:"index:idx_qgen_expiry,where:cleaned_at IS NULL"` // 草稿过期时间
	CleanedAt      *time.Time // 草稿清理时间
	CreatedAt      time.Time  `gorm:"index:idx_qgen_history"` // 创建时间
	UpdatedAt      time.Time  // 更新时间
}

type QuestionGenerationItem struct {
	ID             uint64    `gorm:"primaryKey"`                                                // 明细ID
	OrganizationID uint64    `gorm:"not null;index"`                                            // 所属组织ID
	GenerationID   uint64    `gorm:"not null;uniqueIndex:uk_qgen_item;index:idx_qgen_position"` // 出题单ID
	ItemKey        string    `gorm:"type:uuid;not null;uniqueIndex:uk_qgen_item"`               // 题目稳定标识
	Position       int       `gorm:"index:idx_qgen_position"`                                   // 题序
	Content        string    `gorm:"type:jsonb;not null"`                                       // 试题、分值、采用状态和依据
	QuestionID     *string   `gorm:"type:uuid;uniqueIndex"`                                     // 正式试题ID
	CreatedAt      time.Time // 创建时间
	UpdatedAt      time.Time // 更新时间
}

type QuestionGenerationTurn struct {
	ID             uint64    `gorm:"primaryKey"`                           // 对话轮次ID
	OrganizationID uint64    `gorm:"not null;index"`                       // 所属组织ID
	GenerationID   uint64    `gorm:"not null;uniqueIndex:uk_qgen_version"` // 出题单ID
	TaskID         *uint64   `gorm:"uniqueIndex"`                          // AI任务ID
	Prompt         string    // 本轮要求
	Focus          string    // 引用的题目标识
	Files          string    // 参考资料名称
	Reply          string    // 对话回复
	Revision       *int      `gorm:"uniqueIndex:uk_qgen_version"` // 修改后版本，咨询不产生版本
	Snapshot       string    `gorm:"type:jsonb;not null"`         // 对应版本的试卷快照
	CreatedAt      time.Time // 创建时间
}
