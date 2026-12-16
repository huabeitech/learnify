package training

import (
	"sort"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/tenant"
)

func (s *Service) replaceQuestionKnowledgePoints(questionID string, ids []uint64) error {
	selected := make(map[uint64]bool, len(ids))
	for _, id := range ids {
		selected[id] = true
	}
	if len(ids) > 0 {
		point := s.Q.KnowledgePoint
		count, err := point.Where(point.ID.In(ids...)).Count()
		if err != nil {
			return err
		}
		if count != int64(len(selected)) {
			return invalid("选中的知识点不存在")
		}
	}
	q := s.Q.QuestionKnowledgePoint
	current, err := q.Where(q.QuestionID.Eq(questionID)).Find()
	if err != nil {
		return err
	}
	var removed []uint64
	for _, row := range current {
		if selected[row.KnowledgePointID] {
			delete(selected, row.KnowledgePointID)
		} else {
			removed = append(removed, row.KnowledgePointID)
		}
	}
	if len(removed) > 0 {
		if _, err := q.Where(q.QuestionID.Eq(questionID), q.KnowledgePointID.In(removed...)).Delete(); err != nil {
			return err
		}
	}
	if len(selected) == 0 {
		return nil
	}
	now := time.Now()
	added := make([]*model.QuestionKnowledgePoint, 0, len(selected))
	for id := range selected {
		added = append(added, &model.QuestionKnowledgePoint{
			OrganizationID: tenant.ID(s.DB), QuestionID: questionID, KnowledgePointID: id,
			CreatedAt: now, CreatedBy: s.User, UpdatedAt: now, UpdatedBy: s.User,
		})
	}
	return q.CreateInBatches(added, 500)
}

func (s *Service) questionKnowledgePointIDs(questionIDs []string) (map[string][]uint64, error) {
	q := s.Q.QuestionKnowledgePoint
	rows, err := q.Where(q.QuestionID.In(questionIDs...)).Find()
	if err != nil {
		return nil, err
	}
	out := make(map[string][]uint64)
	for _, row := range rows {
		out[row.QuestionID] = append(out[row.QuestionID], row.KnowledgePointID)
	}
	for _, ids := range out {
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	}
	return out, nil
}

func (s *Service) knowledgePointSubtree(id uint64) (map[uint64]bool, error) {
	q := s.Q.KnowledgePoint
	rows, err := q.Find()
	if err != nil {
		return nil, err
	}
	children := make(map[uint64][]uint64)
	found := false
	for _, row := range rows {
		if row.ID == id {
			found = true
		}
		if row.ParentID != nil {
			children[*row.ParentID] = append(children[*row.ParentID], row.ID)
		}
	}
	ids := make(map[uint64]bool)
	if found {
		queue := []uint64{id}
		for len(queue) > 0 {
			next := queue[0]
			queue = queue[1:]
			ids[next] = true
			queue = append(queue, children[next]...)
		}
	}
	return ids, nil
}
