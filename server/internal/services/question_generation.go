package services

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"learnify/server/internal/logging"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/questioncontent"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"
	"learnify/shared/question/answers"
	kind "learnify/shared/question/enums"
	gen "learnify/shared/questiongen"

	gormgen "gorm.io/gen"
	"gorm.io/gorm"
)

type StudioTurn struct {
	Prompt   string `json:"prompt"`
	Reply    string `json:"reply"`
	Files    string `json:"files"`
	Focus    string `json:"focus"`
	Revision *int   `json:"revision"`
}
type StudioDraft struct {
	Title string                  `json:"title"`
	Items []gen.Item              `json:"items"`
	Edits map[string]dto.Question `json:"edits,omitempty"`
}
type StudioView struct {
	ID uint64 `json:"id"`
	StudioDraft
	Revision  int          `json:"revision"`
	Status    string       `json:"status"`
	Turns     []StudioTurn `json:"turns,omitempty"`
	Sources   []string     `json:"sources,omitempty"`
	PaperID   *uint64      `json:"paperId,omitempty"`
	UpdatedAt time.Time    `json:"updatedAt"`
	ExpiresAt time.Time    `json:"expiresAt"`
}
type StudioAction struct {
	Revision   int           `json:"revision"`
	Restore    int           `json:"restore"`
	Title      string        `json:"title"`
	Key        string        `json:"key"`
	Points     int           `json:"points"`
	Question   *dto.Question `json:"question"`
	Item       *gen.Item     `json:"item"`
	Paper      bool          `json:"paper"`
	CategoryID *uint64       `json:"categoryId"`
}

func studioSummary(row *model.QuestionGeneration) StudioView {
	return StudioView{
		ID:          row.ID,
		StudioDraft: StudioDraft{Title: row.Title},
		Status:      row.Status,
		Revision:    row.Revision,
		PaperID:     row.PaperID,
		UpdatedAt:   row.UpdatedAt,
		ExpiresAt:   row.ExpiresAt,
	}
}

func (*questionService) Studios(s *Scope, page dto.PageQuery) (dto.PageResult[StudioView], error) {
	q := s.Q.QuestionGeneration
	rows, n, e := q.Where(q.CreatedBy.Eq(s.User), q.CleanedAt.IsNull(), q.ExpiresAt.Gt(time.Now())).
		Omit(q.Sources).
		Order(q.ID.Desc()).
		FindByPage(page.Offset(), page.PageSize)
	var views []StudioView
	for _, row := range rows {
		views = append(views, studioSummary(row))
	}
	return dto.NewPageResult(views, n), e
}

func (*questionService) studioRow(
	s *Scope,
	id uint64,
	write bool,
) (*model.QuestionGeneration, error) {
	q := s.Q.QuestionGeneration
	query := q.Where(
		q.ID.Eq(id),
		q.CreatedBy.Eq(s.User),
		q.ExpiresAt.Gt(time.Now()),
		q.CleanedAt.IsNull(),
	)
	if write {
		query = query.Clauses(lock)
	}
	row, e := query.First()
	if missing(e) {
		return nil, httpx.NewError(httpx.CodeNotFound, "出题记录不存在或已过期")
	}
	if e == nil && row.CourseBased {
		e = CheckPermission(s.DB, s.User, "course:manage")
	}
	return row, e
}

func (*questionService) studioDraft(
	s *Scope,
	row *model.QuestionGeneration,
	rev int,
) (StudioDraft, error) {
	var draft StudioDraft
	if rev == 0 {
		return StudioDraft{Title: row.Title, Items: []gen.Item{}}, nil
	}
	t := s.Q.QuestionGenerationTurn
	turn, e := t.Where(t.GenerationID.Eq(row.ID), t.Revision.Eq(rev)).First()
	if missing(e) {
		return draft, invalid("版本不存在")
	}
	if e != nil {
		return draft, e
	}
	e = json.Unmarshal([]byte(turn.Snapshot), &draft)
	return draft, e
}

