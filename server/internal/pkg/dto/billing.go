package dto

import (
	"time"

	"learnify/server/internal/entitlement"
)

type PlanQuery struct {
	PageQuery
	Keyword string
	Status  string
}

type Plan struct {
	entitlement.Policy
	ID      uint64 `json:"id"`
	Version int64  `json:"version"`
}

type UpdateBillingRequest struct {
	Service entitlement.Service `json:"service"`
	Version int64               `json:"version"`
	Gift    int64               `json:"gift"`
	Until   string              `json:"until"`
	Reason  string              `json:"reason"`
	Request string              `json:"request"`
}

type ReconcileTokensRequest struct {
	ID     uint64 `json:"id"`
	Input  int64  `json:"input"`
	Output int64  `json:"output"`
	Reason string `json:"reason"`
}

type BillingSummary struct {
	Service   entitlement.Service `json:"service"`
	Version   int64               `json:"version"`
	Active    bool                `json:"active"`
	Members   int64               `json:"members"`
	Bytes     int64               `json:"bytes"`
	Next      *time.Time          `json:"next,omitempty"`
	Used      int64               `json:"used"`
	Held      int64               `json:"held"`
	Available int64               `json:"available"`
	Usage     []TokenUsage        `json:"usage"`
	// 组织端不返回日志，平台端无记录时返回空数组。
	Logs []BillingLog `json:"logs,omitzero"`
}

// 用量记录和权益日志沿用已有的下划线字段名，兼容已发布的管理端。
type TokenUsage struct {
	ID        uint64    `json:"id"`
	TaskID    uint64    `json:"task_id"`
	Feature   string    `json:"feature"`
	Actor     string    `json:"actor"`
	Model     string    `json:"model"`
	Input     int64     `json:"input"`
	Output    int64     `json:"output"`
	Settled   bool      `json:"settled"`
	CreatedAt time.Time `json:"created_at"`
}

type BillingLog struct {
	Actor     string    `json:"actor"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}

type TokenStatsQuery struct {
	PageQuery
	Keyword string
	Feature string
}

type TokenStats struct {
	ID      uint64 `json:"id"`
	Name    string `json:"name"`
	Feature string `json:"feature"`
	Calls   int64  `json:"calls"`
	Input   int64  `json:"input"`
	Output  int64  `json:"output"`
	Pending int64  `json:"pending"`
}
