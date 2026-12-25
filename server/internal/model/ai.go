package model

import (
	"encoding/json"
	"time"

	"learnify/shared/agentapi"
)

// AITask owns scheduling, independently of the consuming business object.
type AITask struct {
	ID                   uint64       `gorm:"primaryKey"`                                                  // AI任务ID
	OrganizationID       uint64       `gorm:"not null;uniqueIndex:uk_ai_request;index:idx_ai_concurrency"` // 所属组织ID
	CreatedBy            string       `gorm:"type:uuid;not null;uniqueIndex:uk_ai_request"`                // 创建人ID
	Kind                 string       `gorm:"not null;uniqueIndex:uk_ai_request"`                          // 任务类型
	Version              int          // 任务版本
	RequiredCapabilities string       `gorm:"type:jsonb"`                         // 执行所需能力
	RequestKey           string       `gorm:"not null;uniqueIndex:uk_ai_request"` // 请求幂等键
	RequestHash          string       // 请求内容哈希
	BusinessType         string       `gorm:"index:idx_ai_business"`                       // 关联业务类型
	BusinessID           string       `gorm:"index:idx_ai_business"`                       // 关联业务记录ID
	Status               AITaskStatus `gorm:"index:idx_ai_queue;index:idx_ai_concurrency"` // 调度状态
	Attempt              int          // 当前尝试次数
	Deadline             time.Time    // 任务截止时间
	NextRunAt            time.Time    `gorm:"index:idx_ai_queue"`  // 下次调度时间
	Input                string       `gorm:"type:jsonb;not null"` // 任务输入
	Result               string       `gorm:"type:jsonb;not null"` // 执行结果
	ErrorCode            AIErrorCode  // 错误码
	CreatedAt            time.Time    // 创建时间
	UpdatedAt            time.Time    // 更新时间
}

func (t *AITask) TaskKey() agentapi.Key {
	return agentapi.Key{Kind: t.Kind, Version: t.Version}
}

// CapabilityList distinguishes a valid empty list from malformed or missing requirements.
func (t *AITask) CapabilityList() ([]string, bool) {
	var needs []string
	err := json.Unmarshal([]byte(t.RequiredCapabilities), &needs)
	return needs, err == nil && needs != nil
}

type AITaskRun struct {
	ID             uint64       `gorm:"primaryKey"`                   // 执行记录ID
	OrganizationID uint64       `gorm:"not null;index"`               // 所属组织ID
	TaskID         uint64       `gorm:"uniqueIndex:uk_ai_attempt"`    // AI任务ID
	WorkerID       string       `gorm:"type:uuid;default:null;index"` // 执行节点ID
	Attempt        int          `gorm:"uniqueIndex:uk_ai_attempt"`    // 执行轮次
	Status         AITaskStatus // 执行状态
	Model          string       // 使用的模型
	ClaimID        string       `gorm:"type:uuid;uniqueIndex"` // 领取标识
	LeaseToken     string       `gorm:"type:uuid;uniqueIndex"` // 租约令牌
	InputTokens    int          // 输入Token数
	OutputTokens   int          // 输出Token数
	ModelCalls     int          // 模型调用次数
	ToolCalls      int          // 工具调用次数
	StartedAt      time.Time    // 执行开始时间
	FinishedAt     *time.Time   // 执行结束时间
}

type AITaskEvent struct {
	ID             uint64      `gorm:"primaryKey"`          // 事件ID
	OrganizationID uint64      `gorm:"not null;index"`      // 所属组织ID
	TaskID         uint64      `gorm:"index:idx_ai_events"` // AI任务ID
	Attempt        int         // 执行轮次
	Kind           AIEventKind // 事件类型
	Name           string      // 事件名称
	CreatedAt      time.Time   // 创建时间
}

type AIWorkspace struct {
	ID             uint64            `gorm:"primaryKey"`           // 工作区ID
	OrganizationID uint64            `gorm:"not null;index"`       // 所属组织ID
	TaskID         uint64            `gorm:"not null;uniqueIndex"` // AI任务ID
	Status         AIWorkspaceStatus // 工作区状态
	Quota          int64             // 空间配额
	Used           int64             // 已用空间
	Reserved       int64             // 预留空间
	ExpiresAt      time.Time         // 过期时间
	CleanupAt      time.Time         `gorm:"index"` // 计划清理时间
	Failures       int               // 清理失败次数
	CreatedAt      time.Time         // 创建时间
	UpdatedAt      time.Time         // 更新时间
}

