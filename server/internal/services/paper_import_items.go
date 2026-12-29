package services

import (
	"encoding/json"
	"fmt"
	"learnify/server/internal/pkg/enums"
	"reflect"
	"slices"
	"strconv"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/shared/paperimport"

	"gorm.io/gen/field"
)

// The caller locks the parent task before reading or updating its editable rows.
func (*paperService) loadPaperDraft(s *Scope, r *model.PaperImport) (dto.PaperImportDraft, error) {
	var d dto.PaperImportDraft
	if err := json.Unmarshal([]byte(r.Draft), &d); err != nil {
		return d, err
	}
	q := s.Q.PaperImportItem
	rows, err := q.Where(q.ImportID.Eq(r.ID)).Order(q.Position, q.ID).Find()
	if err != nil {
		return d, err
	}
	d.Items = make([]dto.PaperImportItem, 0, len(rows))
	for _, row := range rows {
		var it dto.PaperImportItem
		if err = json.Unmarshal([]byte(row.Content), &it); err != nil {
			return d, err
		}
		defaultImportPoints(&it)
		d.Items = append(d.Items, it)
	}
	return d, nil
}

func (*paperService) writeImportRows(
	s *Scope,
	id uint64,
	old []dto.PaperImportItem,
	d dto.PaperImportDraft,
	allowNew bool,
) (string, error) {
	previous := map[string]int{}
	for i, it := range old {
		previous[it.Key] = i
	}
	q := s.Q.PaperImportItem
	var inserts []*model.PaperImportItem
	for i, it := range d.Items {
		content, e := json.Marshal(it)
		if e != nil {
			return "", e
		}
		pos, exists := previous[it.Key]
		if !exists {
			if !allowNew {
				return "", invalid("只能校对已识别的题目")
			}
			inserts = append(
				inserts,
				&model.PaperImportItem{
					ImportID:    id,
					NeedsReview: it.Problem != "" && !it.Excluded,
					ItemKey:     it.Key,
					Position:    i + 1,
					Content:     string(content),
				},
			)
			continue
		}
		prior, e := json.Marshal(old[pos])
		if e != nil {
			return "", e
		}
		if i == pos && slices.Equal(content, prior) {
			continue
		}
		if _, e = q.Where(q.ImportID.Eq(id), q.ItemKey.Eq(it.Key)).UpdateSimple(q.NeedsReview.Value(it.Problem != "" && !it.Excluded), q.Position.Value(i+1), q.Content.Value(string(content))); e != nil {
			return "", e
		}
	}
	if len(inserts) > 0 {
		if e := q.CreateInBatches(inserts, 100); e != nil {
			return "", e
		}
	}
	d.Items = nil
	header, e := json.Marshal(d)
	return string(header), e
}

func importTotals(d dto.PaperImportDraft) (count, pending int, total float64) {
	for _, it := range d.Items {
		if it.Excluded {
			continue
		}
		count++
		total += it.Points
		if it.Problem != "" {
			pending++
		}
	}
	return count, pending, total
}

// Keep the small searchable summary in the same transaction as the draft.
// History and progress polling must never load all source blocks or questions.
func (*paperService) importDraftFields(
	s *Scope,
	header string,
	d dto.PaperImportDraft,
	revision int,
	expires time.Time,
) []field.AssignExpr {
	q := s.Q.PaperImport
	count, pending, total := importTotals(d)
	return []field.AssignExpr{
		q.Title.Value(d.Title),
		q.ItemCount.Value(count),
		q.TotalPoints.Value(total),
		q.PendingCount.Value(pending),
		q.Draft.Value(header),
		q.Revision.Value(revision),
		q.ExpiresAt.Value(expires),
	}
}

