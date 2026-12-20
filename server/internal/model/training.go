package model

import (
	"time"

	"gorm.io/gorm"

	"learnify/shared/question/answers"
	qkind "learnify/shared/question/enums"
)

type Department struct {
	ID             uint64    `gorm:"primaryKey"`                               // 部门ID
	OrganizationID uint64    `gorm:"not null;index;uniqueIndex:uk_department"` // 所属单位ID
	ParentID       uint64    `gorm:"not null;default:0"`                       // 上级部门ID
	Name           string    `gorm:"not null;uniqueIndex:uk_department"`       // 部门名称
	SortOrder      int32     `gorm:"not null;default:0"`                       // 排序值
	CreatedAt      time.Time `gorm:"not null"`                                 // 创建时间
	UpdatedAt      time.Time `gorm:"not null"`                                 // 更新时间
}

type Question struct {
	ID             string             `gorm:"type:uuid;primaryKey"`                // 试题ID
	OrganizationID uint64             `gorm:"not null;index"`                      // 所属单位ID
	CreatedBy      string             `gorm:"not null;type:uuid"`                  // 创建人ID
	Kind           qkind.QuestionKind `gorm:"not null"`                            // 题型
	AllowShuffle   bool               `gorm:"not null;default:false"`              // 是否允许打乱选项顺序
	Stem           string             `gorm:"type:jsonb;not null"`                 // 题干
	Explanation    string             `gorm:"type:jsonb;not null"`                 // 答案解析
	AnswerKey      answers.Key        `gorm:"serializer:json;type:jsonb;not null"` // 标准答案
	GradingNotes   string             `gorm:"type:jsonb;default:null"`             // 评分说明
	EditedBy       string             `gorm:"not null;type:uuid"`                  // 最后编辑人ID
	CreatedAt      time.Time          `gorm:"not null"`                            // 创建时间
	UpdatedAt      time.Time          `gorm:"not null"`                            // 更新时间
}

func (q *Question) BeforeCreate(_ *gorm.DB) error { return assignUUIDv7(&q.ID) }

type QuestionOption struct {
	ID             uint64    `gorm:"primaryKey"`                                              // 选项ID
	OrganizationID uint64    `gorm:"not null;index"`                                          // 所属单位ID
	QuestionID     string    `gorm:"type:uuid;not null;index;uniqueIndex:uk_question_option"` // 试题ID
	Position       int       `gorm:"not null;uniqueIndex:uk_question_option"`                 // 选项顺序
	Content        string    `gorm:"type:jsonb;not null"`                                     // 选项内容
	CreatedAt      time.Time `gorm:"not null"`                                                // 创建时间
	UpdatedAt      time.Time `gorm:"not null"`                                                // 更新时间
}

type PaperCategory struct {
	ID             uint64    `gorm:"primaryKey"`                                                                                   // 试卷分类ID
	OrganizationID uint64    `gorm:"not null;uniqueIndex:uk_paper_category_name"`                                                  // 所属单位ID
	Name           string    `gorm:"not null;uniqueIndex:uk_paper_category_name;check:paper_category_name_check,trim(name) <> ''"` // 分类名称
	CreatedAt      time.Time `gorm:"not null"`                                                                                     // 创建时间
	UpdatedAt      time.Time `gorm:"not null"`                                                                                     // 更新时间
}

type Paper struct {
	ID                 uint64    `gorm:"primaryKey"`                                  // 试卷ID
	OrganizationID     uint64    `gorm:"not null;index;index:idx_paper_org_category"` // 所属单位ID
	CategoryID         *uint64   `gorm:"index:idx_paper_org_category"`                // 试卷分类ID
	OwnerID            string    `gorm:"not null;index;type:uuid"`                    // 试卷所有者ID
	PublishedVersionID *uint64   `gorm:"index"`                                       // 已发布版本ID
	CreatedAt          time.Time `gorm:"not null"`                                    // 创建时间
	UpdatedAt          time.Time `gorm:"not null"`                                    // 更新时间
}