// WorkspaceID zero denotes a staged input awaiting business acceptance.
type AIWorkspaceFile struct {
	ID             uint64          `gorm:"primaryKey"`                      // 文件ID
	OrganizationID uint64          `gorm:"not null;index"`                  // 所属组织ID
	WorkspaceID    uint64          `gorm:"not null;uniqueIndex:uk_ai_path"` // 工作区ID，零表示待业务接收的暂存输入
	Path           string          `gorm:"not null;uniqueIndex:uk_ai_path"` // 工作区内路径
	Operation      string          // 文件操作标识
	Purpose        AIFilePurpose   // 文件用途
	Ownership      AIFileOwnership // 文件归属
	Status         AIFileStatus    `gorm:"index:idx_ai_pending"` // 文件状态
	Provider       string          // 存储服务
	ObjectKey      string          // 对象存储键
	Size           int64           // 文件大小（字节）
	Digest         string          // 文件摘要
	Origin         string          `gorm:"type:jsonb"` // 文件来源
	AttachmentID   uint64          // 关联附件ID
	CreatedAt      time.Time       // 创建时间
	UpdatedAt      time.Time       `gorm:"index:idx_ai_pending"` // 更新时间
}

type AIWorkspaceState struct {
	ID             uint64    `gorm:"primaryKey"`                       // 状态记录ID
	OrganizationID uint64    `gorm:"not null;index"`                   // 所属组织ID
	WorkspaceID    uint64    `gorm:"not null;uniqueIndex:uk_ai_state"` // 工作区ID
	Namespace      string    `gorm:"not null;uniqueIndex:uk_ai_state"` // 状态命名空间
	Key            string    `gorm:"not null;uniqueIndex:uk_ai_state"` // 状态键
	Revision       int       // 状态版本号
	Value          string    `gorm:"type:jsonb;not null"` // 状态内容
	UpdatedAt      time.Time // 更新时间
}

// QuestionAsset is the permanent ownership record after business publication.
type QuestionAsset struct {
	ID             string    `gorm:"primaryKey;type:uuid"` // 资源归属记录ID
	OrganizationID uint64    `gorm:"not null;index"`       // 所属组织ID
	PaperID        uint64    `gorm:"not null;index"`       // 试卷ID
	AttachmentID   uint64    `gorm:"not null;uniqueIndex"` // 试题资源附件ID
	CreatedAt      time.Time // 创建时间
}

// AIWorker describes an execution process, independent of any organization.
type AIWorker struct {
	ID           string                `gorm:"type:uuid;primaryKey"` // 执行节点ID
	Name         string                // 节点名称
	Version      string                // 节点版本
	Status       agentapi.WorkerStatus // 在线状态
	Capabilities string                `gorm:"type:jsonb;not null"` // 支持的能力
	Agents       string                `gorm:"type:jsonb;not null"` // 可用智能体
	Capacity     int                   // 并发容量
	RunningCount int                   // 正在执行的任务数
	StartedAt    time.Time             // 节点启动时间
	HeartbeatAt  time.Time             `gorm:"index"` // 最近心跳时间
	UpdatedAt    time.Time             // 更新时间
}

// AITaskOperation is a small receipt, scoped to one execution attempt.
type AITaskOperation struct {
	ID             uint64          `gorm:"primaryKey"`                                     // 操作记录ID
	OrganizationID uint64          `gorm:"not null;index"`                                 // 所属组织ID
	TaskID         uint64          `gorm:"not null;uniqueIndex:uk_ai_operation"`           // AI任务ID
	Attempt        int             `gorm:"not null;uniqueIndex:uk_ai_operation"`           // 执行轮次
	OperationID    string          `gorm:"type:uuid;not null;uniqueIndex:uk_ai_operation"` // 操作幂等标识
	Kind           AIOperationKind // 操作类型
	Digest         string          // 操作内容摘要
	Receipt        string          `gorm:"type:jsonb;not null"` // 操作回执
	CreatedAt      time.Time       // 创建时间
}
