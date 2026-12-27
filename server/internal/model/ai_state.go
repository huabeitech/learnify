package model

// AITaskStatus is shared by a task and its execution attempts. Only an
// attempt can be interrupted while the parent task returns to the queue.
type AITaskStatus string

const (
	AIQueued      AITaskStatus = "queued"
	AIRunning     AITaskStatus = "running"
	AIWaiting     AITaskStatus = "waiting"
	AISucceeded   AITaskStatus = "succeeded"
	AIFailed      AITaskStatus = "failed"
	AICancelled   AITaskStatus = "cancelled"
	AIInterrupted AITaskStatus = "interrupted"
)

func (s AITaskStatus) Active() bool { return s == AIQueued || s == AIRunning }

type AIErrorCode string

const (
	AILimit      AIErrorCode = "limit"
	AIPermission AIErrorCode = "permission"
	AIQuota      AIErrorCode = "quota"
	AIExecution  AIErrorCode = "execution"
	AIExpired    AIErrorCode = "expired"
)

type AIOperationKind string

const (
	AICommit       AIOperationKind = "commit"
	AIFinish       AIOperationKind = "finish"
	AIReserveModel AIOperationKind = "reserve"
	AIReserveTool  AIOperationKind = "tool"
	AIReportUsage  AIOperationKind = "usage"
)

type AIEventKind string

const (
	AIStatusEvent AIEventKind = "status"
	AIToolEvent   AIEventKind = "tool"
)

type AIWorkspaceStatus string

const (
	WorkspaceActive   AIWorkspaceStatus = "active"
	WorkspaceRetained AIWorkspaceStatus = "retained"
	WorkspaceCleaning AIWorkspaceStatus = "cleaning"
	WorkspaceDeleted  AIWorkspaceStatus = "deleted"
)

type AIFileStatus string

const (
	FilePending  AIFileStatus = "pending"
	FileReady    AIFileStatus = "ready"
	FileDeleting AIFileStatus = "deleting"
)

type AIFileOwnership string

const (
	FileOwned      AIFileOwnership = "owned"
	FileReferenced AIFileOwnership = "referenced"
	FileAdopted    AIFileOwnership = "adopted"
)

type AIFilePurpose string

const (
	FileInput     AIFilePurpose = "input"
	FileAsset     AIFilePurpose = "asset"
	FileTemporary AIFilePurpose = "temporary"
	FileOutput    AIFilePurpose = "output"
)
