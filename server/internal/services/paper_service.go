package services

import (
	"fmt"
	"strings"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"

	"gorm.io/gen"
)

var PaperService = &paperService{}

type paperService struct{}

type paperDetailLevel int

const (
	paperSummary paperDetailLevel = iota
	paperQuestions
	paperQuestionsWithAnswers
)

func (*paperService) visiblePapers(s *Scope, keyword string) repositories.IPaperDo {
	q := s.Q
	material, version := q.Paper, q.PaperVersion
	current := version.Where(
		version.ID.EqCol(material.PublishedVersionID),
		version.OrganizationID.EqCol(material.OrganizationID),
	)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		current = current.Where(repositories.SearchContains(version.Title, keyword))
	}
	return material.Where(gen.Exists(current))
}

func (*paperService) List(
	s *Scope,
	page dto.PageQuery,
	keyword string,
	categoryID *uint64,
) (dto.PageResult[dto.Material], error) {
	material := s.Q.Paper
	query := PaperService.visiblePapers(s, keyword)
	if categoryID != nil {
		if *categoryID == 0 {
			query = query.Where(material.CategoryID.IsNull())
		} else {
			query = query.Where(material.CategoryID.Eq(*categoryID))
		}
	}
	rows, total, err := query.
		Order(material.ID.Desc()).
		FindByPage(page.Offset(), page.PageSize)
	if err != nil {
		return dto.PageResult[dto.Material]{}, err
	}
	items, err := PaperService.renderPapers(s, rows, paperSummary)
	return dto.NewPageResult(items, total), err
}

func (*paperService) Get(s *Scope, id uint64, includeAnswers bool) (dto.Material, error) {
	paper := s.Q.Paper
	row, err := paper.Where(paper.ID.Eq(id), paper.PublishedVersionID.IsNotNull()).First()
	if err != nil {
		return dto.Material{}, err
	}
	level := paperQuestions
	if includeAnswers {
		level = paperQuestionsWithAnswers
	}
	items, err := PaperService.renderPapers(s, []*model.Paper{row}, level)
	if err != nil {
		return dto.Material{}, err
	}
	return items[0], nil
}

func (*paperService) renderPapers(
	s *Scope,
	rows []*model.Paper,
	level paperDetailLevel,
) ([]dto.Material, error) {
	q := s.Q
	out := []dto.Material{}
	for _, r := range rows {
		if r.PublishedVersionID == nil {
			continue
		}
		v, e := q.PaperVersion.Where(q.PaperVersion.ID.Eq(*r.PublishedVersionID)).First()
		if e != nil {
			return nil, e
		}
		m := dto.Material{
			NamedItem:  dto.NamedItem{ID: r.ID, Name: v.Title},
			VersionID:  v.ID,
			CategoryID: r.CategoryID,
			Items:      []dto.MaterialItem{},
		}
		ls, e := q.PaperItem.Where(q.PaperItem.PaperVersionID.Eq(v.ID)).
			Order(q.PaperItem.Position).
			Find()
		if e != nil {
			return nil, e
		}
		optionsByQuestion := map[string][]dto.Choice{}
		if level >= paperQuestions && len(ls) > 0 {
			questionIDs := make([]string, 0, len(ls))
			for _, item := range ls {
				questionIDs = append(questionIDs, item.QuestionID)
			}
			option := q.QuestionOption
			options, err := option.Where(option.QuestionID.In(questionIDs...)).
				Order(option.Position, option.ID).Find()
			if err != nil {
				return nil, err
			}
			for _, option := range options {
				questionID := option.QuestionID
				choice := dto.Choice{
					ID:      option.ID,
					Content: questioncontent.Document(option.Content),
				}
				optionsByQuestion[questionID] = append(optionsByQuestion[questionID], choice)
			}
		}
		for _, l := range ls {
			c, e := q.Question.Where(q.Question.ID.Eq(l.QuestionID)).First()
			if e != nil {
				return nil, e
			}
			item := dto.MaterialItem{
				QuestionID: c.ID,
				Title:      questioncontent.Document(c.Stem),
				Points:     l.Points, DefaultPoints: l.DefaultPoints,
			}
			if level >= paperQuestions {
				item.Kind = c.Kind
				if c.Kind == qkind.QuestionKindFillBlank {
					item.BlankIDs = item.Title.BlankIDs()
				}
				if level == paperQuestionsWithAnswers {
					item.AnswerKey = c.AnswerKey
				}
				item.Options = optionsByQuestion[c.ID]
			}
			m.Items = append(m.Items, item)
		}
		out = append(out, m)
	}
	return out, nil
}

