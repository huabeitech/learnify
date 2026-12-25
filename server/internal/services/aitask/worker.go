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

const HeartbeatInterval = agentapi.HeartbeatInterval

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

// Availability is advisory. A busy worker can still accept queued work.
// Neither deadlines nor task ownership depend on worker heartbeats.
func Available(db *gorm.DB, key Key) ([][]string, error) {
	if key != agentapi.DocumentConvert && key != agentapi.SkillRun && key != agentapi.SkillPython {
		return nil, nil
	}
	q := repositories.Use(db).AIWorker
	rows, err := q.Where(q.Status.In("ready", "degraded"), q.HeartbeatAt.Gt(time.Now().Add(-4*HeartbeatInterval))).
		Select(q.Agents, q.Capabilities).
		Find()
	if err != nil {
		return nil, err
	}
	var result [][]string
	for _, r := range rows {
		var keys []Key
		var caps []string
		if json.Unmarshal([]byte(r.Agents), &keys) == nil && slices.Contains(keys, key) &&
			json.Unmarshal([]byte(r.Capabilities), &caps) == nil {
			result = append(result, caps)
		}
	}
	return result, nil
}

func CanHandle(workers [][]string, required string) bool {
	var needs []string
	if json.Unmarshal([]byte(required), &needs) != nil || needs == nil {
		return false
	}
	for _, caps := range workers {
		if !slices.ContainsFunc(needs, func(c string) bool { return !slices.Contains(caps, c) }) {
			return true
		}
	}
	return false
}
