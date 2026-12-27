package training

import (
	"strings"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
)

func (*trainingService) PaperCategories(s *Scope) (dto.PaperCategoryOverview, error) {
	c, p := s.Q.PaperCategory, s.Q.Paper
	result := dto.PaperCategoryOverview{Categories: []dto.PaperCategory{}}
	categories, err := c.Order(c.ID).Find()
	if err != nil {
		return result, err
	}
	var counts []struct {
		CategoryID *uint64
		Count      int64
	}
	if err := s.visiblePapers("").Select(p.CategoryID, p.ID.Count().As("count")).Group(p.CategoryID).Scan(&counts); err != nil {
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
	for _, row := range categories {
		result.Categories = append(
			result.Categories,
			dto.PaperCategory{
				NamedItem: dto.NamedItem{ID: row.ID, Name: row.Name},
				Count:     byID[row.ID],
			},
		)
	}
	return result, nil
}

func (*trainingService) SavePaperCategory(s *Scope, id uint64, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return invalid("请输入分类名称")
	}
	c := s.Q.PaperCategory
	duplicate := c.Where(c.Name.Eq(name), c.ID.Neq(id))
	n, err := duplicate.Count()
	if err != nil {
		return err
	}
	if n > 0 {
		return conflict("本组织已存在同名试卷分类")
	}
	if id == 0 {
		return c.Create(&model.PaperCategory{Name: name})
	}
	info, err := c.Where(c.ID.Eq(id)).UpdateSimple(c.Name.Value(name))
	if err == nil && info.RowsAffected == 0 {
		return httpx.NewError(httpx.CodeNotFound, "试卷分类不存在")
	}
	return err
}

// Assignment and deletion lock the same category until their transaction commits.
func (s *Scope) lockPaperCategory(id uint64) error {
	c := s.Q.PaperCategory
	_, err := c.Clauses(lock).Where(c.ID.Eq(id)).First()
	if missing(err) {
		return httpx.NewError(httpx.CodeNotFound, "试卷分类不存在")
	}
	return err
}

func (*trainingService) DeletePaperCategory(s *Scope, id uint64) error {
	return s.Tx(func(tx *Scope) error {
		if err := tx.lockPaperCategory(id); err != nil {
			return err
		}
		p, c := tx.Q.Paper, tx.Q.PaperCategory
		n, err := p.Where(p.CategoryID.Eq(id)).Count()
		if err != nil {
			return err
		}
		if n > 0 {
			return conflict("该分类下还有试卷，请先调整试卷分类")
		}
		_, err = c.Where(c.ID.Eq(id)).Delete()
		return err
	})
}

func (*trainingService) SetPaperCategory(s *Scope, paperID, categoryID uint64) error {
	return TrainingService.SetPaperCategories(s, []uint64{paperID}, categoryID)
}

func (*trainingService) SetPaperCategories(s *Scope, paperIDs []uint64, categoryID uint64) error {
	if len(paperIDs) == 0 || len(paperIDs) > 100 {
		return invalid("请选择 1 至 100 份试卷")
	}
	return s.Tx(func(tx *Scope) error {
		p := tx.Q.Paper
		assignment := p.CategoryID.Null()
		if categoryID != 0 {
			if err := tx.lockPaperCategory(categoryID); err != nil {
				return err
			}
			assignment = p.CategoryID.Value(categoryID)
		}
		info, err := p.Where(p.ID.In(paperIDs...), p.PublishedVersionID.IsNotNull()).
			UpdateSimple(assignment)
		if err == nil && info.RowsAffected != int64(len(paperIDs)) {
			return httpx.NewError(httpx.CodeNotFound, "所选试卷不存在或不可用")
		}
		return err
	})
}
