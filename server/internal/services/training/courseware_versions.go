package training

import (
	"encoding/json"
	"fmt"

	"learnify/server/internal/model"
	cw "learnify/shared/courseware"
)

// A snapshot without a version is a working draft. A newer saved version
// supersedes it. Ordinary conversation turns never change the working copy.
type workingDraft struct {
	id      uint64
	content cw.Content
}

func (s *Scope) workingDraft(id uint64) (*workingDraft, error) {
	q := s.Q.CoursewareTurn
	row, err := q.Select(q.ID, q.Revision).
		Where(q.CoursewareID.Eq(id), q.Content.Neq("")).Order(q.ID.Desc()).First()
	if missing(err) || err == nil && row.Revision > 0 {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row, err = q.Select(q.ID, q.Content).Where(q.ID.Eq(row.ID), q.CoursewareID.Eq(id)).First()
	if err != nil {
		return nil, err
	}
	d := workingDraft{id: row.ID}
	if json.Unmarshal([]byte(row.Content), &d.content) != nil || d.content.ValidateSource() != nil {
		return nil, invalid("草稿格式无效")
	}
	return &d, nil
}

func (s *Scope) chatSource(row *model.Courseware, selected *int) (*cw.Content, int, error) {
	if selected == nil || *selected == 0 {
		d, err := s.workingDraft(row.ID)
		if err != nil {
			return nil, 0, err
		}
		if d != nil {
			return &d.content, 0, nil
		}
		if row.Revision == 0 {
			return nil, 0, nil
		}
	}
	base := row.Revision
	if selected != nil {
		base = *selected
	}
	if base < 1 || base > row.Revision {
		return nil, 0, conflict("预览版本已变化，请刷新后重试")
	}
	if base != row.Revision {
		c, err := TrainingService.Snapshot(s, row.ID, base)
		return c, base, err
	}
	var c cw.Content
	if json.Unmarshal([]byte(row.Content), &c) != nil || c.ValidateSource() != nil {
		return nil, 0, invalid("课件尚未就绪")
	}
	return &c, base, nil
}

func (*trainingService) PreviewCourseware(
	s *Scope,
	id uint64,
	revision int,
	draftID uint64,
) (string, error) {
	if draftID == 0 {
		c, e := TrainingService.Snapshot(s, id, revision)
		if e != nil {
			return "", e
		}
		return cw.Preview(*c)
	}
	if _, e := s.ownedCourseware(id, false); e != nil {
		return "", e
	}
	d, e := s.workingDraft(id)
	if e != nil {
		return "", e
	}
	if d == nil || d.id != draftID {
		return "", conflict("草稿已更新，请刷新后重试")
	}
	return cw.Preview(d.content)
}

func (s *Scope) applyCoursewareResult(row *model.Courseware, in cw.Input, u cw.Update) error {
	row.Status, row.Progress, row.Activity = "ready", 100, "已回复"
	turn := cw.Turn{
		Prompt:     in.Instruction,
		Files:      in.Attachments,
		Reply:      u.Reply,
		Intent:     u.Intent,
		Activities: u.Activities,
	}
	if turn.Prompt == "" {
		turn.Prompt, turn.Files = in.Settings.Prompt, in.Files
	}
	if u.Intent.IsMessage() {
		return s.remember(row.ID, turn, "")
	}
	c := u.Content
	if u.Intent == cw.Restore {
		// The agent can name a version but cannot supply or alter its contents.
		if row.Revision != in.Revision {
			return conflict("版本已变化")
		}
		src, err := TrainingService.Snapshot(s, row.ID, u.Restore)
		if err != nil && !missing(err) {
			return err
		}
		if src == nil || !src.Verified() {
			turn.Reply = "这个版本尚未通过试学，已保留当前版本。"
			return s.remember(row.ID, turn, "")
		}
		c = src
		turn.Reply = fmt.Sprintf("已恢复版本 %d，保存为版本 %d。", u.Restore, row.Revision+1)
	} else if in.BaseRevision > 0 && in.Course != nil && in.Course.Verified() && in.Course.SameDraft(*c) {
		// A check never downgrades a published source or creates a new version.
		return s.remember(row.ID, turn, "")
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if !c.Verified() {
		row.Activity = "已保留草稿"
		if row.Revision == 0 {
			row.Title = c.Title
		}
		return s.remember(row.ID, turn, string(raw))
	}
	row.Revision++
	row.Title, row.Content, row.Activity = c.Title, string(raw), "已保存"
	turn.Revision = row.Revision
	return s.remember(row.ID, turn, row.Content)
}
