package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"learnify/server/internal/aitask"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/shared/agentapi"
	content "learnify/shared/question/content"
	kind "learnify/shared/question/enums"
	gen "learnify/shared/questiongen"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const changesFile = "changes.jsonl"

type studioMode string

const (
	discuss studioMode = "answer"
	rewrite studioMode = "replace"
	extend  studioMode = "append"
	revise  studioMode = "edit"
)

type studioReply struct {
	Mode  studioMode `json:"mode"`
	Title string     `json:"title,omitempty"`
	Reply string     `json:"reply"`
	// The Skill extracts numerical goals from free text. Explicit form constraints take precedence.
	Count int `json:"count,omitempty"`
	Total int `json:"total,omitempty"`
}

type studioResult struct {
	studioReply
	Edits   map[string]dto.Question `json:"edits,omitempty"`
	Items   []gen.Item              `json:"items,omitempty"`
	Sources []studioSource          `json:"sources,omitempty"`
}

func QuestionTask() aitask.Definition {
	return aitask.Definition{
		Authorize: func(db *gorm.DB, t *model.AITask) error {
			if err := CheckPermission(db, t.CreatedBy, constant.PermissionTrainingContent); err != nil {
				return err
			}
			var in struct{ CourseBased bool }
			if json.Unmarshal([]byte(t.Input), &in) != nil {
				return aitask.ErrConflict
			}
			if in.CourseBased {
				return CheckPermission(db, t.CreatedBy, constant.PermissionCourseManage)
			}
			return nil
		},
		Input: studioProject, Preview: previewQuestions, Commit: commitQuestions, Project: projectQuestions,
	}
}

func studioProject(_ *gorm.DB, t *model.AITask) (json.RawMessage, error) {
	var in studioInput
	if json.Unmarshal([]byte(t.Input), &in) != nil {
		return nil, aitask.ErrConflict
	}
	p := agentapi.ProjectInput{
		Files:       map[string]string{changesFile: ""},
		ReadOnly:    map[string]string{},
		SourceLimit: maxStudioText,
	}
	if len(in.Items) > 0 {
		p.ReadOnly["paper.json"] = jsonText(studioDraft{Title: in.Title, Items: in.Items})
	}
	if len(in.History) > 0 {
		p.ReadOnly["history.json"] = jsonText(in.History)
	}
	type reference struct {
		Index    int    `json:"index"`
		Name     string `json:"name"`
		File     string `json:"file,omitempty"`
		Material string `json:"material,omitempty"`
	}
	refs := make([]reference, 0, len(in.Sources))
	for i, src := range in.Sources {
		ref := reference{Index: i + 1, Name: src.Name}
		if !src.needsFile() {
			ref.File = fmt.Sprintf("source-%d.txt", i+1)
			p.ReadOnly[ref.File] = src.Text
		} else {
			ref.Material = strconv.Itoa(len(p.Materials) + 1)
			p.Materials = append(p.Materials, agentapi.Material{Key: ref.Material, Name: src.Name})
		}
		refs = append(refs, ref)
	}
	p.Context, _ = json.Marshal(map[string]any{
		"prompt": in.Prompt, "focus": in.Focus, "currentCount": len(in.Items), "revision": in.Revision, "references": refs,
		"counts": in.Counts, "total": in.Total,
	})
	return json.Marshal(p)
}

// Join only tool-extracted text. A model-supplied quote is never its own evidence.
func (in studioInput) snapshots(blocks []agentapi.SourceBlock) ([]studioSource, error) {
	refs := slices.Clone(in.Sources)
	material := 0
	for i, src := range refs {
		if !src.needsFile() {
			continue
		}
		material++
		key := strconv.Itoa(material)
		if len(blocks) == 0 || blocks[0].MaterialKey != key {
			return nil, errors.New("缺少资料原文快照")
		}
		var text strings.Builder
		for len(blocks) > 0 && blocks[0].MaterialKey == key {
			b := blocks[0]
			if b.Unreadable {
				return nil, errors.New("资料无法读取")
			}
			if b.Page > 1 {
				text.WriteByte('\f')
			}
			text.WriteString(b.Text)
			blocks = blocks[1:]
		}
		if i >= in.NewFrom {
			refs[i].Text = text.String()
		}
	}
	if len(blocks) > 0 || sourceLength(refs) > maxStudioText {
		return nil, errors.New("请检查参考资料，合计最多 5 万字")
	}
	return refs, nil
}

