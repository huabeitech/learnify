package services

import (
	"math"
	"slices"
	"strings"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"

	"gorm.io/gen/field"
)

var KnowledgePointService = &knowledgePointService{}

type knowledgePointService struct{}

func (*knowledgePointService) List(s *Scope) ([]dto.KnowledgePoint, error) {
	q := s.Q.KnowledgePoint
	rows, err := q.Order(q.SortOrder, q.ID).Find()
	if err != nil {
		return nil, err
	}
	out := make([]dto.KnowledgePoint, 0, len(rows))
	for _, row := range rows {
		out = append(out, dto.KnowledgePoint{
			ID: row.ID, Name: row.Name, ParentID: row.ParentID,
			Description: row.Description, SortOrder: row.SortOrder,
			CreatedAt: row.CreatedAt, CreatedBy: row.CreatedBy,
			UpdatedAt: row.UpdatedAt, UpdatedBy: row.UpdatedBy,
		})
	}
	return out, nil
}

func (*knowledgePointService) Save(s *Scope, id uint64, in dto.KnowledgePointInput) error {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return invalid("请填写知识点名称")
	}
	return s.Tx(func(s *Scope) error {
		if err := lockOrganizationTreeWrites(s); err != nil {
			return err
		}
		q := s.Q.KnowledgePoint
		var existing *model.KnowledgePoint
		if id != 0 {
			var err error
			existing, err = q.Where(q.ID.Eq(id)).First()
			if missing(err) {
				return conflict("知识点已删除，请关闭编辑窗口")
			}
			if err != nil {
				return err
			}
			if !existing.UpdatedAt.Equal(in.UpdatedAt) {
				return conflict("知识点已更新，请重新打开编辑")
			}
		}
		if err := KnowledgePointService.validateKnowledgePointDestination(s, id, name, in.ParentID); err != nil {
			return err
		}

		var description string
		var sortOrder int32
		if existing != nil {
			description, sortOrder = existing.Description, existing.SortOrder
		}
		if in.Description != nil {
			description = strings.TrimSpace(*in.Description)
		}
		if in.SortOrder != nil {
			sortOrder = *in.SortOrder
		} else if existing == nil || !sameKnowledgePointParent(existing.ParentID, in.ParentID) {
			tail, err := q.Where(KnowledgePointService.knowledgePointParentCondition(s, in.ParentID)).
				Order(q.SortOrder.Desc(), q.ID.Desc()).First()
			if err != nil && !missing(err) {
				return err
			}
			if tail != nil {
				sortOrder = tail.SortOrder
				if sortOrder < math.MaxInt32 {
					sortOrder++
				}
			}
		}

		now := time.Now()
		if existing == nil {
			return q.Create(&model.KnowledgePoint{
				ParentID: in.ParentID, Name: name, Description: description, SortOrder: sortOrder,
				CreatedAt: now, CreatedBy: s.User, UpdatedAt: now, UpdatedBy: s.User,
			})
		}
		_, err := q.Where(q.ID.Eq(id)).UpdateSimple(
			KnowledgePointService.knowledgePointParentValue(s, in.ParentID),
			q.Name.Value(name), q.Description.Value(description),
			q.SortOrder.Value(sortOrder), q.UpdatedBy.Value(s.User),
		)
		return err
	})
}

func sameKnowledgePointParent(a, b *uint64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func (*knowledgePointService) knowledgePointParentCondition(s *Scope, parent *uint64) field.Expr {
	q := s.Q.KnowledgePoint
	if parent == nil {
		return q.ParentID.IsNull()
	}
	return q.ParentID.Eq(*parent)
}

func (*knowledgePointService) knowledgePointParentValue(s *Scope, parent *uint64) field.AssignExpr {
	q := s.Q.KnowledgePoint
	if parent == nil {
		return q.ParentID.Null()
	}
	return q.ParentID.Value(*parent)
}

func (*knowledgePointService) validateKnowledgePointDestination(
	s *Scope,
	id uint64,
	name string,
	parentID *uint64,
) error {
	q := s.Q.KnowledgePoint
	for parent := parentID; parent != nil; {
		if *parent == id && id != 0 {
			return invalid("上级知识点不能是自身或下级知识点")
		}
		row, err := q.Where(q.ID.Eq(*parent)).First()
		if missing(err) {
			return invalid("上级知识点不存在")
		}
		if err != nil {
			return err
		}
		parent = row.ParentID
	}

	count, err := q.Where(KnowledgePointService.knowledgePointParentCondition(s, parentID), q.Name.Eq(name), q.ID.Neq(id)).
		Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return conflict("同级知识点名称已存在")
	}
	return nil
}

func (*knowledgePointService) Delete(s *Scope, id uint64) error {
	return s.Tx(func(s *Scope) error {
		if err := lockOrganizationTreeWrites(s); err != nil {
			return err
		}
		q := s.Q.KnowledgePoint
		if _, err := q.Where(q.ID.Eq(id)).First(); err != nil {
			return err
		}
		children, err := q.Where(q.ParentID.Eq(id)).Count()
		if err != nil {
			return err
		}
		if children > 0 {
			return conflict("请先移走或删除下级知识点")
		}
		link := s.Q.QuestionKnowledgePoint
		uses, err := link.Where(link.KnowledgePointID.Eq(id)).Count()
		if err != nil {
			return err
		}
		if uses > 0 {
			return conflict("请先解除试题与该知识点的关联")
		}
		_, err = q.Where(q.ID.Eq(id)).Delete()
		return err
	})
}

func (*knowledgePointService) Move(s *Scope, id uint64, in dto.TreeMove) error {
	if in.TargetID == 0 || in.TargetID == id {
		return invalid("请选择其他知识点作为拖拽目标")
	}
	switch in.Placement {
	case "before", "inside", "after":
	default:
		return invalid("拖拽位置无效")
	}

	return s.Tx(func(s *Scope) error {
		if err := lockOrganizationTreeWrites(s); err != nil {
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
		if err := KnowledgePointService.validateKnowledgePointDestination(s, id, point.Name, parent); err != nil {
			return err
		}

		original, err := q.Where(KnowledgePointService.knowledgePointParentCondition(s, parent)).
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
				KnowledgePointService.knowledgePointParentValue(s, parent), q.SortOrder.Value(order),
				q.UpdatedBy.Value(s.User),
			); err != nil {
				return err
			}
		}
		return nil
	})
}
