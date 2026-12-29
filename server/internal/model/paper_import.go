package model

import (
	"learnify/server/internal/pkg/enums"
	"time"
)

// PaperImport owns the review and publication lifecycle. AITask owns execution.
type PaperImport struct {
	ID                  uint64                  `gorm:"primaryKey"`                                        // 试卷导入ID
	OrganizationID      uint64                  `gorm:"not null;index:idx_paper_import_history"`           // 所属组织ID
	CreatedBy           string                  `gorm:"type:uuid;not null;index:idx_paper_import_history"` // 创建人ID
	AITaskID            uint64                  `gorm:"not null;uniqueIndex"`                              // AI任务ID
	Status              enums.PaperImportStatus `gorm:"not null"`                                          // 导入状态
	Activity            string                  // 当前处理步骤
	ProgressEvents      string                  `gorm:"type:jsonb;not null;default:'[]'"` // 进度事件列表
	PagesRead           int                     // 已读取页数
	TotalPages          int                     // 总页数
	CanIgnoreUnreadable bool                    // 是否允许跳过无法读取的内容
	ErrorMessage        string                  // 错误信息
	Title               string                  // 试卷标题
	ItemCount           int                     // 题目数量
	MatchedCount        int                     // 已匹配答案的题目数
	PendingCount        int                     // 待校对题数
	TotalPoints         float64                 // 试卷总分
	Revision            int                     // 草稿版本号
	PaperID             uint64                  // 导入生成的试卷ID
	Sources             string                  `gorm:"type:jsonb;not null"`                                    // 导入来源信息
	Draft               string                  `gorm:"type:jsonb;not null"`                                    // 试卷草稿
	ExpiresAt           time.Time               `gorm:"index:idx_paper_import_expiry,where:cleaned_at IS NULL"` // 过期时间
	CleanedAt           *time.Time              // 清理完成时间
	CreatedAt           time.Time               // 创建时间
	UpdatedAt           time.Time               // 更新时间
}

// PaperImportItem has a stable key while its position and question are edited.
type PaperImportItem struct {
	ID             uint64 `gorm:"primaryKey"`                                                             // 导入题目ID
	OrganizationID uint64 `gorm:"not null;index"`                                                         // 所属组织ID
	ImportID       uint64 `gorm:"not null;uniqueIndex:uk_paper_import_item;index:idx_paper_import_order"` // 试卷导入ID
	ItemKey        string `gorm:"type:uuid;not null;uniqueIndex:uk_paper_import_item"`                    // 编辑和排序时保持不变的题目标识
	Position       int    `gorm:"not null;index:idx_paper_import_order"`                                  // 题目顺序
	Content        string `gorm:"type:jsonb;not null"`                                                    // 题目草稿内容
	NeedsReview    bool   `gorm:"not null"`                                                               // 是否需要校对
}

// PaperImportSource belongs to one task. Position determines the initial reading order.
type PaperImportSource struct {
	ID             uint64 `gorm:"primaryKey"`                                     // 来源记录ID
	OrganizationID uint64 `gorm:"not null;index"`                                 // 所属组织ID
	ImportID       uint64 `gorm:"not null;uniqueIndex:uk_import_source_position"` // 试卷导入ID
	Position       int    `gorm:"not null;uniqueIndex:uk_import_source_position"` // 初始读取顺序
	FileID         uint64 // 工作区文件ID
	Name           string // 源文件名
	ContentHash    string // 文件内容哈希
}