func (*paperService) Save(s *Scope, in dto.Material) error {
	return s.Tx(func(tx *Scope) error { return PaperService.writePaper(tx, in, nil) })
}

func (*paperService) writePaper(s *Scope, in dto.Material, savedID *uint64) error {
	if strings.TrimSpace(in.Name) == "" || len(in.Items) == 0 || len(in.Items) > 1000 {
		return invalid("请填写名称并选取 1 至 1000 项内容")
	}
	q := s.Q
	r := &model.Paper{OwnerID: s.User}
	version := 1
	if in.ID == 0 {
		if in.CategoryID != nil {
			if err := PaperService.lockPaperCategory(s, *in.CategoryID); err != nil {
				return err
			}
			r.CategoryID = in.CategoryID
		}
		if e := q.Paper.Create(r); e != nil {
			return e
		}
	} else {
		var e error
		r, e = q.Paper.Clauses(lock).Where(q.Paper.ID.Eq(in.ID)).First()
		if e != nil {
			return e
		}
		if r.PublishedVersionID == nil || *r.PublishedVersionID != in.VersionID {
			return conflict("版本已变更，请刷新")
		}
		v, e := q.PaperVersion.Where(q.PaperVersion.ID.Eq(in.VersionID)).First()
		if e != nil {
			return e
		}
		version = v.VersionNo + 1
	}
	v := model.PaperVersion{
		PaperID:     r.ID,
		Title:       strings.TrimSpace(in.Name),
		VersionNo:   version,
		EditedBy:    s.User,
		PublishedAt: ptr(time.Now()),
	}
	if e := q.PaperVersion.Create(&v); e != nil {
		return e
	}
	seen := map[string]bool{}
	for i, item := range in.Items {
		questionID, err := httpx.ParseUUID(item.QuestionID)
		if err != nil {
			return err
		}
		if seen[questionID] {
			return invalid("同一题目不能重复")
		}
		seen[questionID] = true
		if item.Points < 1 || item.Points > int(qkind.QuestionPointsMax) {
			return invalid(fmt.Sprintf("每题分值须为 1 至 %d 的整数", qkind.QuestionPointsMax))
		}
		if _, e := q.Question.Where(q.Question.ID.Eq(questionID)).First(); e != nil {
			return e
		}
		if e := q.PaperItem.Create(&model.PaperItem{PaperVersionID: v.ID, QuestionID: questionID, Position: i + 1, Points: item.Points, DefaultPoints: item.DefaultPoints && item.Points == 1}); e != nil {
			return e
		}
	}
	_, e := q.Paper.Where(q.Paper.ID.Eq(r.ID)).
		Update(q.Paper.PublishedVersionID, v.ID)
	if e == nil && savedID != nil {
		*savedID = r.ID
	}
	return e
}

func (*paperService) Categories(s *Scope) (dto.PaperCategoryOverview, error) {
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
	if err := PaperService.visiblePapers(s, "").Select(p.CategoryID, p.ID.Count().As("count")).Group(p.CategoryID).Scan(&counts); err != nil {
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

func (*paperService) SaveCategory(s *Scope, id uint64, name string) error {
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
func (*paperService) lockPaperCategory(s *Scope, id uint64) error {
	c := s.Q.PaperCategory
	_, err := c.Clauses(lock).Where(c.ID.Eq(id)).First()
	if missing(err) {
		return httpx.NewError(httpx.CodeNotFound, "试卷分类不存在")
	}
	return err
}

func (*paperService) DeleteCategory(s *Scope, id uint64) error {
	return s.Tx(func(tx *Scope) error {
		if err := PaperService.lockPaperCategory(tx, id); err != nil {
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

func (*paperService) SetCategories(s *Scope, paperIDs []uint64, categoryID uint64) error {
	if len(paperIDs) == 0 || len(paperIDs) > 100 {
		return invalid("请选择 1 至 100 份试卷")
	}
	return s.Tx(func(tx *Scope) error {
		p := tx.Q.Paper
		assignment := p.CategoryID.Null()
		if categoryID != 0 {
			if err := PaperService.lockPaperCategory(tx, categoryID); err != nil {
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
