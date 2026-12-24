package training

import (
	"encoding/json"

	cw "learnify/shared/courseware"
)

type CoursewareProposal struct {
	ID      uint64     `json:"id"`
	Content cw.Content `json:"-"`
	cw.Turn
}

// An unnumbered turn with a snapshot is a pending proposal. Only acceptance
// assigns a revision. Answers have neither a snapshot nor a revision.
func (s *Service) proposal(id uint64) (*CoursewareProposal, error) {
	q := s.Q.CoursewareTurn
	row, e := q.Where(q.CoursewareID.Eq(id), q.Revision.Eq(0), q.Content.Neq("")).First()
	if e != nil {
		return nil, e
	}
	turn, e := coursewareTurn(row)
	if e != nil {
		return nil, e
	}
	p := CoursewareProposal{ID: row.ID, Turn: turn}
	if json.Unmarshal([]byte(row.Content), &p.Content) != nil || p.Content.Validate() != nil {
		return nil, invalid("修改结果无效")
	}
	return &p, nil
}

func (s *Service) DecideCourseware(id uint64, revision int, proposalID uint64, accept bool) error {
	return s.Tx(func(tx *Service) error {
		row, e := tx.ownedCourseware(id, true)
		if e != nil {
			return e
		}
		if row.Status != "review" || row.Revision != revision {
			return conflict("课件已更新，请刷新后再操作")
		}
		p, e := tx.proposal(id)
		if e != nil {
			return e
		}
		if p.ID != proposalID {
			return conflict("待确认的修改已变化，请刷新后再操作")
		}
		t := tx.Q.CoursewareTurn
		turn := t.Where(t.ID.Eq(p.ID), t.CoursewareID.Eq(id))
		q := tx.Q.Courseware
		if !accept {
			if _, e = turn.UpdateSimple(t.Content.Value(""), t.Reply.Value(p.Reply+"（已放弃）")); e != nil {
				return e
			}
			_, e = q.Where(q.ID.Eq(id)).
				UpdateSimple(q.Status.Value("ready"), q.Activity.Value("已放弃修改"))
			return e
		}
		if _, e = turn.UpdateSimple(t.Revision.Value(revision + 1)); e != nil {
			return e
		}
		return tx.saveDraft(id, p.Content, nil)
	})
}

func (s *Service) saveDraft(id uint64, c cw.Content, turn *cw.Turn) error {
	raw, e := json.Marshal(c)
	if e != nil || len(raw) > 2<<20 {
		return invalid("课件过大，请减少内容")
	}
	if turn != nil {
		if e = s.remember(id, *turn, string(raw)); e != nil {
			return e
		}
	}
	q := s.Q.Courseware
	_, e = q.Where(q.ID.Eq(id)).
		UpdateSimple(q.Status.Value("ready"), q.Title.Value(c.Title), q.Content.Value(string(raw)), q.Revision.Add(1), q.Activity.Value("已保存"))
	return e
}