const visualEvidence = "图像资料没有可核验的文字原文，请对照原件确认"

func verifyEvidence(q *gen.Item, refs []studioSource) {
	if len(refs) == 0 {
		q.Source, q.Page, q.Quote = 0, 0, ""
		return
	}
	if q.Source > 0 && q.Source <= len(refs) {
		src := refs[q.Source-1]
		pages := strings.Split(src.Text, "\f")
		norm := func(s string) string { return strings.Join(strings.Fields(s), "") }
		emptyPage := q.Page > 0 && q.Page <= len(pages) && strings.TrimSpace(pages[q.Page-1]) == ""
		if emptyPage || strings.TrimSpace(src.Text) == "" {
			if q.Page < 0 || q.Page > len(pages) {
				q.Page = 0
			}
			q.Quote = ""
			q.Issue = visualEvidence
			return
		}
		quote := norm(q.Quote)
		if quote != "" {
			for i, page := range pages {
				if (q.Page == 0 || q.Page == i+1) && strings.Contains(norm(page), quote) {
					if len(pages) > 1 {
						q.Page = i + 1
					}
					return
				}
			}
		}
		if q.Page < 0 || q.Page > len(pages) {
			q.Page = 0
		}
	} else {
		q.Source, q.Page = 0, 0
	}
	q.Quote = ""
	q.Issue = "未找到对应原文，请核对资料依据"
}

func (in studioInput) evaluate(c agentapi.ProjectCandidate, final bool) (studioResult, error) {
	var out studioResult
	if !strictJSON(c.Output, &out.studioReply) || strings.TrimSpace(out.Reply) == "" ||
		utf8.RuneCountInString(out.Reply) > 6000 ||
		utf8.RuneCountInString(out.Title) > 120 {
		return out, errors.New("请按约定提交 mode、reply 和简短标题")
	}
	var err error
	out.Sources, err = in.snapshots(c.Sources)
	if err != nil {
		return out, err
	}
	raw, ok := c.Files[changesFile]
	if !ok || len(c.Files) != 1 || len(c.Images) > 0 {
		return out, errors.New("仅可提交 " + changesFile)
	}
	raw = strings.TrimSpace(raw)
	if out.Mode == discuss {
		if raw != "" {
			return out, errors.New("咨询不可提交题目")
		}
		return out, nil
	}
	if in.Focus != "" && out.Mode != revise {
		return out, errors.New("引用题目时只允许修改该题")
	}
	warnings, err := in.mergeChanges(&out, raw, final)
	if err != nil {
		return out, err
	}
	points, goals := in.checkTargets(out)
	warnings = append(warnings, goals...)
	if len(warnings) > 0 {
		msg := strings.Join(warnings[:min(6, len(warnings))], "；")
		if !final {
			return out, errors.New(msg)
		}
		out.Reply = "请核对生成结果：" + msg + "。已保留可校对的试题。"
	}
	if out.Mode == rewrite {
		out.Reply = fmt.Sprintf("共 %d 题，%d 分。%s", len(out.Items), points, out.Reply)
	}
	if slices.ContainsFunc(
		out.Items,
		func(it gen.Item) bool { return it.Issue == visualEvidence },
	) {
		out.Reply += " 图像中无法核对原文的题目暂未采用，请对照原件确认。"
	}
	// Reserve room for the server-generated keys and the title.
	if len(jsonText(out.Items))+len(jsonText(out.Edits))+maxQuestions*50 > 1<<20 {
		return out, errors.New("试卷过长，请缩减试题内容")
	}
	return out, nil
}