// The agent already stored and validated every row in its last batch.
func (*paperService) handoff(s *Scope, row *model.PaperImport, d dto.PaperImportDraft) error {
	q := s.Q.PaperImport
	matched := 0
	for _, item := range d.Items {
		if !item.Excluded && len(item.AnswerSources) > 0 &&
			!reflect.DeepEqual(item.Question.AnswerKey, dto.AnswerKey{}) {
			matched++
		}
	}
	row.ExpiresAt = importExpiry()
	fields := append(
		PaperService.importDraftFields(s, row.Draft, d, 1, row.ExpiresAt),
		q.MatchedCount.Value(
			matched,
		),
		q.Status.Value(string(enums.PaperImportStatusReview)),
		q.Activity.Value("待校对"),
	)
	if matched > 0 {
		fields = append(
			fields,
			q.ProgressEvents.Value(
				addImportEvent(row.ProgressEvents, "matched", fmt.Sprintf("已匹配 %d 道答案", matched)),
			),
		)
	}
	_, err := q.Where(q.ID.Eq(row.ID)).UpdateSimple(fields...)
	return err
}

func mergeDraftItems(
	old, changed []dto.PaperImportItem,
	order []string,
) ([]dto.PaperImportItem, error) {
	if order == nil {
		order = make([]string, len(changed))
		for i, it := range changed {
			order[i] = it.Key
		}
	}
	if len(order) != len(old) {
		return nil, invalid("只能校对已识别的题目，请将移除的试题标记为排除")
	}
	byKey := make(map[string]dto.PaperImportItem, len(order))
	for _, it := range old {
		byKey[it.Key] = it
	}
	seen := map[string]bool{}
	for _, it := range changed {
		prior, ok := byKey[it.Key]
		if !ok {
			return nil, invalid("只能校对已识别的题目")
		}
		if seen[it.Key] {
			return nil, invalid("草稿题目标识重复")
		}
		seen[it.Key] = true
		it.DefaultPoints = prior.DefaultPoints && it.DefaultPoints && it.Points == prior.Points
		it.ExplanationSources, it.GradingSources = prior.ExplanationSources, prior.GradingSources
		it.Sources, it.AnswerSources, it.Label = prior.Sources, prior.AnswerSources, prior.Label
		it.Modified = prior.Modified || it.Points != prior.Points ||
			it.DefaultPoints != prior.DefaultPoints ||
			it.Excluded != prior.Excluded ||
			!reflect.DeepEqual(it.Question, prior.Question)
		byKey[it.Key] = it
	}
	items := make([]dto.PaperImportItem, 0, len(order))
	for _, key := range order {
		it, ok := byKey[key]
		if !ok {
			return nil, invalid("题目顺序无效")
		}
		items = append(items, it)
		delete(byKey, key)
	}
	return items, nil
}

func (*paperService) PageImportItems(
	s *Scope,
	id uint64,
	page dto.PageQuery,
	pending bool,
) (dto.PageResult[dto.PaperImportItem], error) {
	var result dto.PageResult[dto.PaperImportItem]
	err := s.Tx(func(tx *Scope) error {
		parent, e := PaperService.ownedImport(tx, id, true)
		if e != nil {
			return e
		}
		if e = available(parent); e != nil {
			return e
		}
		if parent.Status != enums.PaperImportStatusReview &&
			parent.Status != enums.PaperImportStatusPublished {
			return nil
		}
		q := tx.Q.PaperImportItem
		query := q.Where(q.ImportID.Eq(id))
		if pending {
			query = query.Where(q.NeedsReview.Is(true))
		}
		rows, total, e := query.Order(q.Position, q.ID).FindByPage(page.Offset(), page.PageSize)
		if e != nil {
			return e
		}
		items := make([]dto.PaperImportItem, 0, len(rows))
		for _, r := range rows {
			var item dto.PaperImportItem
			if e = json.Unmarshal([]byte(r.Content), &item); e != nil {
				return e
			}
			reviewImportItem(&item)
			items = append(items, item)
		}
		result = dto.NewPageResult(items, total)
		return nil
	})
	return result, err
}

func (*paperService) ImportMaterials(
	s *Scope,
	ids ...uint64,
) (map[uint64][]dto.PaperMaterial, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	q := s.Q.PaperImportSource
	sources, e := q.Where(q.ImportID.In(ids...)).Order(q.Position).Find()
	if e != nil {
		return nil, e
	}
	result := map[uint64][]dto.PaperMaterial{}
	for _, src := range sources {
		result[src.ImportID] = append(
			result[src.ImportID],
			dto.PaperMaterial{
				Key:    strconv.Itoa(src.Position),
				Name:   src.Name,
				Pasted: src.Name == paperimport.PastedName,
			},
		)
	}
	return result, nil
}
