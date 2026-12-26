package training

import (
	"slices"
	"strings"

	"learnify/server/internal/pkg/dto"
	content "learnify/shared/question/content"
	gen "learnify/shared/questiongen"
)

// Keep the original documents for authoring and publication. The agent and
// the paper outline use the same positional text representation as generated items.
func (s *Service) editStudioQuestion(d *StudioDraft, index int, q dto.Question, points int) error {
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