func validateGeneratedItem(it gen.Item) error {
	if err := it.Validate(); err != nil {
		return err
	}
	q := studioQuestion(it)
	return validateQuestion(&q)
}

func (in studioInput) mergeChanges(out *studioResult, raw string, final bool) ([]string, error) {
	index := map[string]int{}
	switch out.Mode {
	case rewrite:
	case extend, revise:
		out.Items = slices.Clone(in.Items)
		out.Edits = maps.Clone(in.Edits)
		for i, q := range in.Items {
			index[q.Key] = i
		}
	default:
		return nil, errors.New("不支持的操作")
	}
	lines := strings.Split(raw, "\n")
	if raw == "" || len(lines) > maxQuestions || in.Focus != "" && len(lines) != 1 {
		return nil, errors.New("请提交 1 到 100 道题，引用试题时只能提交一道")
	}
	stems := map[string]int{}
	for _, it := range out.Items {
		stems[strings.TrimSpace(it.Stem)]++
	}
	var warnings []string
	for i, line := range lines {
		var it gen.Item
		if !strictJSON([]byte(line), &it) || it.Excluded || it.Manual {
			return nil, fmt.Errorf("第 %d 行需为单道题的 JSON，不可指定人工和采用状态", i+1)
		}
		pos := len(out.Items)
		if out.Mode == revise {
			var found bool
			pos, found = index[it.Key]
			if !found || in.Focus != "" && in.Focus != it.Key {
				return nil, errors.New("请仅修改指定的原题，使用未重复的原题 key")
			}
			delete(index, it.Key)
			delete(out.Edits, it.Key)
		} else if it.Key != "" {
			return nil, errors.New("新增题目不得指定 key")
		}
		if err := validateGeneratedItem(it); err != nil {
			if !final || out.Mode == revise {
				return nil, fmt.Errorf("第 %d 行：%w", i+1, err)
			}
			warnings = append(warnings, fmt.Sprintf("第 %d 行结构错误，未添加", i+1))
			continue
		}
		verifyEvidence(&it, out.Sources)
		stem := strings.TrimSpace(it.Stem)
		if out.Mode == revise {
			stems[strings.TrimSpace(in.Items[pos].Stem)]--
		}
		stems[stem]++
		if stems[stem] > 1 {
			it.Issue = "题干与已有题目相同"
		}
		if strings.TrimSpace(it.Explanation) == "" {
			it.Issue = "缺少答案解析"
		}
		if it.Issue != "" {
			it.Excluded = true
			if it.Issue != visualEvidence {
				warnings = append(warnings, fmt.Sprintf("第 %d 题：%s", pos+1, it.Issue))
			}
		}
		if out.Mode == revise {
			it.Excluded = it.Excluded || in.Items[pos].Excluded
			it.Manual = in.Items[pos].Manual
			out.Items[pos] = it
		} else {
			out.Items = append(out.Items, it)
		}
	}
	if len(out.Items) == 0 || len(out.Items) > maxQuestions ||
		out.Mode == extend && len(out.Items) == len(in.Items) {
		return nil, errors.New("试卷需包含 1 到 100 题，追加时只提交新增题目")
	}
	return warnings, nil
}