func (*questionService) Studio(s *Scope, id uint64, rev int) (StudioView, error) {
	row, e := QuestionService.studioRow(s, id, false)
	if e != nil {
		return StudioView{}, e
	}
	v := studioSummary(row)
	if rev == 0 {
		rev = row.Revision
	}
	v.StudioDraft, e = QuestionService.studioDraft(s, row, rev)
	if e != nil {
		return v, e
	}
	var refs []struct {
		Name string `json:"name"`
	}
	if e = json.Unmarshal([]byte(row.Sources), &refs); e != nil {
		return v, e
	}
	for _, ref := range refs {
		v.Sources = append(v.Sources, ref.Name)
	}
	t := s.Q.QuestionGenerationTurn
	turns, e := t.Where(t.GenerationID.Eq(id)).Omit(t.Snapshot).Order(t.ID).Find()
	for _, a := range turns {
		v.Turns = append(
			v.Turns,
			StudioTurn{
				Prompt:   a.Prompt,
				Reply:    a.Reply,
				Focus:    a.Focus,
				Files:    a.Files,
				Revision: a.Revision,
			},
		)
	}
	return v, e
}

func jsonText(v any) string { b, _ := json.Marshal(v); return string(b) }

func (*questionService) saveStudio(
	s *Scope,
	row *model.QuestionGeneration,
	d StudioDraft,
	turn *model.QuestionGenerationTurn,
) error {
	row.Revision++
	row.Title = d.Title
	turn.Revision = ptr(row.Revision)
	turn.Snapshot = jsonText(d)
	if len(turn.Snapshot) > 1<<20 {
		return invalid("试卷内容过长，请减少题量")
	}
	q := s.Q.QuestionGenerationItem
	if _, e := q.Where(q.GenerationID.Eq(row.ID)).Delete(); e != nil {
		return e
	}
	items := make([]*model.QuestionGenerationItem, 0, len(d.Items))
	for i, it := range d.Items {
		items = append(
			items,
			&model.QuestionGenerationItem{
				GenerationID: row.ID,
				Position:     i + 1,
				ItemKey:      it.Key,
				Content:      jsonText(it),
			},
		)
	}
	if len(items) > 0 {
		if e := q.Create(items...); e != nil {
			return e
		}
	}
	return nil
}

func checkStudio(row *model.QuestionGeneration, rev int) error {
	if row.ActiveTaskID != nil || row.PublishedAt != nil || row.Revision != rev {
		return conflict("试卷正在生成、已入库或已更新，请刷新后重试")
	}
	return nil
}

