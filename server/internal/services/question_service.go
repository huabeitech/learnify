package services

import (
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"

	"gorm.io/gen"
	"gorm.io/gen/field"
)

var QuestionService = &questionService{}

type questionService struct{}

func (*questionService) Source(s *Scope, id string) (dto.Question, error) {
	q := s.Q.Question
	row, err := q.Where(q.ID.Eq(id)).First()
	if missing(err) {
		return dto.Question{}, httpx.NewError(httpx.CodeNotFound, "试题不存在")
	}
	if err != nil {
		return dto.Question{}, err
	}
	items, err := QuestionService.renderQuestions(s, []*model.Question{row})
	if err != nil {
		return dto.Question{}, err
	}
	return items[0], nil
}

func (*questionService) List(
	s *Scope,
	kind qkind.QuestionKind,
	pointID uint64,
) ([]dto.Question, error) {
	query, err := QuestionService.questionQuery(s, kind, pointID, "")
	if err != nil {
		return nil, err
	}
	rows, err := query.Find()
	if err != nil {
		return nil, err
	}
	return QuestionService.renderQuestions(s, rows)
}

func (*questionService) Page(
	s *Scope,
	page dto.PageQuery,
	kind qkind.QuestionKind,
	pointID uint64,
	keyword string,
) (dto.PageResult[dto.Question], error) {
	query, err := QuestionService.questionQuery(s, kind, pointID, keyword)
	if err != nil {
		return dto.PageResult[dto.Question]{}, err
	}
	rows, total, err := query.FindByPage(page.Offset(), page.PageSize)
	if err != nil {
		return dto.PageResult[dto.Question]{}, err
	}
	items, err := QuestionService.renderQuestions(s, rows)
	return dto.NewPageResult(items, total), err
}

func (*questionService) questionQuery(
	s *Scope,
	kind qkind.QuestionKind,
	pointID uint64,
	keyword string,
) (repositories.IQuestionDo, error) {
	if kind != "" && !qkind.IsValidQuestionKind(string(kind)) {
		return nil, invalid("未知题型")
	}
	q := s.Q.Question
	query := q.Order(q.ID.Desc())
	if kind != "" {
		query = query.Where(q.Kind.Eq(string(kind)))
	}
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		query = query.Where(
			repositories.SearchContains(QuestionService.questionSearchText(s), keyword),
		)
	}
	if pointID != 0 {
		subtree, err := QuestionService.knowledgePointSubtree(s, pointID)
		if err != nil {
			return nil, err
		}
		points := slices.Collect(maps.Keys(subtree))
		link := s.Q.QuestionKnowledgePoint
		query = query.Where(gen.Exists(link.Where(link.QuestionID.EqCol(q.ID),
			link.OrganizationID.EqCol(q.OrganizationID), link.KnowledgePointID.In(points...))))
	}
	return query, nil
}

// Search visible node values without matching schema keys or formatting marks.
func (*questionService) questionSearchText(s *Scope) field.Expr {
	expression := `(select string_agg(coalesce(n->>'text', n->'attrs'->>'latex'), '' order by ord)
      from jsonb_path_query(?, 'strict $.doc.**') with ordinality as nodes(n,ord))`
	if s.DB.Name() == "sqlite" {
		expression = `(select group_concat(value,'') from json_tree(?) where key in ('text','latex') and type='text')`
	}
	return field.NewUnsafeFieldRaw(expression, s.Q.Question.Stem.RawExpr())
}

func (*questionService) renderQuestions(s *Scope, rows []*model.Question) ([]dto.Question, error) {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	pointIDsByQuestion, err := QuestionService.questionKnowledgePointIDs(s, ids)
	if err != nil {
		return nil, err
	}
	out := make([]dto.Question, 0, len(rows))
	if len(ids) == 0 {
		return out, nil
	}
	o := s.Q.QuestionOption
	options, err := o.Where(o.QuestionID.In(ids...)).Order(o.QuestionID, o.Position).Find()
	if err != nil {
		return nil, err
	}
	choices := map[string][]dto.Choice{}
	for _, option := range options {
		choices[option.QuestionID] = append(
			choices[option.QuestionID],
			dto.Choice{
				ID:      option.ID,
				Content: questioncontent.Document(option.Content),
			},
		)
	}
	for _, r := range rows {
		var ids []string
		if r.Kind == qkind.QuestionKindFillBlank {
			ids = questioncontent.Document(r.Stem).BlankIDs()
		}
		out = append(
			out,
			dto.Question{
				AnswerKey:         r.AnswerKey,
				AllowShuffle:      r.AllowShuffle,
				GradingNotes:      questioncontent.Document(r.GradingNotes),
				BlankIDs:          ids,
				ID:                r.ID,
				UpdatedAt:         r.UpdatedAt,
				Stem:              questioncontent.Document(r.Stem),
				Kind:              r.Kind,
				Explanation:       questioncontent.Document(r.Explanation),
				Options:           append([]dto.Choice{}, choices[r.ID]...),
				KnowledgePointIDs: append([]uint64{}, pointIDsByQuestion[r.ID]...),
			},
		)
	}
	return out, nil
}

