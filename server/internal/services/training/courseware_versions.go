package training

import (
	"encoding/json"

	cw "learnify/shared/courseware"
)

// A snapshot without a version is a working draft. A newer saved version
// supersedes it. Ordinary conversation turns never change the working copy.
type workingDraft struct {
	id      uint64
	content cw.Content
}

func (s *Service) workingDraft(id uint64) (*workingDraft, error) {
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

func (s *Service) PreviewCourseware(id uint64, revision int, draftID uint64) (string, error) {
	if draftID == 0 {
		c, e := s.Snapshot(id, revision)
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