func (*questionService) StudioAction(s *Scope, id uint64, op string, in StudioAction) error {
	return s.Tx(func(tx *Scope) error {
		row, e := QuestionService.studioRow(tx, id, true)
		if e != nil {
			return e
		}
		if op == "publish" && row.PublishedAt != nil {
			return nil
		}
		if e = checkStudio(row, in.Revision); e != nil {
			return e
		}
		if row.Revision == 0 {
			return invalid("请先生成试题")
		}
		if op == "publish" {
			return QuestionService.publishStudio(tx, row, in)
		}
		if in.Restore < 0 || in.Restore > row.Revision {
			return invalid("版本无效")
		}
		revision := row.Revision
		if in.Restore > 0 {
			revision = in.Restore
		}
		d, e := QuestionService.studioDraft(tx, row, revision)
		if e != nil {
			return e
		}
		turn := model.QuestionGenerationTurn{GenerationID: id, Reply: "已保存修改。"}
		switch {
		case in.Restore > 0:
			turn.Reply = fmt.Sprintf("已恢复版本 %d。", in.Restore)
		case in.Question != nil:
			index := slices.IndexFunc(d.Items, func(it gen.Item) bool { return it.Key == in.Key })
			if index < 0 {
				return invalid("未找到原题")
			}
			if err := QuestionService.editStudioQuestion(tx, &d, index, *in.Question, in.Points); err != nil {
				return err
			}
			turn.Focus = in.Key
		case in.Item != nil:
			it := in.Item
			if e = it.Validate(); e != nil {
				return invalid(e.Error())
			}
			for i, prev := range d.Items {
				if prev.Key != it.Key {
					continue
				}
				if it.Kind != prev.Kind {
					return invalid("题型不可直接修改")
				}
				it.Source, it.Quote, it.Page = prev.Source, prev.Quote, prev.Page
				it.Manual = prev.Manual || it.Stem != prev.Stem || it.Reference != prev.Reference ||
					it.Grading != prev.Grading ||
					it.Explanation != prev.Explanation ||
					!slices.Equal(it.Options, prev.Options) ||
					!slices.Equal(it.Correct, prev.Correct) ||
					!slices.EqualFunc(it.Blanks, prev.Blanks, func(a, b answers.BlankSetting) bool {
						return a.Answer == b.Answer && slices.Equal(a.Alternatives, b.Alternatives)
					})
				if _, edited := d.Edits[it.Key]; edited {
					// Older clients send the entire plain item when toggling adoption.
					excluded := it.Excluded
					*it = prev
					it.Excluded = excluded
				}
				if it.Excluded {
					it.Issue = prev.Issue
				} else {
					it.Issue = ""
				}
				d.Items[i] = *it
				turn.Focus = it.Key
				break
			}
			if turn.Focus == "" {
				return invalid("未找到原题")
			}
		case strings.TrimSpace(in.Title) != "" && len([]rune(in.Title)) <= 120:
			d.Title = strings.TrimSpace(in.Title)
		default:
			return invalid("请检查修改内容")
		}
		if e = QuestionService.saveStudio(tx, row, d, &turn); e != nil {
			return e
		}
		if e = tx.Q.QuestionGenerationTurn.Create(&turn); e != nil {
			return e
		}
		q := tx.Q.QuestionGeneration
		_, e = q.Where(q.ID.Eq(id)).
			UpdateSimple(q.Title.Value(row.Title), q.Revision.Value(row.Revision), q.Status.Value("review"), q.ExpiresAt.Value(importExpiry()))
		return e
	})
}

func studioQuestion(it gen.Item) dto.Question {
	q := dto.Question{
		Kind:        it.Kind,
		Stem:        questioncontent.FormattedText(it.Stem),
		Explanation: questioncontent.FormattedText(it.Explanation),
	}
	switch it.Kind {
	case kind.QuestionKindEssay:
		q.AnswerKey.Reference = questioncontent.FormattedText(it.Reference)
		q.GradingNotes = questioncontent.FormattedText(it.Grading)
	case kind.QuestionKindFillBlank:
		q.Stem = questioncontent.FormattedBlankStem(it.Stem)
		q.AnswerKey.Blanks = dto.BlankSettings{}
		for i, b := range it.Blanks {
			if b.Alternatives == nil {
				b.Alternatives = []string{}
			}
			q.AnswerKey.Blanks[questioncontent.BlankID(i+1)] = b
		}
	default:
		for i, opt := range it.Options {
			q.Options = append(
				q.Options,
				dto.Choice{ClientID: uint64(i + 1), Content: questioncontent.FormattedText(opt)},
			)
		}
		for _, id := range it.Correct {
			q.AnswerKey.OptionIDs = append(q.AnswerKey.OptionIDs, uint64(id))
		}
	}
	return q
}