func (*questionService) Save(s *Scope, inputs []dto.Question) error {
	if len(inputs) == 0 || len(inputs) > 500 {
		return invalid("每次提交 1 至 500 题")
	}
	return s.Tx(func(s *Scope) error {
		if slices.ContainsFunc(
			inputs,
			func(in dto.Question) bool { return in.KnowledgePointIDs != nil },
		) {
			if err := lockOrganizationTreeWrites(s); err != nil {
				return err
			}
		}
		for _, in := range inputs {
			if err := QuestionService.writeQuestion(s, in, nil); err != nil {
				return err
			}
		}
		return nil
	})
}

func validateQuestion(in *dto.Question) error {
	if strings.TrimSpace(in.Stem.Text()) == "" {
		return invalid("请填写题干")
	}
	if len(in.Explanation.BlankIDs()) > 0 {
		return invalid("解析中不能包含作答空位")
	}
	if in.Kind != qkind.QuestionKindEssay &&
		(in.AnswerKey.Reference != "" || in.GradingNotes != "") {
		return invalid("仅问答题可以设置参考答案和评分要点")
	}
	if in.AnswerKey.OptionIDs != nil &&
		(in.Kind == qkind.QuestionKindEssay || in.Kind == qkind.QuestionKindFillBlank) {
		return invalid("当前题型不能设置选项答案")
	}
	ids := in.Stem.BlankIDs()
	if in.Kind == qkind.QuestionKindFillBlank {
		if len(in.Options) != 0 {
			return invalid("填空题不能包含选项")
		}
		return normalizeBlankSettings(ids, &in.AnswerKey)
	}

	if len(ids) != 0 || in.AnswerKey.Blanks != nil {
		return invalid("当前题型不能包含空位或填空答案")
	}
	if in.Kind == qkind.QuestionKindEssay {
		if len(in.Options) != 0 {
			return invalid("问答题不能包含选项")
		}
		if len(in.AnswerKey.Reference.BlankIDs()) != 0 || len(in.GradingNotes.BlankIDs()) != 0 {
			return invalid("问答题的参考答案和评分要点不能包含作答空位")
		}
		return nil
	}
	if len(in.Options) < 2 || len(in.Options) > 26 {
		return invalid("请核对选项数量")
	}
	refs := map[uint64]bool{}
	count := len(in.AnswerKey.OptionIDs)
	for _, o := range in.Options {
		if len(o.Content.BlankIDs()) > 0 {
			return invalid("选项中不能包含作答空位")
		}
		if strings.TrimSpace(o.Content.Text()) == "" {
			return invalid("选项内容不能为空")
		}
		ref := o.ID
		if o.ClientID != 0 {
			if ref != 0 {
				return invalid("选项标识无效")
			}
			ref = o.ClientID
		}
		if ref != 0 {
			if refs[ref] {
				return invalid("选项标识重复")
			}
			refs[ref] = true
		}
	}
	for _, id := range in.AnswerKey.OptionIDs {
		if !refs[id] {
			return invalid("正确选项不存在或重复")
		}
		delete(refs, id)
	}
	switch in.Kind {
	case qkind.QuestionKindSingleChoice, qkind.QuestionKindTrueFalse:
		if count > 1 {
			return invalid("请选择一个正确答案")
		}
	case qkind.QuestionKindMultipleChoice:
		if count == 1 {
			return invalid("至少选择两个正确答案")
		}
	default:
		return invalid("未知题型")
	}
	return nil
}

