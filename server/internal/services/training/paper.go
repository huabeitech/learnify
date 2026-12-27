package training

import (
	"strings"
	"time"

	"gorm.io/gen"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

type paperDetailLevel int

const (
	paperSummary paperDetailLevel = iota
	paperQuestions
	paperQuestionsWithAnswers
)

func (s *Scope) visiblePapers(keyword string) repositories.IPaperDo {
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

func (*trainingService) Papers(
	s *Scope,
	page dto.PageQuery,
	keyword string,
) (dto.PageResult[dto.Material], error) {
	return TrainingService.PagePapers(s, page, keyword, nil)
}

func (*trainingService) PagePapers(
	s *Scope,
	page dto.PageQuery,
	keyword string,
	categoryID *uint64,
) (dto.PageResult[dto.Material], error) {
	material := s.Q.Paper
	query := s.visiblePapers(keyword)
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
	items, err := s.renderPapers(rows, paperSummary)
	return dto.NewPageResult(items, total), err
}

func (*trainingService) Paper(s *Scope, id uint64, includeAnswers bool) (dto.Material, error) {
	paper := s.Q.Paper
	row, err := paper.Where(paper.ID.Eq(id), paper.PublishedVersionID.IsNotNull()).First()
	if err != nil {
		return dto.Material{}, err
	}
	level := paperQuestions
	if includeAnswers {
		level = paperQuestionsWithAnswers
	}
	items, err := s.renderPapers([]*model.Paper{row}, level)
	if err != nil {
		return dto.Material{}, err
	}
	return items[0], nil
}

func (s *Scope) renderPapers(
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

func (*trainingService) SavePaper(s *Scope, in dto.Material) error {
	return s.Tx(func(tx *Scope) error { return tx.writePaper(in, nil) })
}

func (s *Scope) writePaper(in dto.Material, savedID *uint64) error {
	if strings.TrimSpace(in.Name) == "" || len(in.Items) == 0 || len(in.Items) > 1000 {
		return invalid("请填写名称并选取 1 至 1000 项内容")
	}
	q := s.Q
	r := &model.Paper{OwnerID: s.User}
	version := 1
	if in.ID == 0 {
		if in.CategoryID != nil {
			if err := s.lockPaperCategory(*in.CategoryID); err != nil {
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
		if item.Points < 1 || item.Points > 100000 {
			return invalid("每题分值须为 1 至 100000 的整数")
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