func (*questionService) publishStudio(
	s *Scope,
	row *model.QuestionGeneration,
	in StudioAction,
) error {
	if e := lockOrganizationTreeWrites(s); e != nil {
		return e
	}
	q := s.Q.QuestionGenerationItem
	items, e := q.Where(q.GenerationID.Eq(row.ID)).Order(q.Position).Find()
	if e != nil {
		return e
	}
	draft, e := QuestionService.studioDraft(s, row, row.Revision)
	if e != nil {
		return e
	}
	paper := dto.Material{NamedItem: dto.NamedItem{Name: row.Title}, CategoryID: in.CategoryID}
	for _, item := range items {
		var it gen.Item
		if e = json.Unmarshal([]byte(item.Content), &it); e != nil {
			return e
		}
		if it.Excluded {
			continue
		}
		if it.Validate() != nil || it.Issue != "" {
			return invalid("请先核对试题")
		}
		question, edited := draft.Edits[it.Key]
		if edited {
			question = newImportQuestion(question)
		} else {
			question = studioQuestion(it)
		}
		if question.KnowledgePointIDs == nil && it.Topic != "" {
			k := s.Q.KnowledgePoint
			points, err := k.Where(k.Name.Eq(it.Topic)).Limit(2).Find()
			if err != nil {
				return err
			}
			if len(points) == 1 {
				question.KnowledgePointIDs = []uint64{points[0].ID}
			}
		}
		var id string
		if e = QuestionService.writeQuestion(s, question, &id); e != nil {
			return e
		}
		if _, e = q.Where(q.ID.Eq(item.ID)).UpdateSimple(q.QuestionID.Value(id)); e != nil {
			return e
		}
		paper.Items = append(paper.Items, dto.MaterialItem{QuestionID: id, Points: it.Points})
	}
	if len(paper.Items) == 0 {
		return invalid("请至少采用一道试题")
	}
	if in.Paper {
		var id uint64
		if e = PaperService.writePaper(s, paper, &id); e != nil {
			return e
		}
		row.PaperID = &id
	}
	row.Status = "published"
	row.PublishedAt = ptr(time.Now())
	g := s.Q.QuestionGeneration
	_, e = g.Where(g.ID.Eq(row.ID)).Updates(row)
	return e
}

// The generic task sweeper also closes expired jobs which no worker claimed.
func CleanupQuestionStudios(ctx context.Context, db *gorm.DB) error {
	ctx = logging.PrivateSQL(ctx)
	q := repositories.Use(db.WithContext(ctx))
	g, t := q.QuestionGeneration, q.AITask
	if _, e := g.Where(g.ActiveTaskID.IsNotNull(), gormgen.Exists(t.Where(t.ID.EqCol(g.ActiveTaskID), t.OrganizationID.EqCol(g.OrganizationID), t.Status.Eq("cancelled")))).UpdateSimple(g.Status.Value("failed"), g.ActiveTaskID.Null()); e != nil {
		return e
	}
	rows, e := g.Where(g.ExpiresAt.Lte(time.Now()), g.CleanedAt.IsNull(), g.ActiveTaskID.IsNull()).
		Select(g.ID, g.OrganizationID).
		Limit(100).
		Find()
	if e != nil {
		return e
	}
	for _, r := range rows {
		s := NewScope(tenant.DB(db, tenant.WithOrganization(ctx, r.OrganizationID)), "")
		if e = s.Tx(func(tx *Scope) error {
			a, b, c := tx.Q.QuestionGeneration, tx.Q.QuestionGenerationTurn, tx.Q.QuestionGenerationItem
			row, err := a.Clauses(lock).Where(a.ID.Eq(r.ID), a.ExpiresAt.Lte(time.Now()), a.CleanedAt.IsNull(), a.ActiveTaskID.IsNull()).First()
			if missing(err) {
				return nil
			}
			if err != nil {
				return err
			}
			var sources []studioSource
			if err = json.Unmarshal([]byte(row.Sources), &sources); err != nil {
				return err
			}
			if err = QuestionService.discardSources(tx, sources); err != nil {
				return err
			}
			if _, err = b.Where(b.GenerationID.Eq(row.ID)).Delete(); err != nil {
				return err
			}
			if _, err = c.Where(c.GenerationID.Eq(row.ID), c.QuestionID.IsNull()).Delete(); err != nil {
				return err
			}
			if _, err = c.Where(c.GenerationID.Eq(row.ID)).UpdateSimple(c.Content.Value("{}")); err != nil {
				return err
			}
			if row.PublishedAt == nil {
				row.Status = "expired"
			}
			_, err = a.Where(a.ID.Eq(row.ID)).UpdateSimple(a.Sources.Value("[]"), a.CleanedAt.Value(time.Now()), a.Status.Value(row.Status))
			return err
		}); e != nil {
			return e
		}
	}
	return nil
}
