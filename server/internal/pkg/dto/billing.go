package dto

import (
	"time"

	"learnify/server/internal/entitlement"
	"learnify/server/internal/pkg/enums"
)

type PlanQuery struct {
	PageQuery
	Keyword string
	Status  string
	Options bool // 套餐选择器需要全部选项
}

type Plan struct {
	Start string `json:"start"`
	End   string `json:"end"`
	entitlement.Policy
	ID      uint64 `json:"id"`
	Version int64  `json:"version"`
}

type UpdateBillingRequest struct {
	Service   entitlement.Service `json:"service"`
	Version   int64               `json:"version"`
	Purchased bool                `json:"purchased"`
	Gift      int64               `json:"gift"`
	Until     string              `json:"until"`
	Reason    string              `json:"reason"`
	Request   string              `json:"request"`
}

type CreditEntry struct {
	ID        uint64                `json:"id"`
	Type      enums.CreditEntryType `json:"type"`
	TaskID    uint64                `json:"taskId"`
	Actor     string                `json:"actor,omitempty"`
	Reason    string                `json:"reason,omitempty"`
	Delta     int64                 `json:"delta"`
	Balance   int64                 `json:"balance"`
	CreatedAt time.Time             `json:"createdAt"`
}

type PendingUsage struct {
	WaitSeconds int64     `json:"waitSeconds"`
	ID          uint64    `json:"id"`
	TaskID      uint64    `json:"taskId"`
	Model       string    `json:"model"`
	CreatedAt   time.Time `json:"createdAt"`
}

type ReconcileTokensRequest struct {
	ID     uint64 `json:"id"`
	Input  int64  `json:"input"`
	Output int64  `json:"output"`
	Reason string `json:"reason"`
}

type CreditBatch struct {
	Source    string     `json:"source"`
	Available int64      `json:"available"`
	End       *time.Time `json:"end,omitempty"`
}
type ServiceInquiry struct {
	Trial   bool   `json:"trial"`
	Members int    `json:"members"`
	Contact string `json:"contact"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	Note    string `json:"note"`
}

type ServiceDecision struct {
	ID       uint64 `json:"id"`
	Accepted bool   `json:"accepted"`
	Feedback string `json:"feedback"`
}

type ServiceRequest struct {
	ServiceInquiry
	ServiceDecision
	CreatedAt  time.Time  `json:"createdAt"`
	ResolvedAt *time.Time `json:"resolvedAt"`
}

type FirstTraining struct {
	Published bool `json:"published"`
	Assigned  bool `json:"assigned"`
}

type BillingSummary struct {
	Cloud          bool                `json:"cloud"`
	TrialAvailable bool                `json:"trialAvailable"`
	Requests       []ServiceRequest    `json:"requests,omitempty"`
	FirstTraining  *FirstTraining      `json:"firstTraining,omitempty"`
	GraceEnd       string              `json:"graceEnd,omitempty"`
	Batches        []CreditBatch       `json:"batches"`
	Service        entitlement.Service `json:"service"`
	Version        int64               `json:"version"`
	Active         bool                `json:"active"`
	Members        int64               `json:"members"`
	Bytes          int64               `json:"bytes"`
	Next           *time.Time          `json:"next,omitempty"`
	Used           int64               `json:"used"`
	Held           int64               `json:"held"`
	Available      int64               `json:"available"`
	Usage          []TokenUsage        `json:"usage"`
	// 组织端不返回日志，平台端无记录时返回空数组。
	Logs []BillingLog `json:"logs,omitzero"`
}

type TokenUsage struct {
	CreditUnits int64     `json:"creditUnits"`
	InputRate   int64     `json:"inputRate,omitempty"`
	OutputRate  int64     `json:"outputRate,omitempty"`
	ID          uint64    `json:"id"`
	TaskID      uint64    `json:"taskId"`
	Feature     string    `json:"feature"`
	Actor       string    `json:"actor"`
	Model       string    `json:"model"`
	Input       int64     `json:"input"`
	Output      int64     `json:"output"`
	Settled     bool      `json:"settled"`
	CreatedAt   time.Time `json:"createdAt"`
}

type BillingLog struct {
	Actor     string    `json:"actor"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"createdAt"`
}

type TokenStatsQuery struct {
	PageQuery
	OrganizationID uint64
	Keyword        string
	Feature        string
}

type TokenStats struct {
	CreditUnits int64  `json:"creditUnits"`
	ID          uint64 `json:"id"`
	Name        string `json:"name"`
	Feature     string `json:"feature"`
	Calls       int64  `json:"calls"`
	Input       int64  `json:"input"`
	Output      int64  `json:"output"`
	Pending     int64  `json:"pending"`
}

type ModelRateRequest struct {
	Model      string `json:"model"`
	InputRate  int64  `json:"inputRate"`
	OutputRate int64  `json:"outputRate"`
	Create     bool   `json:"create"`
}

type ModelRate struct {
	Model      string    `json:"model"`
	InputRate  int64     `json:"inputRate"`
	OutputRate int64     `json:"outputRate"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type ServiceRequestQuery struct {
	PageQuery
	Keyword, Kind, Status, Start, End string
}

type PlatformServiceRequest struct {
	ServiceRequest
	OrganizationID   uint64 `json:"organizationId"`
	OrganizationName string `json:"organizationName"`
	Operator         string `json:"operator"`
}
