package model

import (
	"time"

	"gorm.io/gorm"

	"learnify/server/internal/pkg/enums"
	"learnify/shared/question/answers"
)

type Exam struct {
	ID              string     `gorm:"type:uuid;primaryKey"`                                        // 考试ID
	OrganizationID  uint64     `gorm:"not null;index:idx_exam_org_published;index:idx_exam_course"` // 所属组织ID
	CourseID        *uint64    `gorm:"index:idx_exam_course"`                                       // 所属课程ID，普通考试为空
	Title           string     `gorm:"not null"`                                                    // 考试标题
	Description     string     `gorm:"not null"`                                                    // 考试说明
	StartAt         *time.Time // 开考时间
	EndAt           *time.Time // 考试结束时间
	DurationSeconds *int       `gorm:"type:integer"`                    // 答题时长（秒）
	MaxAttempts     int        `gorm:"type:integer;not null;default:1"` // 最多考试次数，课程考核为 0 时不限次数
	PassScore       *int       `gorm:"type:integer"`                    // 及格分数
	TotalScore      *int       `gorm:"type:integer"`                    // 试卷总分
	PublishedAt     *time.Time `gorm:"index:idx_exam_org_published"`    // 发布时间
	PublishedBy     *string    `gorm:"type:uuid"`                       // 发布人ID
	AIGrading       bool       `gorm:"not null;default:false"`          // 是否启用AI阅卷
	GradingCalls    int        `gorm:"not null;default:0"`              // 累计AI阅卷调用次数
	Integrity       *string    `gorm:"type:jsonb"`                      // 防作弊配置
	Enabled         *bool      `gorm:"not null;default:true"`           // 是否启用，留空时使用数据库默认值
	CreatedBy       string     `gorm:"type:uuid;not null"`              // 创建人ID
	CreatedAt       time.Time  `gorm:"not null"`                        // 创建时间
	UpdatedBy       string     `gorm:"type:uuid;not null"`              // 更新人ID
	UpdatedAt       time.Time  `gorm:"not null"`                        // 更新时间
}

type ExamAudience struct {
	ID                 uint64                       `gorm:"primaryKey"`                                                                                                                                                                                                                                                                                                                       // 考试范围记录ID
	OrganizationID     uint64                       `gorm:"not null"`                                                                                                                                                                                                                                                                                                                         // 所属组织ID
	ExamID             string                       `gorm:"type:uuid;not null;index;uniqueIndex:uk_exam_audience_all,where:target_type = 'all';uniqueIndex:uk_exam_audience_user,where:target_type = 'user';uniqueIndex:uk_exam_audience_department,where:target_type = 'department'"`                                                                                                        // 考试ID
	TargetType         enums.ExamAudienceTargetType `gorm:"not null;check:ck_exam_audience_target,(target_type = 'all' AND user_id IS NULL AND department_id IS NULL AND NOT include_descendants) OR (target_type = 'user' AND user_id IS NOT NULL AND department_id IS NULL AND NOT include_descendants) OR (target_type = 'department' AND user_id IS NULL AND department_id IS NOT NULL)"` // 范围类型
	UserID             *string                      `gorm:"type:uuid;uniqueIndex:uk_exam_audience_user"`                                                                                                                                                                                                                                                                                      // 指定用户ID
	DepartmentID       *uint64                      `gorm:"uniqueIndex:uk_exam_audience_department"`                                                                                                                                                                                                                                                                                          // 指定部门ID
	IncludeDescendants bool                         `gorm:"not null"`                                                                                                                                                                                                                                                                                                                         // 是否包含下级部门
}

type ExamParticipant struct {
	ID               uint64  `gorm:"primaryKey"`                                                                                    // 参考人员记录ID
	OrganizationID   uint64  `gorm:"not null;index:idx_exam_participant_user,priority:1"`                                           // 所属组织ID
	ExamID           string  `gorm:"type:uuid;not null;uniqueIndex:uk_exam_participant;index:idx_exam_participant_user,priority:3"` // 考试ID
	UserID           string  `gorm:"type:uuid;not null;uniqueIndex:uk_exam_participant;index:idx_exam_participant_user,priority:2"` // 考生ID
	DisplayName      string  `gorm:"not null"`                                                                                      // 考生姓名快照
	DepartmentID     *uint64 // 部门ID
	DepartmentName   *string // 部门名称快照
	MatchedAudiences string  `gorm:"type:jsonb;not null"` // 命中的考试范围
}

