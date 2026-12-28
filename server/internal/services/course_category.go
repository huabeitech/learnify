package services

import (
	"math"
	"slices"
	"strings"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
)

func (*courseService) Categories(s *Scope) (dto.CourseCategoryOverview, error) {
	q, c := s.Q.CourseCategory, s.Q.Course
	result := dto.CourseCategoryOverview{Categories: []dto.CourseCategory{}}
	categories, err := q.Order(q.SortOrder, q.ID).Find()
	if err != nil {
		return result, err
	}
	var counts []struct {
		CategoryID *uint64
		Count      int64
	}
	if err := c.Select(c.CategoryID, c.ID.Count().As("count")).Group(c.CategoryID).Scan(&counts); err != nil {
		return result, err
	}
	byID := make(map[uint64]int64, len(counts))
	for _, row := range counts {
		result.Total += row.Count
		if row.CategoryID == nil {
			result.Uncategorized = row.Count
		} else {
			byID[*row.CategoryID] = row.Count
		}
	}
	for _, category := range categories {
		result.Categories = append(result.Categories, dto.CourseCategory{
			NamedItem: dto.NamedItem{ID: category.ID, Name: category.Name},
			SortOrder: category.SortOrder,
			Count:     byID[category.ID],
		})
	}
	return result, nil
}

func (*courseService) SaveCategory(s *Scope, id uint64, name string) error {
	name = strings.TrimSpace(name)
	switch name {
	case "":
		return invalid("请输入分类名称")
	case "全部课程", "未分类":
		return invalid("该名称已由系统使用")
	}
	return s.Tx(func(tx *Scope) error {
		if err := lockOrganizationTreeWrites(tx); err != nil {
			return err
		}
		q := tx.Q.CourseCategory
		count, err := q.Where(q.Name.Eq(name), q.ID.Neq(id)).Count()
		if err != nil {
			return err
		}
		if count > 0 {
			return conflict("本组织已存在同名课程分类")
		}
		if id != 0 {
			info, err := q.Where(q.ID.Eq(id)).UpdateSimple(q.Name.Value(name))
			if err == nil && info.RowsAffected == 0 {
				return courseCategoryNotFound()
			}
			return err
		}
		tail, err := q.Order(q.SortOrder.Desc(), q.ID.Desc()).First()
		if err != nil && !missing(err) {
			return err
		}
		category := &model.CourseCategory{Name: name}
		if tail != nil {
			category.SortOrder = tail.SortOrder
			if category.SortOrder < math.MaxInt32 {
				category.SortOrder++
			}
		}
		return q.Create(category)
	})
}

func courseCategoryNotFound() error {
	return httpx.NewError(httpx.CodeNotFound, "课程分类不存在")
}

func (*courseService) lockCourseCategory(s *Scope, id uint64) error {
	q := s.Q.CourseCategory
	_, err := q.Clauses(lock).Where(q.ID.Eq(id)).First()
	if missing(err) {
		return courseCategoryNotFound()
	}
	return err
}

func (*courseService) DeleteCategory(s *Scope, id uint64) error {
	return s.Tx(func(tx *Scope) error {
		if err := lockOrganizationTreeWrites(tx); err != nil {
			return err
		}
		if err := CourseService.lockCourseCategory(tx, id); err != nil {
			return err
		}
		c, q := tx.Q.Course, tx.Q.CourseCategory
		count, err := c.Where(c.CategoryID.Eq(id)).Count()
		if err != nil {
			return err
		}
		if count > 0 {
			return conflict("该分类下还有课程，请先调整课程分类")
		}
		_, err = q.Where(q.ID.Eq(id)).Delete()
		return err
	})
}

func (*courseService) MoveCategory(s *Scope, id uint64, in dto.TreeMove) error {
	if in.TargetID == 0 || in.TargetID == id ||
		(in.Placement != "before" && in.Placement != "after") {
		return invalid("课程分类排序位置无效")
	}
	return s.Tx(func(tx *Scope) error {
		if err := lockOrganizationTreeWrites(tx); err != nil {
			return err
		}
		q := tx.Q.CourseCategory
		rows, err := q.Order(q.SortOrder, q.ID).Find()
		if err != nil {
			return err
		}
		from := slices.IndexFunc(rows, func(row *model.CourseCategory) bool { return row.ID == id })
		if from == -1 {
			return courseCategoryNotFound()
		}
		category := rows[from]
		rows = slices.Delete(rows, from, from+1)
		target := slices.IndexFunc(
			rows,
			func(row *model.CourseCategory) bool { return row.ID == in.TargetID },
		)
		if target == -1 {
			return courseCategoryNotFound()
		}
		if in.Placement == "after" {
			target++
		}
		rows = slices.Insert(rows, target, category)
		for i, row := range rows {
			order := int32(i)
			if row.SortOrder == order {
				continue
			}
			if _, err := q.Where(q.ID.Eq(row.ID)).UpdateSimple(q.SortOrder.Value(order)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (*courseService) SetCategory(
	s *Scope,
	courseID, categoryID uint64,
	updated time.Time,
) (time.Time, error) {
	var row model.Course
	err := s.Tx(func(tx *Scope) error {
		c := tx.Q.Course
		value := c.CategoryID.Null()
		if categoryID != 0 {
			if err := CourseService.lockCourseCategory(tx, categoryID); err != nil {
				return err
			}
			value = c.CategoryID.Value(categoryID)
		}
		if _, err := CourseService.lockCourseEdit(tx, courseID, updated); err != nil {
			return err
		}
		_, err := c.Returning(&row, c.UpdatedAt.ColumnName().String()).
			Where(c.ID.Eq(courseID)).
			UpdateSimple(value, c.UpdatedBy.Value(tx.User))
		return err
	})
	return row.UpdatedAt, err
}
