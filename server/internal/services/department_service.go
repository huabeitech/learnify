package services

import (
	"slices"
	"strings"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
)

var DepartmentService = &departmentService{}

type departmentService struct{}

func (*departmentService) List(s *Scope) ([]dto.Department, error) {
	q := s.Q.Department
	rows, err := q.Order(q.SortOrder, q.Name, q.ID).Find()
	if err != nil {
		return nil, err
	}
	return DepartmentService.renderDepartments(s, rows)
}

func (*departmentService) Overview(s *Scope) (dto.DepartmentOverview, error) {
	rows, err := DepartmentService.List(s)
	if err != nil {
		return dto.DepartmentOverview{}, err
	}
	total, err := s.Q.User.Count()
	return dto.DepartmentOverview{Departments: rows, TotalMembers: total}, err
}

func (*departmentService) Page(
	s *Scope,
	page dto.PageQuery,
	keyword string,
) (dto.PageResult[dto.Department], error) {
	q := s.Q.Department
	query := q.Order(q.Name, q.ID)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		query = query.Where(repositories.SearchContains(q.Name, keyword))
	}
	rows, total, err := query.FindByPage(page.Offset(), page.PageSize)
	if err != nil {
		return dto.PageResult[dto.Department]{}, err
	}
	items, err := DepartmentService.renderDepartments(s, rows)
	return dto.NewPageResult(items, total), err
}

func (*departmentService) renderDepartments(
	s *Scope,
	rows []*model.Department,
) ([]dto.Department, error) {
	out := make([]dto.Department, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]uint64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	var totals []struct {
		DepartmentID uint64
		Members      int64
	}
	u := s.Q.User
	if err := u.Where(u.DepartmentID.In(ids...)).Select(u.DepartmentID, u.ID.Count().As("members")).Group(u.DepartmentID).Scan(&totals); err != nil {
		return nil, err
	}
	counts := make(map[uint64]int64, len(totals))
	for _, total := range totals {
		counts[total.DepartmentID] = total.Members
	}
	for _, row := range rows {
		out = append(
			out,
			dto.Department{
				NamedItem: dto.NamedItem{ID: row.ID, Name: row.Name},
				ParentID:  row.ParentID,
				Members:   counts[row.ID],
			},
		)
	}
	return out, nil
}
func (*departmentService) Add(s *Scope, name string, parentID uint64) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return invalid("请填写部门名称")
	}
	return s.Tx(func(s *Scope) error {
		if err := lockOrganizationTreeWrites(s); err != nil {
			return err
		}
		q := s.Q.Department
		if parentID != 0 {
			if _, err := q.Where(q.ID.Eq(parentID)).First(); err != nil {
				return err
			}
		}
		last, err := q.Where(q.ParentID.Eq(parentID)).Order(q.SortOrder.Desc()).First()
		if err != nil && !missing(err) {
			return err
		}
		var order int32
		if last != nil {
			order = last.SortOrder + 1
		}
		return q.Create(&model.Department{Name: name, ParentID: parentID, SortOrder: order})
	})
}

func (*departmentService) Rename(s *Scope, id uint64, name string) error {
	name = strings.TrimSpace(name)
	if id == 0 || name == "" {
		return invalid("请选择部门并填写部门名称")
	}
	return s.Tx(func(s *Scope) error {
		if err := lockOrganizationTreeWrites(s); err != nil {
			return err
		}
		q := s.Q.Department
		if _, err := q.Where(q.ID.Eq(id)).First(); err != nil {
			return err
		}
		count, err := q.Where(q.Name.Eq(name), q.ID.Neq(id)).Count()
		if err != nil {
			return err
		}
		if count > 0 {
			return conflict("部门名称已存在")
		}
		_, err = q.Where(q.ID.Eq(id)).UpdateSimple(q.Name.Value(name))
		return err
	})
}

func (*departmentService) Move(s *Scope, id uint64, in dto.TreeMove) error {
	if id == 0 || id == in.TargetID {
		return invalid("请选择其他部门作为目标")
	}
	if in.Placement != "inside" &&
		(in.TargetID == 0 || (in.Placement != "before" && in.Placement != "after")) {
		return invalid("拖拽位置无效")
	}
	return s.Tx(func(s *Scope) error {
		if err := lockOrganizationTreeWrites(s); err != nil {
			return err
		}
		q := s.Q.Department
		rows, err := q.Order(q.SortOrder, q.Name, q.ID).Find()
		if err != nil {
			return err
		}
		byID := make(map[uint64]*model.Department, len(rows))
		for _, row := range rows {
			byID[row.ID] = row
		}
		node, target := byID[id], byID[in.TargetID]
		if node == nil || (target == nil && in.TargetID != 0) {
			return httpx.NewError(httpx.CodeNotFound, "部门不存在")
		}
		parent := in.TargetID
		if in.Placement != "inside" {
			parent = target.ParentID
		}
		for ancestor := byID[parent]; ancestor != nil; ancestor = byID[ancestor.ParentID] {
			if ancestor.ID == id {
				return invalid("不能将部门移动到自身或下级部门")
			}
		}
		siblings := make([]*model.Department, 0)
		for _, row := range rows {
			if row.ParentID == parent && row.ID != id {
				siblings = append(siblings, row)
			}
		}
		// Ant Tree indicates the first child when dropping inside an expanded parent.
		index := 0
		if in.Placement != "inside" {
			index = slices.IndexFunc(
				siblings,
				func(row *model.Department) bool { return row.ID == in.TargetID },
			)
			if in.Placement == "after" {
				index++
			}
		}
		for i, row := range slices.Insert(siblings, index, node) {
			if row.ParentID == parent && row.SortOrder == int32(i) {
				continue
			}
			if _, err := q.Where(q.ID.Eq(row.ID)).UpdateSimple(q.ParentID.Value(parent), q.SortOrder.Value(int32(i))); err != nil {
				return err
			}
		}
		return nil
	})
}
