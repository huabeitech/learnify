// Package agentapi defines the private HTTP contract. No persistence types cross this boundary.
package agentapi

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	Prefix            = "/internal/v2"
	HeartbeatInterval = 15 * time.Second
	LeaseDuration     = 180 * time.Second
	WorkerHeader      = "X-Worker-ID"
	LeaseHeader       = "X-Task-Lease"
	OperationHeader   = "Idempotency-Key"
	OriginHeader      = "X-Asset-Origin"
	MaxWorkerCapacity = 1024
	MaxInput          = 10 << 20
	MaxAsset          = 12 << 20
	MaxCheckpoint     = 4 << 20
	MaxCommit         = 32 << 20
)

type Key struct {
	Kind    string `json:"kind"`
	Version int    `json:"version"`
}

type Worker struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Version      string       `json:"version"`
	Status       WorkerStatus `json:"status"`
	Agents       []Key        `json:"agents"`
	Capabilities []string     `json:"capabilities"`
	Capacity     int          `json:"capacity"`
	RunningCount int          `json:"runningCount"`
	StartedAt    time.Time    `json:"startedAt"`
}

type Limits struct {
	MaxPages int `json:"maxPages"`
}

type Task struct {
	Key
	ID         uint64          `json:"taskId"`
	Attempt    int             `json:"attempt"`
	LeaseToken string          `json:"leaseToken"`
	Deadline   time.Time       `json:"deadline"`
	Limits     Limits          `json:"limits"`
	Input      json.RawMessage `json:"input"`
}

type Checkpoint struct {
	Revision int             `json:"revision"`
	State    json.RawMessage `json:"state,omitempty"`
}

type Commit struct {
	ExpectedRevision int             `json:"expectedRevision"`
	Payload          json.RawMessage `json:"payload,omitempty"`
	Checkpoint       json.RawMessage `json:"checkpoint,omitempty"`
}

type Finish struct {
	Status  FinishStatus `json:"status"`
	Message string       `json:"message,omitempty"`
}

type Reserve struct {
	OutputLimit int64  `json:"outputLimit,omitempty"`
	Budget      int64  `json:"budget,omitempty"`
	Model       string `json:"model,omitempty"`
	Tool        string `json:"tool,omitempty"`
}

type Usage struct {
	Reservation string `json:"reservation"`
	Input       int    `json:"input"`
	Output      int    `json:"output"`
}

type Receipt struct {
	OutputLimit int64  `json:"outputLimit,omitempty"`
	Revision    int    `json:"revision,omitempty"`
	Asset       string `json:"asset,omitempty"`
}

// One usage report per model reservation, including retries after a lost reply.
func ReportID(reservation string) string {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("usage/"+reservation)).String()
}

// DocumentConvert is a deterministic Office conversion, independent of model access.
var DocumentConvert = Key{Kind: "document.convert", Version: 1}

const MaxPreview = 32 << 20
