package agentapi

// WorkerStatus is reported by the Worker. Only ready and degraded workers can claim tasks.
type WorkerStatus string

const (
	WorkerStarting WorkerStatus = "starting"
	WorkerReady    WorkerStatus = "ready"
	WorkerDegraded WorkerStatus = "degraded"
	WorkerDraining WorkerStatus = "draining"
	WorkerStopped  WorkerStatus = "stopped"
)

func (s WorkerStatus) Valid() bool {
	switch s {
	case WorkerStarting, WorkerReady, WorkerDegraded, WorkerDraining, WorkerStopped:
		return true
	}
	return false
}

// FinishStatus describes the disposition of one lease. Release returns work to the queue.
type FinishStatus string

const (
	FinishSucceeded FinishStatus = "succeeded"
	FinishFailed    FinishStatus = "failed"
	FinishRelease   FinishStatus = "release"
)
