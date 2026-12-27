package training

import (
	"math"
	"strings"
	"time"

	"gorm.io/gen/field"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
)

func (*trainingService) KnowledgePoints(s *Scope) ([]dto.KnowledgePoint, error) {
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

func (*trainingService) SaveKnowledgePoint(s *Scope, id uint64, in dto.KnowledgePointInput) error {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return invalid("请填写知识点名称")
	}
	return s.Tx(func(s *Scope) error {
		if err := s.lockOrganizationTreeWrites(); err != nil {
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
		if err := s.validateKnowledgePointDestination(id, name, in.ParentID); err != nil {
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
			tail, err := q.Where(s.knowledgePointParentCondition(in.ParentID)).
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
			s.knowledgePointParentValue(in.ParentID),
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

func (s *Scope) knowledgePointParentCondition(parent *uint64) field.Expr {
	q := s.Q.KnowledgePoint
	if parent == nil {
		return q.ParentID.IsNull()
	}
	return q.ParentID.Eq(*parent)
}

func (s *Scope) knowledgePointParentValue(parent *uint64) field.AssignExpr {
	q := s.Q.KnowledgePoint
	if parent == nil {
		return q.ParentID.Null()
	}
	return q.ParentID.Value(*parent)
}

func (s *Scope) validateKnowledgePointDestination(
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

	count, err := q.Where(s.knowledgePointParentCondition(parentID), q.Name.Eq(name), q.ID.Neq(id)).
		Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return conflict("同级知识点名称已存在")
	}
	return nil
}

func (*trainingService) DeleteKnowledgePoint(s *Scope, id uint64) error {
	return s.Tx(func(s *Scope) error {
		if err := s.lockOrganizationTreeWrites(); err != nil {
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
