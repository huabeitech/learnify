package model

import (
	"time"

	"gorm.io/gorm"

	"learnify/shared/question/answers"
	qkind "learnify/shared/question/enums"
)

type Department struct {
	ID             uint64    `gorm:"primaryKey"`
	OrganizationID uint64    `gorm:"not null;index;uniqueIndex:uk_department"`
	Name           string    `gorm:"not null;uniqueIndex:uk_department"`
	ParentID       uint64    `gorm:"not null;default:0"`
	SortOrder      int32     `gorm:"not null;default:0"`
	CreatedAt      time.Time `gorm:"not null"`
	UpdatedAt      time.Time `gorm:"not null"`
}

type Question struct {
	AllowShuffle   bool               `gorm:"not null;default:false"`
	ID             string             `gorm:"type:uuid;primaryKey"`
	OrganizationID uint64             `gorm:"not null;index"`
	CreatedBy      string             `gorm:"not null;type:uuid"`
	Kind           qkind.QuestionKind `gorm:"not null"`
	Stem           string             `gorm:"type:jsonb;not null"`
	Explanation    string             `gorm:"type:jsonb;not null"`
	AnswerKey      answers.Key        `gorm:"serializer:json;type:jsonb;not null"`
	GradingNotes   string             `gorm:"type:jsonb;default:null"`
	EditedBy       string             `gorm:"not null;type:uuid"`
	CreatedAt      time.Time          `gorm:"not null"`
	UpdatedAt      time.Time          `gorm:"not null"`
}

func (q *Question) BeforeCreate(_ *gorm.DB) error { return assignUUIDv7(&q.ID) }

type QuestionOption struct {
	ID             uint64    `gorm:"primaryKey"`
	OrganizationID uint64    `gorm:"not null;index"`
	QuestionID     string    `gorm:"type:uuid;not null;index;uniqueIndex:uk_question_option"`
	Position       int       `gorm:"not null;uniqueIndex:uk_question_option"`
	Content        string    `gorm:"type:jsonb;not null"`
	CreatedAt      time.Time `gorm:"not null"`
	UpdatedAt      time.Time `gorm:"not null"`
}

type PaperCategory struct {
	ID             uint64    `gorm:"primaryKey"`
	OrganizationID uint64    `gorm:"not null;uniqueIndex:uk_paper_category_name"`
	Name           string    `gorm:"not null;uniqueIndex:uk_paper_category_name;check:paper_category_name_check,trim(name) <> ''"`
	CreatedAt      time.Time `gorm:"not null"`
	UpdatedAt      time.Time `gorm:"not null"`
}

type Paper struct {
	ID                 uint64    `gorm:"primaryKey"`
	OrganizationID     uint64    `gorm:"not null;index;index:idx_paper_org_category"`
	CategoryID         *uint64   `gorm:"index:idx_paper_org_category"`
	OwnerID            string    `gorm:"not null;index;type:uuid"`
	PublishedVersionID *uint64   `gorm:"index"`
	CreatedAt          time.Time `gorm:"not null"`
	UpdatedAt          time.Time `gorm:"not null"`
}

type PaperVersion struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	PaperID        uint64 `gorm:"not null;index;uniqueIndex:uk_paper_version"`
	VersionNo      int    `gorm:"not null;uniqueIndex:uk_paper_version"`
	Title          string `gorm:"not null"`
	EditedBy       string `gorm:"not null;type:uuid"`
	PublishedAt    *time.Time
	CreatedAt      time.Time `gorm:"not null"`
	UpdatedAt      time.Time `gorm:"not null"`
}

type PaperItem struct {
	ID             uint64    `gorm:"primaryKey"`
	OrganizationID uint64    `gorm:"not null;index"`
	PaperVersionID uint64    `gorm:"not null;index;uniqueIndex:uk_paper_item"`
	QuestionID     string    `gorm:"type:uuid;not null;index"`
	Position       int       `gorm:"not null;uniqueIndex:uk_paper_item"`
	Points         int       `gorm:"not null"`
	DefaultPoints  bool      `gorm:"not null;default:false"`
	CreatedAt      time.Time `gorm:"not null"`
	UpdatedAt      time.Time `gorm:"not null"`
}

type KnowledgePoint struct {
	ID             uint64    `gorm:"primaryKey"`
	OrganizationID uint64    `gorm:"not null;uniqueIndex:uk_knowledge_point_root,where:parent_id IS NULL;uniqueIndex:uk_knowledge_point_child,where:parent_id IS NOT NULL;index:idx_knowledge_point_parent"`
	ParentID       *uint64   `gorm:"uniqueIndex:uk_knowledge_point_child;index:idx_knowledge_point_parent;check:knowledge_point_check,parent_id <> id"`
	Name           string    `gorm:"not null;uniqueIndex:uk_knowledge_point_root;uniqueIndex:uk_knowledge_point_child;check:knowledge_point_name_check,trim(name) <> ''"`
	Description    string    `gorm:"not null;default:''"`
	SortOrder      int32     `gorm:"not null;default:0"`
	CreatedAt      time.Time `gorm:"not null"`
	CreatedBy      string    `gorm:"not null;type:uuid"`
	UpdatedAt      time.Time `gorm:"not null"`
	UpdatedBy      string    `gorm:"not null;type:uuid"`
}

type QuestionKnowledgePoint struct {
	OrganizationID   uint64    `gorm:"primaryKey;autoIncrement:false;index:idx_question_knowledge_point_lookup,priority:1"`
	QuestionID       string    `gorm:"type:uuid;primaryKey;autoIncrement:false;index:idx_question_knowledge_point_lookup,priority:3"`
	KnowledgePointID uint64    `gorm:"primaryKey;autoIncrement:false;index:idx_question_knowledge_point_lookup,priority:2"`
	CreatedAt        time.Time `gorm:"not null"`
	CreatedBy        string    `gorm:"not null;type:uuid"`
	UpdatedAt        time.Time `gorm:"not null"`
	UpdatedBy        string    `gorm:"not null;type:uuid"`
}
