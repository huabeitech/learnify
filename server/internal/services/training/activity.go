package training

import (
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"

	"learnify/shared/agentapi"
)

type DisplayEvent struct {
	ID      uint64    `json:"id"`
	Attempt int       `json:"attempt"`
	At      time.Time `json:"at"`
	agentapi.Activity
}
type ActivityFeed struct {
	Interrupted bool           `json:"interrupted,omitempty"`
	More        bool           `json:"more"`
	Task        uint64         `json:"task"`
	Started     time.Time      `json:"started"`
	Status      string         `json:"status"`
	Cursor      uint64         `json:"cursor"`
	Events      []DisplayEvent `json:"events"`
}

// Resolve through the business object on every read, including reconnects.
// Never return raw audit records (tool names may be supplied by workers).
func (*trainingService) Activity(
	s *Scope,
	id uint64,
	questions bool,
	task, after uint64,
) (ActivityFeed, error) {
	var f ActivityFeed
	if questions {
		row, e := s.studioRow(id, false)
		if e != nil {
			return f, e
		}
		t := s.Q.QuestionGenerationTurn
		last, e := t.Select(t.TaskID).
			Where(t.GenerationID.Eq(row.ID), t.TaskID.IsNotNull()).
			Order(t.ID.Desc()).
			First()
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return f, nil
		}
		if e != nil {
			return f, e
		}
		if last.TaskID != nil {
			f.Task = *last.TaskID
		}
	} else {
		q := s.Q.Courseware
		row, e := q.Select(q.AITaskID).Where(q.ID.Eq(id), q.CreatedBy.Eq(s.User)).First()
		if e != nil {
			return f, e
		}
		f.Task = row.AITaskID
	}
	a := s.Q.AITask
	row, e := a.Select(a.Status, a.CreatedAt, a.NextRunAt).
		Where(a.ID.Eq(f.Task), a.CreatedBy.Eq(s.User)).
		First()
	if errors.Is(e, gorm.ErrRecordNotFound) {
		return ActivityFeed{}, nil
	}
	if e != nil {
		return f, e
	}
	f.Started = row.CreatedAt
	f.Status = string(row.Status)
	f.Interrupted = f.Status == "running" && !row.NextRunAt.After(time.Now())
	if f.Task == task {
		f.Cursor = after
	}
	ev := s.Q.AITaskEvent
	events, e := ev.Where(ev.TaskID.Eq(f.Task), ev.ID.Gt(f.Cursor)).Order(ev.ID).Limit(100).Find()
	if e != nil {
		return f, e
	}
	for _, v := range events {
		f.Cursor = v.ID
		var act agentapi.Activity
		switch v.Kind {
		case "activity":
			if json.Unmarshal([]byte(v.Name), &act) != nil || !act.Valid() {
				continue
			}
		case "model":
			act.Code = "model"
		case "tool":
			switch v.Name {
			case "list_files",
				"read_file",
				"write_file",
				"edit_file",
				"read_image",
				"generate_image",
				"browser_test":
				act.Code = "start_" + v.Name
			default:
				continue
			}
		case "status":
			act.Code = v.Name
		default:
			continue
		}
		f.Events = append(
			f.Events,
			DisplayEvent{ID: v.ID, At: v.CreatedAt, Attempt: v.Attempt, Activity: act},
		)
	}
	f.More = len(events) == 100
	return f, nil
}
