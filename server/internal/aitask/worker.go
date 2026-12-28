package aitask

import (
	"encoding/json"
	"slices"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
	"learnify/shared/agentapi"
)

const workerTimeout = 4 * agentapi.HeartbeatInterval

func availableWorkers(db *gorm.DB) repositories.IAIWorkerDo {
	w := repositories.Use(db).AIWorker
	return w.Where(w.Status.In(string(agentapi.WorkerReady), string(agentapi.WorkerDegraded)),
		w.HeartbeatAt.Gt(time.Now().Add(-workerTimeout)))
}

// Worker describes one process. Each claim gets an immutable snapshot.
type Worker struct {
	ID           string
	Registry     Registry
	Capabilities []string
}

func JSONList[T string | Key](items []T) string {
	if items == nil {
		return "[]"
	}
	b, _ := json.Marshal(items)
	return string(b)
}

func (w Worker) Report(db *gorm.DB, row model.AIWorker) error {
	row.ID = w.ID
	var keys []Key
	for key := range w.Registry {
		keys = append(keys, key)
	}
	row.Agents = JSONList(keys)
	row.Capabilities = JSONList(w.Capabilities)
	row.HeartbeatAt = time.Now()
	return repositories.Use(db).
		AIWorker.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, UpdateAll: true}).
		Create(&row)
}

// Workers indexes each process separately. Capabilities from different
// workers cannot be combined to satisfy one task.
type Workers []map[string]bool

// Availability is advisory. A busy worker can still accept queued work.
// Neither deadlines nor task ownership depend on worker heartbeats.
func Available(db *gorm.DB, key Key) (Workers, error) {
	q := repositories.Use(db).AIWorker
	rows, err := availableWorkers(db).
		Select(q.Agents, q.Capabilities).
		Find()
	if err != nil {
		return nil, err
	}
	var result Workers
	for _, r := range rows {
		var keys []Key
		var caps []string
		if json.Unmarshal([]byte(r.Agents), &keys) != nil || !slices.Contains(keys, key) ||
			json.Unmarshal([]byte(r.Capabilities), &caps) != nil {
			continue
		}
		set := make(map[string]bool, len(caps))
		for _, capability := range caps {
			set[capability] = true
		}
		result = append(result, set)
	}
	return result, nil
}

func (workers Workers) Supports(required ...string) bool {
	return slices.ContainsFunc(workers, func(caps map[string]bool) bool {
		for _, need := range required {
			if !caps[need] {
				return false
			}
		}
		return true
	})
}