func (in studioInput) checkTargets(out studioResult) (int, []string) {
	var warnings []string
	counts := map[kind.QuestionKind]int{}
	points := 0
	for _, it := range out.Items {
		counts[it.Kind]++
		points += it.Points
	}
	if out.Mode == rewrite &&
		(out.Total <= 0 && in.Total == 0 || out.Count <= 0 && len(in.Counts) == 0) {
		warnings = append(warnings, "整卷生成请在回复中指定原计划的 count 和 total")
	}
	if len(in.Counts) > 0 {
		for _, k := range kind.QuestionKindValues {
			if counts[k] != in.Counts[k] {
				warnings = append(
					warnings,
					fmt.Sprintf(
						"%s要求 %d 道，实际 %d 道",
						kind.GetQuestionKindLabel(k),
						in.Counts[k],
						counts[k],
					),
				)
			}
		}
	} else if out.Count > 0 && out.Count != len(out.Items) {
		warnings = append(warnings, fmt.Sprintf("要求 %d 道，实际 %d 道", out.Count, len(out.Items)))
	}
	target := in.Total
	if target == 0 {
		target = out.Total
	}
	if target > 0 && points != target {
		warnings = append(warnings, fmt.Sprintf("要求 %d 分，实际 %d 分", target, points))
	}
	return points, warnings
}

func previewQuestions(
	t *model.AITask,
	c agentapi.ProjectCandidate,
) (agentapi.ProjectPreview, error) {
	var in studioInput
	if json.Unmarshal([]byte(t.Input), &in) != nil {
		return agentapi.ProjectPreview{}, aitask.ErrConflict
	}
	if _, err := in.evaluate(c, false); err != nil {
		return agentapi.ProjectPreview{Error: err.Error()}, nil
	}
	return agentapi.ProjectPreview{}, nil
}

func commitQuestions(tx *gorm.DB, t *model.AITask, data json.RawMessage) error {
	var batch agentapi.ProjectUpdate
	if len(data) > agentapi.MaxCheckpoint || json.Unmarshal(data, &batch) != nil ||
		batch.Progress < 0 ||
		batch.Progress > 100 {
		return aitask.ErrConflict
	}
	if batch.Candidate == nil {
		return nil
	}
	var in studioInput
	if batch.Progress != 100 || json.Unmarshal([]byte(t.Input), &in) != nil {
		return aitask.ErrConflict
	}
	out, err := in.evaluate(*batch.Candidate, batch.Report != nil && batch.Report.Issue != "")
	if err != nil {
		return aitask.ErrConflict
	}
	a := NewScope(tx, t.CreatedBy).Q.AITask
	_, err = a.Where(a.ID.Eq(t.ID)).UpdateSimple(a.Result.Value(jsonText(out)))
	return err
}

func projectQuestions(db *gorm.DB, t *model.AITask, o aitask.Outcome) (time.Time, error) {
	if t.Status.Active() {
		return t.Deadline, nil
	}
	s := NewScope(db, t.CreatedBy)
	g := s.Q.QuestionGeneration
	row, err := g.Clauses(lock).Where(g.ActiveTaskID.Eq(t.ID), g.CreatedBy.Eq(t.CreatedBy)).First()
	if err != nil {
		return time.Time{}, err
	}
	a := s.Q.QuestionGenerationTurn
	turn, err := a.Where(a.GenerationID.Eq(row.ID), a.TaskID.Eq(t.ID)).First()
	if err != nil {
		return time.Time{}, err
	}
	var in studioInput
	if json.Unmarshal([]byte(t.Input), &in) != nil || in.NewFrom < 0 ||
		in.NewFrom > len(in.Sources) {
		return time.Time{}, aitask.ErrConflict
	}
	var out studioResult
	if t.Status == model.AISucceeded && row.Revision == in.Revision &&
		json.Unmarshal([]byte(t.Result), &out) == nil &&
		out.Reply != "" {
		row.Status = "review"
		turn.Reply = out.Reply
		for i, item := range in.Items {
			turn.Reply = strings.ReplaceAll(turn.Reply, item.Key, fmt.Sprintf("第%d题", i+1))
		}
		row.Sources = jsonText(out.Sources)
		row.CourseBased = in.CourseBased
		if out.Mode != discuss {
			if (row.Revision == 0 || out.Mode == rewrite) && strings.TrimSpace(out.Title) != "" {
				row.Title = out.Title
			}
			for i := range out.Items {
				if out.Items[i].Key == "" {
					out.Items[i].Key = uuid.NewString()
				}
			}
			if err = QuestionService.saveStudio(s, row, studioDraft{Title: row.Title, Items: out.Items, Edits: out.Edits}, turn); err != nil {
				return time.Time{}, err
			}
		}
	} else {
		if t.Status == model.AISucceeded {
			t.Status = model.AIFailed
			t.ErrorCode = model.AIExecution
		}
		if err = QuestionService.discardSources(s, in.Sources[in.NewFrom:]); err != nil {
			return time.Time{}, err
		}
		row.Status = "failed"
		turn.Reply = o.Message
		if turn.Reply == "" {
			turn.Reply = "出题未完成，已保留原稿，请重试"
		}
	}
	t.Result = "{}"
	if _, err = a.Where(a.ID.Eq(turn.ID)).Updates(turn); err != nil {
		return time.Time{}, err
	}
	_, err = g.Where(g.ID.Eq(row.ID)).
		UpdateSimple(g.ActiveTaskID.Null(), g.Status.Value(row.Status), g.Title.Value(row.Title), g.Revision.Value(row.Revision), g.Sources.Value(row.Sources), g.CourseBased.Value(row.CourseBased), g.ExpiresAt.Value(importExpiry()))
	return time.Now(), err
}