type ExamRule struct {
	ID             uint64              `gorm:"primaryKey"`                                                                      // 组卷规则ID
	OrganizationID uint64              `gorm:"not null"`                                                                        // 所属组织ID
	ExamID         string              `gorm:"type:uuid;not null;uniqueIndex"`                                                  // 考试ID
	RuleType       *enums.ExamRuleType `gorm:"check:ck_exam_rule_type,rule_type = 'fixed_paper' OR rule_type = 'random_rules'"` // 规则类型
	Config         string              `gorm:"type:jsonb;not null;default:'{}'"`                                                // 组卷规则配置
	CreatedAt      time.Time           `gorm:"not null"`                                                                        // 创建时间
	UpdatedAt      time.Time           `gorm:"not null"`                                                                        // 更新时间
}

type ExamSourceQuestion struct {
	ID                uint64    `gorm:"primaryKey"`                                             // 题源记录ID
	OrganizationID    uint64    `gorm:"not null"`                                               // 所属组织ID
	ExamID            string    `gorm:"type:uuid;not null;uniqueIndex:uk_exam_source_question"` // 考试ID
	QuestionID        string    `gorm:"type:uuid;not null;uniqueIndex:uk_exam_source_question"` // 题库试题ID
	QuestionUpdatedAt time.Time `gorm:"not null"`                                               // 试题快照对应的更新时间
	KnowledgePoints   string    `gorm:"type:jsonb;not null"`                                    // 知识点快照
	QuestionContent   string    `gorm:"type:jsonb;not null"`                                    // 试题内容快照
	RuleMatches       string    `gorm:"type:jsonb;not null;default:'[]'"`                       // 命中的组卷规则
	PaperItemID       *uint64   // 原试卷题目ID
	PaperItemPosition *int      `gorm:"type:integer"` // 原试卷题序
	PaperItemPoints   *int      `gorm:"type:integer"` // 原试卷题目分值
}

type ExamPaper struct {
	ID             string    `gorm:"type:uuid;primaryKey"`  // 考生试卷ID
	OrganizationID uint64    `gorm:"not null"`              // 所属组织ID
	ExamID         string    `gorm:"type:uuid;not null"`    // 考试ID
	UserID         string    `gorm:"type:uuid;not null"`    // 考生ID
	GeneratedAt    time.Time `gorm:"not null"`              // 组卷时间
	QuestionCount  int       `gorm:"type:integer;not null"` // 题目数量
	TotalScore     int       `gorm:"type:integer;not null"` // 试卷总分
}

type ExamPaperItem struct {
	ID               uint64            `gorm:"primaryKey"`                                                                                       // 考生试卷题目ID
	OrganizationID   uint64            `gorm:"not null"`                                                                                         // 所属组织ID
	ExamPaperID      string            `gorm:"type:uuid;not null;uniqueIndex:uk_exam_paper_item_position;uniqueIndex:uk_exam_paper_item_source"` // 考生试卷ID
	SourceQuestionID uint64            `gorm:"not null;uniqueIndex:uk_exam_paper_item_source"`                                                   // 考试题源ID
	ExamRuleID       uint64            `gorm:"not null"`                                                                                         // 组卷规则ID
	RuleGroupID      *int              `gorm:"type:integer"`                                                                                     // 规则分组ID
	Position         int               `gorm:"type:integer;not null;uniqueIndex:uk_exam_paper_item_position"`                                    // 题目顺序
	Points           int               `gorm:"type:integer;not null"`                                                                            // 题目分值
	QuestionContent  string            `gorm:"type:jsonb;not null"`                                                                              // 试题内容快照
	Answer           *answers.Response `gorm:"serializer:json;type:jsonb"`                                                                       // 考生答案
	AnswerRevision   int               `gorm:"type:integer;not null;default:0"`                                                                  // 答案版本号
	AnswerSavedAt    *time.Time        // 最近保存答案的时间
	AwardedPoints    *int              `gorm:"type:integer"` // 实得分
	Correct          *bool             // 是否答对
	GradeSource      string            `gorm:"not null;default:''"` // 评分来源
	ReviewReason     string            `gorm:"not null;default:''"` // 复核原因
	ReviewComment    string            `gorm:"not null;default:''"` // 阅卷评语
}