func (*questionService) writeQuestion(s *Scope, in dto.Question, savedID *string) error {
	if err := validateQuestion(&in); err != nil {
		return err
	}
	q := s.Q
	if in.Explanation == "" {
		in.Explanation = questioncontent.FromText("")
	}
	if strings.TrimSpace(in.GradingNotes.Text()) == "" {
		in.GradingNotes = ""
	}
	if strings.TrimSpace(in.AnswerKey.Reference.Text()) == "" {
		in.AnswerKey.Reference = ""
	}
	item := &model.Question{
		AllowShuffle: in.AllowShuffle &&
			(in.Kind == qkind.QuestionKindSingleChoice || in.Kind == qkind.QuestionKindMultipleChoice),
		AnswerKey:    in.AnswerKey,
		GradingNotes: string(in.GradingNotes),
		CreatedBy:    s.User,
		EditedBy:     s.User,
		Kind:         in.Kind,
		Stem:         string(in.Stem),
		Explanation:  string(in.Explanation),
	}
	existing := map[uint64]bool{}
	if in.ID == "" {
		if err := q.Question.Create(item); err != nil {
			return err
		}
	} else {
		id, err := httpx.ParseUUID(in.ID)
		if err != nil {
			return err
		}
		row, err := q.Question.Clauses(lock).Where(q.Question.ID.Eq(id)).First()
		if err != nil {
			return err
		}
		if !row.UpdatedAt.Equal(in.UpdatedAt) {
			return conflict("试题已更新，请刷新")
		}
		item.ID = row.ID
		if _, err = q.Question.Where(q.Question.ID.Eq(row.ID)).UpdateSimple(
			q.Question.Kind.Value(string(in.Kind)), q.Question.AllowShuffle.Value(item.AllowShuffle),
			q.Question.Stem.Value(string(in.Stem)), q.Question.Explanation.Value(string(in.Explanation)),
			nullableDocument(q.Question.GradingNotes, in.GradingNotes),
			q.Question.EditedBy.Value(s.User),
		); err != nil {
			return err
		}
		options, err := q.QuestionOption.Where(q.QuestionOption.QuestionID.Eq(row.ID)).Find()
		if err != nil {
			return err
		}
		for _, o := range options {
			existing[o.ID] = true
		}
		if _, err = q.QuestionOption.Where(q.QuestionOption.QuestionID.Eq(row.ID)).Delete(); err != nil {
			return err
		}
	}
	resolved := make(map[uint64]uint64, len(in.Options))
	for i, o := range in.Options {
		if o.ID != 0 && !existing[o.ID] {
			return invalid("选项已变更")
		}
		delete(existing, o.ID)
		option := &model.QuestionOption{
			ID:         o.ID,
			QuestionID: item.ID,
			Position:   i + 1,
			Content:    string(o.Content),
		}
		if err := q.QuestionOption.Create(option); err != nil {
			return err
		}
		ref := o.ID
		if ref == 0 {
			ref = o.ClientID
		}
		resolved[ref] = option.ID
	}
	key := in.AnswerKey
	key.OptionIDs = slices.Clone(key.OptionIDs)
	for i, id := range key.OptionIDs {
		key.OptionIDs[i] = resolved[id]
	}
	slices.Sort(key.OptionIDs)
	if _, err := q.Question.Where(q.Question.ID.Eq(item.ID)).UpdateSimple(q.Question.AnswerKey.Value(key)); err != nil {
		return err
	}
	if in.KnowledgePointIDs != nil {
		if err := QuestionService.replaceQuestionKnowledgePoints(s, item.ID, in.KnowledgePointIDs); err != nil {
			return err
		}
	}
	if savedID != nil {
		*savedID = item.ID
	}
	return nil
}

func nullableDocument(column field.String, doc questioncontent.Document) field.AssignExpr {
	if doc == "" {
		return column.Null()
	}
	return column.Value(string(doc))
}

// ImportQuestion serializes imports for an organization so simultaneous uploads
// cannot both insert the same question.
func (*questionService) Import(s *Scope, in dto.Question) error {
	return s.Tx(func(tx *Scope) error {
		if e := lockOrganizationTreeWrites(tx); e != nil {
			return e
		}
		q := tx.Q
		rows, e := q.Question.Where(q.Question.Kind.Eq(string(in.Kind)), q.Question.Stem.Eq(string(in.Stem))).
			Find()
		if e != nil {
			return e
		}
		for _, row := range rows {
			options, e := q.QuestionOption.Where(q.QuestionOption.QuestionID.Eq(row.ID)).
				Order(q.QuestionOption.Position).
				Find()
			if e != nil {
				return e
			}
			if len(options) != len(in.Options) {
				continue
			}
			same := true
			for i, option := range options {
				if questioncontent.Document(option.Content).Text() != in.Options[i].Content.Text() {
					same = false
					break
				}
			}
			if same {
				return invalid("题库中已有相同题型、题干和选项的试题")
			}
		}
		return QuestionService.writeQuestion(tx, in, nil)
	})
}

func (*questionService) replaceQuestionKnowledgePoints(
	s *Scope,
	questionID string,
	ids []uint64,
) error {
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

func (*questionService) questionKnowledgePointIDs(
	s *Scope,
	questionIDs []string,
) (map[string][]uint64, error) {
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

func (*questionService) knowledgePointSubtree(s *Scope, id uint64) (map[uint64]bool, error) {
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