// Keep the original documents for authoring and publication. The agent and
// the paper outline use the same positional text representation as generated items.
func (*questionService) editStudioQuestion(
	s *Scope,
	d *studioDraft,
	index int,
	q dto.Question,
	points int,
) error {
	prev := d.Items[index]
	if q.ID != "" || !q.UpdatedAt.IsZero() {
		return invalid("仅可编辑当前草稿")
	}
	if err := validateQuestion(&q); err != nil {
		return err
	}
	for _, doc := range []content.Document{q.Stem, q.Explanation, q.GradingNotes, q.AnswerKey.Reference} {
		if len(doc.ImageIDs()) > 0 {
			return invalid("出题草稿不支持引用外部图片")
		}
	}
	it := gen.Item{
		Key:         prev.Key,
		Kind:        q.Kind,
		Points:      points,
		Manual:      true,
		Source:      prev.Source,
		Page:        prev.Page,
		Quote:       prev.Quote,
		Stem:        q.Stem.Text(),
		Explanation: q.Explanation.Text(),
		Reference:   q.AnswerKey.Reference.Text(),
		Grading:     q.GradingNotes.Text(),
	}
	for i, o := range q.Options {
		if o.ID == 0 || o.ClientID != 0 || len(o.Content.ImageIDs()) != 0 {
			return invalid("选项无效")
		}
		it.Options = append(it.Options, o.Content.Text())
		if slices.Contains(q.AnswerKey.OptionIDs, o.ID) {
			it.Correct = append(it.Correct, i+1)
		}
	}
	for _, id := range q.Stem.BlankIDs() {
		it.Blanks = append(it.Blanks, q.AnswerKey.Blanks[id])
	}
	if err := it.Validate(); err != nil {
		return invalid(err.Error())
	}
	if q.KnowledgePointIDs == nil {
		it.Topic = prev.Topic
	} else if len(q.KnowledgePointIDs) > 0 {
		k := s.Q.KnowledgePoint
		rows, err := k.Where(k.ID.In(q.KnowledgePointIDs...)).Find()
		if err != nil {
			return err
		}
		if len(rows) != len(q.KnowledgePointIDs) {
			return invalid("选中的知识点不存在")
		}
		names := make([]string, len(rows))
		for _, row := range rows {
			names[slices.Index(q.KnowledgePointIDs, row.ID)] = row.Name
		}
		it.Topic = strings.Join(names, "、")
	}
	if d.Edits == nil {
		d.Edits = make(map[string]dto.Question)
	}
	d.Edits[it.Key] = q
	d.Items[index] = it
	return nil
}
