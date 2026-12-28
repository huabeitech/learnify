package services

import (
	"encoding/json"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
)

func examIntegrity(exam *model.Exam) (*dto.ExamIntegrity, error) {
	if exam.Integrity == nil {
		return nil, nil
	}
	var p dto.ExamIntegrity
	err := json.Unmarshal([]byte(*exam.Integrity), &p)
	return &p, err
}

func validateIntegrity(p dto.ExamIntegrity, kind *enums.ExamRuleType) error {
	if p.ShuffleQuestions && (kind == nil || *kind != enums.ExamRuleTypeFixedPaper) {
		return invalid("仅指定试卷可开启题目乱序")
	}
	if r := p.Switching; r != nil {
		if r.Seconds < 1 || r.Seconds > 300 || r.Limit < 1 || r.Limit > 20 {
			return invalid("切屏时长须为 1–300 秒，触发次数须为 1–20 次")
		}
		if r.Action != "warn" && r.Action != "force" {
			return invalid("请选择切屏处理方式")
		}
	}
	return nil
}

func examWatermark(name, code string) string {
	r := []rune(name)
	if len(r) == 0 {
		return code
	}
	label := string(r[0]) + "*"
	if len(r) > 2 {
		label += string(r[len(r)-1])
	}
	return label + " · " + code
}

// Window changes, answer writes and all submission paths serialize on the attempt.
func (*examAttemptService) SyncWindow(
	s *Scope,
	id, attemptID string,
	in dto.ExamWindowRequest,
) (dto.ExamWindowState, error) {
	var out dto.ExamWindowState
	if _, err := httpx.ParseUUID(s.ExamWindow); err != nil {
		return out, err
	}
	switch in.Action {
	case "open", "takeover", "check", "hide", "return":
	default:
		return out, invalid("无效的窗口操作")
	}
	err := s.Tx(func(tx *Scope) error {
		e, a := tx.Q.Exam, tx.Q.ExamAttempt
		exam, err := ExamAttemptService.learnerExams(tx).Where(e.ID.Eq(id)).First()
		if err != nil {
			return err
		}
		policy, err := examIntegrity(exam)
		if err != nil {
			return err
		}
		if policy == nil {
			return invalid("本场未启用作答窗口管理")
		}
		row, err := ExamAttemptService.lockLearnerAttempt(tx, id, attemptID)
		if err != nil {
			return err
		}
		now := time.Now()
		if err = ExamAttemptService.settleExpiredExam(tx, exam, row, now); err != nil {
			return err
		}
		out = dto.ExamWindowState{
			State:   "active",
			Version: row.WindowVersion,
			Count:   row.LeaveCount,
		}
		if row.Status == enums.ExamAttemptStatusSubmitted {
			out.State = "submitted"
			// Late returns may complete the audit trail but never alter a settled result.
			if in.Action != "return" || row.WindowKey != s.ExamWindow || row.EventsCleared {
				return nil
			}
		}
		if row.WindowKey != s.ExamWindow {
			if in.Action == "open" && row.WindowKey != "" {
				out.State = "occupied"
				return nil
			}
			if in.Action == "takeover" && row.WindowKey != "" && in.Version == row.WindowVersion {
				if err := tx.Q.ExamEvent.Create(&model.ExamEvent{AttemptID: row.ID, Kind: "takeover", At: now, WindowVersion: row.WindowVersion + 1}); err != nil {
					return err
				}
			} else if in.Action != "open" || row.WindowKey != "" {
				out.State = "revoked"
				return nil
			}
			out.Version++
			_, err = a.Where(a.ID.Eq(row.ID)).
				UpdateSimple(a.WindowKey.Value(s.ExamWindow), a.WindowVersion.Value(out.Version))
			return err
		}
		if in.Action == "hide" || in.Action == "return" {
			if policy.Switching == nil {
				return invalid("未开启切屏检测")
			}
			if err := ExamAttemptService.recordAbsence(tx, exam, row, *policy.Switching, in, now); err != nil {
				return err
			}
			out.Count = row.LeaveCount
			if row.Status == enums.ExamAttemptStatusSubmitted {
				out.State = "submitted"
			}
		}
		return nil
	})
	return out, err
}

// A hide without a matching return is incomplete. A return can also arrive first
// after an offline interval. The event ID and window generation make retries safe.
func (*examAttemptService) recordAbsence(
	s *Scope,
	exam *model.Exam,
	row *model.ExamAttempt,
	r dto.SwitchPolicy,
	in dto.ExamWindowRequest,
	now time.Time,
) error {
	key, err := httpx.ParseUUID(in.EventID)
	if err != nil {
		return err
	}
	if in.Position < 1 || in.Position > examQuestionLimit {
		return invalid("离开记录无效")
	}
	q := s.Q.ExamEvent
	event, err := q.Where(q.ID.Eq(key), q.AttemptID.Eq(row.ID), q.Kind.Eq("leave")).First()
	create := missing(err)
	if err != nil && !create {
		return err
	}
	if !create &&
		(event.WindowVersion != row.WindowVersion || event.DurationMillis != nil || in.Action == "hide") {
		return nil
	}
	// A late return may finish an existing interval, never create a new one.
	if create && row.Status == enums.ExamAttemptStatusSubmitted {
		return nil
	}
	if create {
		paper := s.Q.ExamPaperItem
		if _, err := paper.Where(paper.ExamPaperID.Eq(row.ExamPaperID), paper.Position.Eq(in.Position)).First(); err != nil {
			return err
		}
		event = &model.ExamEvent{
			ID:            key,
			AttemptID:     row.ID,
			Kind:          "leave",
			WindowVersion: row.WindowVersion,
			Position:      in.Position,
			At:            now,
		}
	}
	// Clock changes can produce impossible durations. Leave these events incomplete.
	ms := in.DurationMillis
	if in.Action == "hide" || ms < 0 || ms > now.Sub(row.StartedAt).Milliseconds() {
		if !create {
			return nil
		}
		return q.Create(event)
	}
	if create {
		event.At = now.Add(-time.Duration(ms) * time.Millisecond)
		event.DurationMillis = &ms
		err = q.Create(event)
	} else {
		_, err = q.Where(q.ID.Eq(key)).UpdateSimple(q.DurationMillis.Value(ms))
	}
	if err != nil || ms < int64(r.Seconds)*1000 {
		return err
	}
	row.LeaveCount++
	row.LeaveMillis += ms
	row.LongestMillis = max(row.LongestMillis, ms)
	if row.LeaveCount == r.Limit {
		row.IntegrityStatus = "pending"
	}
	a := s.Q.ExamAttempt
	_, err = a.Where(a.ID.Eq(row.ID)).
		UpdateSimple(a.LeaveCount.Value(row.LeaveCount), a.LeaveMillis.Value(row.LeaveMillis), a.LongestMillis.Value(row.LongestMillis), a.IntegrityStatus.Value(row.IntegrityStatus))
	if err != nil {
		return err
	}
	if row.Status == enums.ExamAttemptStatusInProgress && row.LeaveCount >= r.Limit &&
		r.Action == "force" {
		return ExamAttemptService.gradeLearnerExam(s, exam, row, now, enums.ExamSubmitTypeForced)
	}
	return nil
}