type ExamAttempt struct {
	ID                 string                  `gorm:"type:uuid;primaryKey"`                                                                                                   // 考试记录ID
	OrganizationID     uint64                  `gorm:"not null"`                                                                                                               // 所属组织ID
	ExamID             string                  `gorm:"type:uuid;not null;uniqueIndex:uk_exam_attempt_no;uniqueIndex:uk_exam_attempt_in_progress,where:status = 'in_progress'"` // 考试ID
	UserID             string                  `gorm:"type:uuid;not null;uniqueIndex:uk_exam_attempt_no;uniqueIndex:uk_exam_attempt_in_progress,where:status = 'in_progress'"` // 考生ID
	ExamPaperID        string                  `gorm:"type:uuid;not null;uniqueIndex"`                                                                                         // 考生试卷ID
	CurrentPaperItemID *uint64                 // 当前作答的试卷题目ID
	AttemptNo          int                     `gorm:"type:integer;not null;uniqueIndex:uk_exam_attempt_no"`                                                     // 第几次考试
	Status             enums.ExamAttemptStatus `gorm:"not null;default:in_progress;check:ck_exam_attempt_status,status = 'in_progress' OR status = 'submitted'"` // 作答状态
	StartedAt          time.Time               `gorm:"not null"`                                                                                                 // 开始答题时间
	DeadlineAt         time.Time               `gorm:"not null;index:idx_exam_attempt_deadline,where:status = 'in_progress'"`                                    // 本次答题截止时间
	SubmittedAt        *time.Time              // 交卷时间
	SubmitType         *enums.ExamSubmitType   `gorm:"check:ck_exam_attempt_submit_method,submit_type = 'manual' OR submit_type = 'timeout' OR submit_type = 'forced'"` // 交卷方式
	Score              *int                    `gorm:"type:integer"`                                                                                                    // 考试得分
	Passed             *bool                   // 是否及格
	ReviewRevision     int                     `gorm:"type:integer;not null;default:0"` // 阅卷版本号
	ReviewedBy         *string                 `gorm:"type:uuid"`                       // 阅卷人ID
	ReviewedAt         *time.Time              // 阅卷时间
	GradingState       string                  `gorm:"not null;default:'';index:idx_exam_skill_grading,priority:1"` // 自动阅卷状态
	SkillGradingDueAt  *time.Time              `gorm:"index:idx_exam_skill_grading,priority:2"`                     // 下次阅卷调度时间
	WindowKey          string                  `gorm:"not null;default:''"`                                         // 作答窗口标识
	WindowVersion      int                     `gorm:"not null;default:0"`                                          // 作答窗口版本
	TraceCode          *string                 `gorm:"uniqueIndex"`                                                 // 追踪码
	LeaveCount         int                     `gorm:"not null;default:0"`                                          // 离开窗口次数
	LeaveMillis        int64                   `gorm:"not null;default:0"`                                          // 累计离开时长（毫秒）
	LongestMillis      int64                   `gorm:"not null;default:0"`                                          // 最长单次离开时长（毫秒）
	IntegrityStatus    string                  `gorm:"not null;default:''"`                                         // 防作弊处置状态
	IntegrityRevision  int                     `gorm:"not null;default:0"`                                          // 防作弊记录版本号
	EventsCleared      bool                    `gorm:"not null;default:false"`                                      // 是否已清理防作弊事件
}

func (e *Exam) BeforeCreate(_ *gorm.DB) error {
	if e.UpdatedBy == "" {
		e.UpdatedBy = e.CreatedBy
	}
	return assignUUIDv7(&e.ID)
}

func (p *ExamPaper) BeforeCreate(_ *gorm.DB) error   { return assignUUIDv7(&p.ID) }
func (a *ExamAttempt) BeforeCreate(_ *gorm.DB) error { return assignUUIDv7(&a.ID) }
