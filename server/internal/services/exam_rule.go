package services

import (
	"fmt"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

const examQuestionLimit = 1000
const examPointsLimit = 100000

func examDraftRule(in dto.ExamRuleInput) (dto.ExamRuleConfig, error) {
	if in.RuleType == nil {
		return dto.ExamRuleConfig{}, nil
	}
	switch *in.RuleType {
	case enums.ExamRuleTypeFixedPaper:
		return dto.ExamRuleConfig{
			PaperID:        in.Config.PaperID,
			PaperVersionID: in.Config.PaperVersionID,
		}, nil
	case enums.ExamRuleTypeRandomRules:
		if len(in.Config.Groups) > examQuestionLimit {
			return dto.ExamRuleConfig{}, invalid("抽题组数超出限制")
		}
		groups := make([]dto.ExamRuleGroup, len(in.Config.Groups))
		ids := map[int]bool{}
		for i, group := range in.Config.Groups {
			if group.ID < 1 || group.ID > 2147483647 || ids[group.ID] {
				return dto.ExamRuleConfig{}, invalid("抽题组 ID 无效或重复")
			}
			if group.QuestionKind != "" && !qkind.IsValidQuestionKind(string(group.QuestionKind)) {
				return dto.ExamRuleConfig{}, invalid(fmt.Sprintf("第 %d 组题型无效", i+1))
			}
			if group.QuestionCount < 0 || group.QuestionCount > examQuestionLimit ||
				group.PointsPerQuestion < 0 || group.PointsPerQuestion > examPointsLimit {
				return dto.ExamRuleConfig{}, invalid(fmt.Sprintf("第 %d 组题数或分值超出范围", i+1))
			}
			ids[group.ID] = true
			group.KnowledgePointName = ""
			group.IncludeDescendants = group.KnowledgePointID != 0 && group.IncludeDescendants
			groups[i] = group
		}
		return dto.ExamRuleConfig{Groups: groups}, nil
	default:
		return dto.ExamRuleConfig{}, invalid("出题方式无效")
	}
}

func (*examService) CheckRule(s *Scope, in dto.ExamRuleInput) (dto.ExamRuleCheck, error) {
	check, _, err := ExamService.buildExamSources(s, "", in)
	return check, err
}

func (*examService) buildExamSources(
	s *Scope,
	examID string, in dto.ExamRuleInput,
) (dto.ExamRuleCheck, []*model.ExamSourceQuestion, error) {
	config, err := examDraftRule(in)
	out := dto.ExamRuleCheck{Config: config, Groups: []dto.ExamGroupCheck{}}
	if err != nil {
		return out, nil, err
	}
	if in.RuleType == nil {
		return out, nil, invalid("请选择出题方式")
	}
	if *in.RuleType == enums.ExamRuleTypeFixedPaper {
		return ExamService.fixedExamSources(s, examID, out, in.AIGrading)
	}
	return ExamService.randomExamSources(s, examID, out, in.AIGrading)
}

func (*examService) examPaperVersion(s *Scope, id uint64) (*model.PaperVersion, error) {
	if id == 0 {
		return nil, invalid("请选择已有试卷")
	}
	p, v := s.Q.Paper, s.Q.PaperVersion
	paper, err := p.Where(p.ID.Eq(id), p.PublishedVersionID.IsNotNull()).First()
	if missing(err) {
		return nil, invalid("所选试卷不存在或未发布")
	}
	if err != nil {
		return nil, err
	}
	version, err := v.Where(v.PaperID.Eq(id), v.ID.Eq(*paper.PublishedVersionID), v.PublishedAt.IsNotNull()).
		First()
	if missing(err) {
		return nil, invalid("所选试卷没有可用的发布版本")
	}
	return version, err
}

func (*examService) PaperOption(s *Scope, id uint64) (dto.ExamPaperOption, error) {
	version, err := ExamService.examPaperVersion(s, id)
	if err != nil {
		return dto.ExamPaperOption{}, err
	}
	paper, err := PaperService.Get(s, id, false)
	if err == nil && paper.VersionID != version.ID {
		return dto.ExamPaperOption{}, conflict("试卷版本已更新，请重新选择")
	}
	return dto.ExamPaperOption{Material: paper, VersionNo: version.VersionNo}, err
}

func awardsCreditForResponse(question *model.Question) bool {
	return question.Kind != qkind.QuestionKindEssay &&
		!hasObjectiveKey(question.Kind, question.AnswerKey)
}

func (*examService) fixedExamSources(
	s *Scope,
	examID string,
	out dto.ExamRuleCheck, ai bool,
) (dto.ExamRuleCheck, []*model.ExamSourceQuestion, error) {
	version, err := ExamService.examPaperVersion(s, out.Config.PaperID)
	if err != nil {
		return out, nil, err
	}
	if out.Config.PaperVersionID != 0 && version.ID != out.Config.PaperVersionID {
		return out, nil, conflict("试卷版本已更新，请重新选择")
	}
	out.Config.PaperTitle = version.Title
	out.Config.PaperVersionID = version.ID
	out.Config.PaperVersionNo = version.VersionNo
	query := s.Q.PaperItem
	items, err := query.Where(query.PaperVersionID.Eq(version.ID)).Order(query.Position).Find()
	if err != nil {
		return out, nil, err
	}
	if len(items) == 0 || len(items) > examQuestionLimit {
		return out, nil, invalid("试卷须包含 1 至 1000 道题")
	}
	ids := make([]string, 0, len(items))
	itemByQuestion := make(map[string]*model.PaperItem, len(items))
	for _, item := range items {
		if item.Points < 1 || item.Points > examPointsLimit {
			return out, nil, invalid("来源试卷的题目分值超出范围")
		}
		ids = append(ids, item.QuestionID)
		itemByQuestion[item.QuestionID] = item
		if ai && item.DefaultPoints {
			item.Points = 0
			out.UnscoredCount++
		}
		out.TotalScore += item.Points
	}
	out.QuestionCount, out.Matched = len(ids), len(ids)
	questions := s.Q.Question
	rows, err := questions.Where(questions.ID.In(ids...)).Find()
	if err != nil {
		return out, nil, err
	}
	if len(rows) != len(items) {
		return out, nil, invalid("来源试卷包含重复或已不存在的题目")
	}
	for _, row := range rows {
		if row.AllowShuffle {
			out.ShuffleEligible++
		}
		if row.Kind == qkind.QuestionKindEssay {
			out.EssayCount++
		}
		if awardsCreditForResponse(row) {
			out.UnkeyedObjectiveCount++
			out.UnkeyedObjectivePoints += itemByQuestion[row.ID].Points
		}
	}
	if examID == "" {
		return out, nil, nil
	}
	points, err := ExamService.examKnowledgePoints(s)
	if err != nil {
		return out, nil, err
	}
	links, err := ExamService.examQuestionPoints(s, ids)
	if err != nil {
		return out, nil, err
	}
	frozen, err := ExamService.freezeExamQuestions(s, examID, rows, links, points, nil)
	if err != nil {
		return out, nil, err
	}
	for _, row := range frozen {
		item := itemByQuestion[row.QuestionID]
		row.PaperItemID, row.PaperItemPosition, row.PaperItemPoints = &item.ID, &item.Position, &item.Points
	}
	return out, frozen, nil
}

func (*examService) examKnowledgePoints(s *Scope) (map[uint64]*model.KnowledgePoint, error) {
	rows, err := s.Q.KnowledgePoint.Find()
	out := make(map[uint64]*model.KnowledgePoint, len(rows))
	for _, row := range rows {
		out[row.ID] = row
	}
	return out, err
}

func (*examService) examQuestionPoints(s *Scope, ids []string) (map[string][]uint64, error) {
	result := make(map[string][]uint64)
	for offset := 0; offset < len(ids); offset += 1000 {
		batch, err := QuestionService.questionKnowledgePointIDs(
			s,
			ids[offset:min(offset+1000, len(ids))],
		)
		if err != nil {
			return nil, err
		}
		for id, points := range batch {
			result[id] = points
		}
	}
	return result, nil
}

func (*examService) randomExamSources(
	s *Scope,
	examID string,
	out dto.ExamRuleCheck, ai bool,
) (dto.ExamRuleCheck, []*model.ExamSourceQuestion, error) {
	groups := out.Config.Groups
	if len(groups) == 0 {
		return out, nil, invalid("请添加至少一组抽题规则")
	}
	points, err := ExamService.examKnowledgePoints(s)
	if err != nil {
		return out, nil, err
	}
	allowed := make([]map[uint64]bool, len(groups))
	children := make(map[uint64][]uint64)
	for _, point := range points {
		if point.ParentID != nil {
			children[*point.ParentID] = append(children[*point.ParentID], point.ID)
		}
	}
	limits := make([]int, len(groups))
	for i := range groups {
		group := &groups[i]
		if (group.QuestionKind == "" && group.KnowledgePointID == 0) || group.QuestionCount < 1 ||
			(!ai && group.PointsPerQuestion < 1) {
			return out, nil, invalid(fmt.Sprintf("请完善第 %d 组的筛选条件、题数和每题分值", i+1))
		}
		limits[i] = group.QuestionCount
		out.QuestionCount += group.QuestionCount
		if group.PointsPerQuestion == 0 {
			out.UnscoredCount += group.QuestionCount
		}
		out.TotalScore += group.QuestionCount * group.PointsPerQuestion
		if group.KnowledgePointID == 0 {
			continue
		}
		point := points[group.KnowledgePointID]
		if point == nil {
			return out, nil, invalid(fmt.Sprintf("第 %d 组知识点不存在", i+1))
		}
		group.KnowledgePointName = point.Name
		allowed[i] = map[uint64]bool{}
		queue := []uint64{point.ID}
		for len(queue) > 0 {
			id := queue[0]
			queue = queue[1:]
			if allowed[i][id] {
				continue
			}
			allowed[i][id] = true
			if group.IncludeDescendants {
				queue = append(queue, children[id]...)
			}
		}
	}
	if out.QuestionCount > examQuestionLimit {
		return out, nil, invalid("一份试卷最多包含 1000 道题")
	}
	q := s.Q.Question
	query := q.Where(
		q.Kind.In(
			string(qkind.QuestionKindSingleChoice),
			string(qkind.QuestionKindMultipleChoice),
			string(qkind.QuestionKindTrueFalse),
			string(qkind.QuestionKindFillBlank),
			string(qkind.QuestionKindEssay),
		),
	)
	if examID == "" {
		query = query.Select(q.ID, q.Kind, q.AnswerKey, q.AllowShuffle)
	}
	rows, err := query.Order(q.ID).Find()
	if err != nil {
		return out, nil, err
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	links, err := ExamService.examQuestionPoints(s, ids)
	if err != nil {
		return out, nil, err
	}
	candidates := make([][]string, len(groups))
	matches := make(map[string][]dto.ExamRuleMatch)
	matchedRows := make([]*model.Question, 0)
	for _, row := range rows {
		for i, group := range groups {
			if group.QuestionKind != "" && row.Kind != group.QuestionKind {
				continue
			}
			pointIDs := []uint64{}
			if allowed[i] != nil {
				for _, id := range links[row.ID] {
					if allowed[i][id] {
						pointIDs = append(pointIDs, id)
					}
				}
				if len(pointIDs) == 0 {
					continue
				}
			}
			candidates[i] = append(candidates[i], row.ID)
			matches[row.ID] = append(
				matches[row.ID],
				dto.ExamRuleMatch{GroupID: group.ID, MatchedKnowledgePointIDs: pointIDs},
			)
		}
		if len(matches[row.ID]) > 0 {
			matchedRows = append(matchedRows, row)
			if row.AllowShuffle {
				out.ShuffleEligible++
			}
			if row.Kind == qkind.QuestionKindEssay {
				out.EssayCount++
			}
			if awardsCreditForResponse(row) {
				out.UnkeyedObjectiveCount++
			}
		}
	}
	_, matched := matchExamGroups(candidates, limits)
	for i, group := range groups {
		out.Groups = append(
			out.Groups,
			dto.ExamGroupCheck{ID: group.ID, Candidates: len(candidates[i]), Matched: matched[i]},
		)
		out.Matched += matched[i]
	}
	if examID == "" || out.Matched != out.QuestionCount {
		return out, nil, nil
	}
	frozen, err := ExamService.freezeExamQuestions(s, examID, matchedRows, links, points, matches)
	return out, frozen, err
}

// Each augmenting path moves previously assigned questions between groups until
// it finds a free question. Each question can fill at most one seat on the paper.
func matchExamGroups[T comparable](candidates [][]T, limits []int) (map[T]int, []int) {
	owner := make(map[T]int)
	totals := make([]int, len(limits))
	var augment func(int, []bool) bool
	augment = func(group int, seen []bool) bool {
		if seen[group] {
			return false
		}
		seen[group] = true
		for _, id := range candidates[group] {
			current, assigned := owner[id]
			if !assigned || (current != group && augment(current, seen)) {
				owner[id] = group
				return true
			}
		}
		return false
	}
	for group, limit := range limits {
		for totals[group] < limit && augment(group, make([]bool, len(limits))) {
			totals[group]++
		}
	}
	return owner, totals
}

func (*examService) freezeExamQuestions(
	s *Scope,
	examID string, rows []*model.Question, links map[string][]uint64,
	points map[uint64]*model.KnowledgePoint, matches map[string][]dto.ExamRuleMatch,
) ([]*model.ExamSourceQuestion, error) {
	options := make(map[string][]*model.QuestionOption)
	q := s.Q.QuestionOption
	for offset := 0; offset < len(rows); offset += 1000 {
		ids := make([]string, 0, 1000)
		for _, row := range rows[offset:min(offset+1000, len(rows))] {
			ids = append(ids, row.ID)
		}
		batch, err := q.Where(q.QuestionID.In(ids...)).Order(q.Position, q.ID).Find()
		if err != nil {
			return nil, err
		}
		for _, option := range batch {
			options[option.QuestionID] = append(options[option.QuestionID], option)
		}
	}
	result := make([]*model.ExamSourceQuestion, 0, len(rows))
	for _, row := range rows {
		content := dto.ExamQuestionContent{
			AllowShuffle: row.AllowShuffle,
			Kind:         row.Kind,
			Stem:         questioncontent.Document(row.Stem),
			Explanation:  questioncontent.Document(row.Explanation),
			Options:      []dto.Choice{},
			AnswerKey:    row.AnswerKey,
		}
		for _, option := range options[row.ID] {
			content.Options = append(
				content.Options,
				dto.Choice{ID: option.ID, Content: questioncontent.Document(option.Content)},
			)
		}
		if row.Kind == qkind.QuestionKindFillBlank {
			content.BlankIDs = content.Stem.BlankIDs()
			if err := normalizeBlankSettings(content.BlankIDs, &content.AnswerKey); err != nil {
				return nil, err
			}
		} else if row.Kind == qkind.QuestionKindEssay {
			content.GradingNotes = questioncontent.Document(row.GradingNotes)
		} else if !qkind.IsValidQuestionKind(string(row.Kind)) || len(content.Options) < 2 ||
			(row.Kind == qkind.QuestionKindMultipleChoice && len(content.AnswerKey.OptionIDs) == 1) ||
			(row.Kind != qkind.QuestionKindMultipleChoice && len(content.AnswerKey.OptionIDs) > 1) {
			return nil, invalid(fmt.Sprintf("题库题目 #%s 的选项或答案不完整，请修正后发布", row.ID))
		}
		named := []dto.NamedItem{}
		for _, id := range links[row.ID] {
			if point := points[id]; point != nil {
				named = append(named, dto.NamedItem{ID: point.ID, Name: point.Name})
			}
		}
		groupMatches := matches[row.ID]
		if groupMatches == nil {
			groupMatches = []dto.ExamRuleMatch{}
		}
		result = append(result, &model.ExamSourceQuestion{ExamID: examID, QuestionID: row.ID,
			QuestionUpdatedAt: row.UpdatedAt, KnowledgePoints: examJSON(named),
			QuestionContent: examJSON(content), RuleMatches: examJSON(groupMatches)})
	}
	return result, nil
}

func (*examService) PaperOptions(
	s *Scope,
	page dto.PageQuery,
	keyword string,
) (dto.PageResult[dto.ExamPaperOption], error) {
	papers, err := PaperService.List(s, page, keyword, nil)
	if err != nil || len(papers.Items) == 0 {
		return dto.NewPageResult[dto.ExamPaperOption](nil, papers.Total), err
	}
	ids := make([]uint64, 0, len(papers.Items))
	for _, paper := range papers.Items {
		ids = append(ids, paper.VersionID)
	}
	query := s.Q.PaperVersion
	versions, err := query.Where(query.ID.In(ids...)).Select(query.ID, query.VersionNo).Find()
	if err != nil {
		return dto.PageResult[dto.ExamPaperOption]{}, err
	}
	versionNos := make(map[uint64]int, len(versions))
	for _, version := range versions {
		versionNos[version.ID] = version.VersionNo
	}
	items := make([]dto.ExamPaperOption, 0, len(papers.Items))
	for _, paper := range papers.Items {
		items = append(
			items,
			dto.ExamPaperOption{Material: paper, VersionNo: versionNos[paper.VersionID]},
		)
	}
	return dto.NewPageResult(items, papers.Total), nil
}