type PaperVersion struct {
	ID             uint64     `gorm:"primaryKey"`                                  // 试卷版本ID
	OrganizationID uint64     `gorm:"not null;index"`                              // 所属单位ID
	PaperID        uint64     `gorm:"not null;index;uniqueIndex:uk_paper_version"` // 试卷ID
	VersionNo      int        `gorm:"not null;uniqueIndex:uk_paper_version"`       // 版本号
	Title          string     `gorm:"not null"`                                    // 试卷标题
	EditedBy       string     `gorm:"not null;type:uuid"`                          // 编辑人ID
	PublishedAt    *time.Time // 发布时间
	CreatedAt      time.Time  `gorm:"not null"` // 创建时间
	UpdatedAt      time.Time  `gorm:"not null"` // 更新时间
}

type PaperItem struct {
	ID             uint64    `gorm:"primaryKey"`                               // 试卷题目ID
	OrganizationID uint64    `gorm:"not null;index"`                           // 所属单位ID
	PaperVersionID uint64    `gorm:"not null;index;uniqueIndex:uk_paper_item"` // 试卷版本ID
	QuestionID     string    `gorm:"type:uuid;not null;index"`                 // 试题ID
	Position       int       `gorm:"not null;uniqueIndex:uk_paper_item"`       // 题目顺序
	Points         int       `gorm:"not null"`                                 // 题目分值
	DefaultPoints  bool      `gorm:"not null;default:false"`                   // 是否使用默认分值
	CreatedAt      time.Time `gorm:"not null"`                                 // 创建时间
	UpdatedAt      time.Time `gorm:"not null"`                                 // 更新时间
}

type KnowledgePoint struct {
	ID             uint64    `gorm:"primaryKey"`                                                                                                                                                             // 知识点ID
	OrganizationID uint64    `gorm:"not null;uniqueIndex:uk_knowledge_point_root,where:parent_id IS NULL;uniqueIndex:uk_knowledge_point_child,where:parent_id IS NOT NULL;index:idx_knowledge_point_parent"` // 所属单位ID
	ParentID       *uint64   `gorm:"uniqueIndex:uk_knowledge_point_child;index:idx_knowledge_point_parent;check:knowledge_point_check,parent_id <> id"`                                                      // 上级知识点ID
	Name           string    `gorm:"not null;uniqueIndex:uk_knowledge_point_root;uniqueIndex:uk_knowledge_point_child;check:knowledge_point_name_check,trim(name) <> ''"`                                    // 知识点名称
	Description    string    `gorm:"not null;default:''"`                                                                                                                                                    // 知识点说明
	SortOrder      int32     `gorm:"not null;default:0"`                                                                                                                                                     // 排序值
	CreatedAt      time.Time `gorm:"not null"`                                                                                                                                                               // 创建时间
	CreatedBy      string    `gorm:"not null;type:uuid"`                                                                                                                                                     // 创建人ID
	UpdatedAt      time.Time `gorm:"not null"`                                                                                                                                                               // 更新时间
	UpdatedBy      string    `gorm:"not null;type:uuid"`                                                                                                                                                     // 更新人ID
}

type QuestionKnowledgePoint struct {
	OrganizationID   uint64    `gorm:"primaryKey;autoIncrement:false;index:idx_question_knowledge_point_lookup,priority:1"`           // 所属单位ID
	QuestionID       string    `gorm:"type:uuid;primaryKey;autoIncrement:false;index:idx_question_knowledge_point_lookup,priority:3"` // 试题ID
	KnowledgePointID uint64    `gorm:"primaryKey;autoIncrement:false;index:idx_question_knowledge_point_lookup,priority:2"`           // 知识点ID
	CreatedAt        time.Time `gorm:"not null"`                                                                                      // 创建时间
	CreatedBy        string    `gorm:"not null;type:uuid"`                                                                            // 创建人ID
	UpdatedAt        time.Time `gorm:"not null"`                                                                                      // 更新时间
	UpdatedBy        string    `gorm:"not null;type:uuid"`                                                                            // 更新人ID
}
