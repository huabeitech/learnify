package training

import (
	"slices"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
)

func (*trainingService) MoveKnowledgePoint(s *Scope, id uint64, in dto.TreeMove) error {
	if in.TargetID == 0 || in.TargetID == id {
		return invalid("请选择其他知识点作为拖拽目标")
	}
	switch in.Placement {
	case "before", "inside", "after":
	default:
		return invalid("拖拽位置无效")
	}

	return s.Tx(func(s *Scope) error {
		if err := s.lockOrganizationTreeWrites(); err != nil {
			return err
		}
		q := s.Q.KnowledgePoint
		point, err := q.Where(q.ID.Eq(id)).First()
		if err != nil {
			return err
		}
		target, err := q.Where(q.ID.Eq(in.TargetID)).First()
		if err != nil {
			return err
		}

		parent := target.ParentID
		if in.Placement == "inside" {
			parent = &target.ID
		}
		if err := s.validateKnowledgePointDestination(id, point.Name, parent); err != nil {
			return err
		}

		original, err := q.Where(s.knowledgePointParentCondition(parent)).
			Order(q.SortOrder, q.ID).
			Find()
		if err != nil {
			return err
		}
		siblings := make([]*model.KnowledgePoint, 0, len(original)+1)
		for _, sibling := range original {
			if sibling.ID != id {
				siblings = append(siblings, sibling)
			}
		}
		position := len(siblings)
		if in.Placement != "inside" {
			position = slices.IndexFunc(siblings, func(sibling *model.KnowledgePoint) bool {
				return sibling.ID == target.ID
			})
			if in.Placement == "after" {
				position++
			}
		}
		siblings = slices.Insert(siblings, position, point)
		if slices.EqualFunc(
			original,
			siblings,
			func(a, b *model.KnowledgePoint) bool { return a.ID == b.ID },
		) {
			return nil
		}

		for i, sibling := range siblings {
			order := int32(i)
			if sibling.SortOrder == order && sameKnowledgePointParent(sibling.ParentID, parent) {
				continue
			}
			if _, err := q.Where(q.ID.Eq(sibling.ID)).UpdateSimple(
				s.knowledgePointParentValue(parent), q.SortOrder.Value(order),
				q.UpdatedBy.Value(s.User),
			); err != nil {
				return err
			}
		}
		return nil
	})
}
