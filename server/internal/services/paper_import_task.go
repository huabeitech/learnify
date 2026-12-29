package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"learnify/server/internal/pkg/enums"
	"slices"
	"strconv"
	"time"

	"learnify/server/internal/aitask"
	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/shared/agentapi"
	"learnify/shared/paperimport"
	questioncontent "learnify/shared/question/content"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// The association is immutable. Always take the task lock before the business lock.
func (*paperService) lockImportAndTask(
	s *Scope,
	id uint64,
) (*model.PaperImport, *model.AITask, error) {
	row, e := PaperService.ownedImport(s, id, false)
	if e != nil {
		return nil, nil, e
	}
	task, e := aitask.LockTask(s.DB, row.AITaskID, s.User)
	if e != nil {
		return nil, nil, e
	}
	row, e = PaperService.ownedImport(s, id, true)
	return row, task, e
}

func (*paperService) agentImport(s *Scope, t *model.AITask) (*model.PaperImport, error) {
	id, e := strconv.ParseUint(t.BusinessID, 10, 64)
	if e != nil {
		return nil, e
	}
	row, e := PaperService.ownedImport(s, id, true)
	if e != nil {
		return nil, e
	}
	if row.AITaskID != t.ID ||
		(row.Status != enums.PaperImportStatusRunning && row.Status != enums.PaperImportStatusQueued) {
		return nil, aitask.ErrLease
	}
	return row, nil
}

func projectPaperTask(tx *gorm.DB, t *model.AITask, o aitask.Outcome) (time.Time, error) {
	s := NewScope(tx, t.CreatedBy)
	row, e := PaperService.agentImport(s, t)
	if e != nil {
		return time.Time{}, e
	}
	q := s.Q.PaperImport
	switch t.Status {
	case model.AIQueued:
		_, e = q.Where(q.ID.Eq(row.ID)).
			UpdateSimple(q.Status.Value(string(enums.PaperImportStatusQueued)), q.Activity.Value("等待恢复识别"), q.CanIgnoreUnreadable.Value(false))
	case model.AIRunning:
		_, e = q.Where(q.ID.Eq(row.ID)).
			UpdateSimple(q.Status.Value(string(enums.PaperImportStatusRunning)), q.Activity.Value("整理资料"), q.CanIgnoreUnreadable.Value(false), q.ErrorMessage.Value(""))
	case model.AISucceeded:
		d, err := PaperService.loadPaperDraft(s, row)
		if err != nil {
			return time.Time{}, err
		}
		if len(d.Items) == 0 || row.Revision != 0 || row.TotalPages == 0 ||
			row.PagesRead != row.TotalPages {
			return time.Time{}, aitask.ErrConflict
		}
		if err = PaperService.handoff(s, row, d); err != nil {
			return time.Time{}, err
		}
		summary, _ := json.Marshal(struct {
			Revision  int `json:"revision"`
			ItemCount int `json:"itemCount"`
		}{1, len(d.Items)})
		t.Result = string(summary)
	default:
		_, e = q.Where(q.ID.Eq(row.ID)).
			UpdateSimple(q.Status.Value(string(enums.PaperImportStatusFailed)), q.ErrorMessage.Value(o.Message))
	}
	return row.ExpiresAt, e
}

// saveAgentBatch shares a transaction with the checkpoint and receipt. A corrected page may remove
// its own obsolete records before revision 1, never after handoff.
func (*paperService) saveAgentBatch(
	s *Scope,
	t *model.AITask,
	progress dto.PaperImportProgress,
	blocks []dto.PaperSourceBlock,
	d *dto.PaperImportDraft,
) error {
	row, e := PaperService.agentImport(s, t)
	if e != nil {
		return e
	}
	if row.Status != enums.PaperImportStatusRunning || row.Revision != 0 {
		return aitask.ErrLease
	}
	if e = available(row); e != nil {
		return e
	}
	if len(blocks) > 0 {
		sources := s.Q.PaperImportSource
		count, e := sources.Where(sources.ImportID.Eq(row.ID)).Count()
		if e != nil {
			return e
		}
		for i, block := range blocks {
			n, err := strconv.Atoi(block.MaterialKey)
			if block.ID != i+1 || err != nil || n < 1 || int64(n) > count ||
				strconv.Itoa(n) != block.MaterialKey {
				return aitask.ErrConflict
			}
		}
	}
	q := s.Q.PaperImport
	if d != nil {
		if len(d.Items) > 2000 {
			return aitask.ErrLimit
		}
		old, e := PaperService.loadPaperDraft(s, row)
		if e != nil {
			return e
		}
		reviewImportDraft(d)
		header, e := PaperService.writeImportRows(s, row.ID, old.Items, *d, true)
		if e != nil {
			return e
		}
		keep := map[string]bool{}
		for _, it := range d.Items {
			keep[it.Key] = true
		}
		a := s.Q.PaperImportItem
		for _, it := range old.Items {
			if !keep[it.Key] {
				if _, e = a.Where(a.ImportID.Eq(row.ID), a.ItemKey.Eq(it.Key)).Delete(); e != nil {
					return e
				}
			}
		}
		if _, e = q.Where(q.ID.Eq(row.ID)).UpdateSimple(q.Draft.Value(header), q.ItemCount.Value(len(d.Items))); e != nil {
			return e
		}
	}
	src, e := json.Marshal(blocks)
	if e != nil {
		return e
	}
	_, e = q.Where(q.ID.Eq(row.ID)).
		UpdateSimple(q.Activity.Value(progress.Activity), q.Sources.Value(string(src)),
			q.ProgressEvents.Value(batchEvents(row, progress, d)),
			q.PagesRead.Value(progress.PagesRead), q.TotalPages.Value(progress.TotalPages),
			q.CanIgnoreUnreadable.Value(progress.CanIgnoreUnreadable))
	return e
}

func PaperAssetRefs(d dto.PaperImportDraft, includeExcluded bool) []string {
	var refs []string
	seen := map[string]bool{}
	for _, it := range d.Items {
		if it.Excluded && !includeExcluded {
			continue
		}
		q := it.Question
		docs := []questioncontent.Document{
			q.Stem,
			q.Explanation,
			q.GradingNotes,
			q.AnswerKey.Reference,
		}
		for _, opt := range q.Options {
			docs = append(docs, opt.Content)
		}
		for _, doc := range docs {
			if doc == "" {
				continue
			}
			for _, id := range doc.ImageIDs() {
				if !seen[id] {
					seen[id] = true
					refs = append(refs, id)
				}
			}
		}
	}
	return refs
}

func (*paperService) adoptPaperAssets(s *Scope, task, paper uint64, d dto.PaperImportDraft) error {
	ids, e := aitask.Adopt(s.DB, task, PaperAssetRefs(d, false))
	if errors.Is(e, aitask.ErrConflict) {
		return invalid("试卷素材不属于本次导入或已失效，请检查题目")
	}
	if e != nil {
		return e
	}
	for ref, id := range ids {
		if e = s.Q.QuestionAsset.Create(&model.QuestionAsset{ID: ref, AttachmentID: id, PaperID: paper}); e != nil {
			return e
		}
	}
	return nil
}

// PaperTask is the only bridge between the scheduler and training records.
func PaperTask() aitask.Definition {
	return aitask.Definition{
		Authorize: func(tx *gorm.DB, t *model.AITask) error {
			return CheckPermission(tx, t.CreatedBy, constant.PermissionTrainingContent)
		},
		Project: projectPaperTask,
		Input:   paperInput,
		Commit:  commitPaper,
	}
}

func paperInput(tx *gorm.DB, t *model.AITask) (json.RawMessage, error) {
	s := NewScope(tx, t.CreatedBy)
	row, e := PaperService.agentImport(s, t)
	if e != nil {
		return nil, e
	}
	inputs, e := PaperService.ImportMaterials(s, row.ID)
	if e != nil {
		return nil, e
	}
	var input agentapi.DocumentInput
	if e = json.Unmarshal([]byte(t.Input), &input); e != nil {
		return nil, e
	}
	input.Materials = inputs[row.ID]
	return json.Marshal(input)
}

func validSources(blocks []dto.PaperSourceBlock, refs ...[]int) bool {
	for _, ids := range refs {
		for _, id := range ids {
			if id < 1 || id > len(blocks) || blocks[id-1].Unreadable {
				return false
			}
		}
	}
	return true
}

func commitPaper(tx *gorm.DB, t *model.AITask, payload json.RawMessage) error {
	var batch paperimport.Batch
	if json.Unmarshal(payload, &batch) != nil {
		return aitask.ErrConflict
	}
	p := batch.Progress
	if p.PagesRead < 0 || p.TotalPages < p.PagesRead || p.TotalPages != len(batch.Blocks) ||
		p.TotalPages > config.Current().Agent.Limits().MaxPages ||
		len(p.Activity) > 256 {
		return aitask.ErrLimit
	}
	progress := dto.PaperImportProgress{
		Activity:            p.Activity,
		PagesRead:           p.PagesRead,
		TotalPages:          p.TotalPages,
		CanIgnoreUnreadable: p.CanIgnoreUnreadable,
	}
	svc := NewScope(tx, t.CreatedBy)
	draft, err := assemblePaperDraft(t.ID, batch)
	if err != nil {
		return err
	}
	if draft != nil {
		if err := aitask.ValidateAssets(tx, t.ID, PaperAssetRefs(*draft, true)); err != nil {
			return err
		}
	}
	return PaperService.saveAgentBatch(svc, t, progress, batch.Blocks, draft)
}

// The review rows are server-owned. Only apply separate answers to unique labels
// after all materials have arrived, so later duplicates cannot change a match.
func assemblePaperDraft(taskID uint64, batch paperimport.Batch) (*dto.PaperImportDraft, error) {
	if len(batch.Results) == 0 {
		return nil, nil
	}
	draft := &dto.PaperImportDraft{}
	answers := map[string]*paperimport.Answer{}
	counts := map[string]int{}
	for _, part := range batch.Results {
		if part.Data.Items == nil {
			return nil, aitask.ErrConflict
		}
		if draft.Title == "" {
			draft.Title = part.Data.Title
		}
		for i := range part.Data.Answers {
			a := &part.Data.Answers[i]
			if a.Label == "" || len(a.Sources) == 0 ||
				!slices.Contains(part.Targets, a.Sources[0]) ||
				!validSources(batch.Blocks, a.Sources, a.ExplanationSources) {
				return nil, aitask.ErrConflict
			}
			if _, exists := answers[a.Label]; exists {
				answers[a.Label] = nil
			} else {
				answers[a.Label] = a
			}
		}
		for _, item := range part.Data.Items {
			if item.Question.Stem == "" || len(item.Sources) == 0 ||
				!slices.Contains(part.Targets, item.Sources[0]) ||
				!validSources(
					batch.Blocks,
					item.Sources,
					item.AnswerSources,
					item.ExplanationSources,
					item.GradingSources,
				) {
				return nil, aitask.ErrConflict
			}
			counts[item.Label]++
			// Create stable UUIDs for review rows independently of model numbering.
			item.Key = uuid.NewSHA1(uuid.NameSpaceOID, []byte(strconv.FormatUint(taskID, 10)+"/"+strconv.Itoa(len(draft.Items)))).
				String()
			q := item.Question
			question := dto.Question{
				Kind:         q.Kind,
				Stem:         q.Stem,
				AnswerKey:    q.AnswerKey,
				GradingNotes: q.GradingNotes,
				BlankIDs:     q.Stem.BlankIDs(),
				Explanation:  q.Explanation,
			}
			for _, opt := range q.Options {
				question.Options = append(
					question.Options,
					dto.Choice{ID: opt.ID, Content: opt.Content},
				)
			}
			draft.Items = append(
				draft.Items,
				dto.PaperImportItem{
					Key:                item.Key,
					Label:              item.Label,
					Points:             item.Points,
					Excluded:           item.Excluded,
					Question:           question,
					Sources:            item.Sources,
					ExplanationSources: item.ExplanationSources,
					GradingSources:     item.GradingSources,
					AnswerSources:      item.AnswerSources,
				},
			)
		}
	}
	if draft.Title == "" {
		draft.Title = "导入试卷"
	}
	if batch.Progress.PagesRead == batch.Progress.TotalPages {
		if len(draft.Items) == 0 {
			return nil, aitask.ErrConflict
		}
		for i := range draft.Items {
			it := &draft.Items[i]
			a := answers[it.Label]
			if a == nil || counts[it.Label] != 1 {
				continue
			}
			if len(it.AnswerSources) == 0 && len(it.Question.AnswerKey.OptionIDs) == 0 &&
				len(it.Question.AnswerKey.Blanks) == 0 && it.Question.AnswerKey.Reference == "" &&
				(len(a.AnswerKey.OptionIDs) > 0 || len(a.AnswerKey.Blanks) > 0 || a.AnswerKey.Reference != "") {
				it.Question.AnswerKey = a.AnswerKey
				it.AnswerSources = a.Sources
			}
			if a.Explanation != "" && it.Question.Explanation == "" {
				it.Question.Explanation = a.Explanation
				it.ExplanationSources = a.ExplanationSources
				if len(it.ExplanationSources) == 0 {
					it.ExplanationSources = a.Sources
				}
			}
			if a.GradingNotes != "" && it.Question.GradingNotes == "" {
				it.Question.GradingNotes = a.GradingNotes
				it.GradingSources = a.Sources
			}
		}
	}
	return draft, nil
}

var PaperAgentKey = paperimport.Key

func checkPaperWorker(db *gorm.DB, t *model.AITask) error {
	workers, err := aitask.Available(db, t.TaskKey())
	if err != nil {
		return err
	}
	needs, valid := t.CapabilityList()
	if valid && workers.Supports(needs...) {
		return nil
	}
	if valid && slices.Contains(needs, agentapi.CapabilityDOCX) &&
		workers.Supports(agentapi.CapabilityPDF) {
		return conflict("当前无法处理该 Word 文档，请稍后重试或转换为 PDF 后导入。")
	}
	return conflict("AI 识别服务暂不可用，请稍后重试。")
}

// Only fetch worker availability for live tasks on this page. Never return
// machine names or internal capability details to organization users.
func (*paperService) paperWaiting(
	s *Scope,
	rows []*model.PaperImport,
	out []dto.PaperImportSummary,
) error {
	var ids []uint64
	for i, r := range rows {
		if !out[i].Expired &&
			(r.Status == enums.PaperImportStatusQueued || r.Status == enums.PaperImportStatusRunning) {
			ids = append(ids, r.AITaskID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	a := s.Q.AITask
	tasks, err := a.Where(a.ID.In(ids...), a.CreatedBy.Eq(s.User)).
		Select(a.ID, a.Status, a.Version, a.RequiredCapabilities, a.NextRunAt).
		Find()
	if err != nil {
		return err
	}
	workers, err := aitask.Available(s.DB, PaperAgentKey)
	if err != nil {
		return err
	}
	waiting := make(map[uint64]bool)
	for _, t := range tasks {
		if t.Status == model.AIRunning && !t.NextRunAt.After(time.Now()) {
			waiting[t.ID] = true
			continue
		}
		needs, valid := t.CapabilityList()
		waiting[t.ID] = t.Version != PaperAgentKey.Version || !valid || !workers.Supports(needs...)
	}
	for i, r := range rows {
		out[i].Progress.WaitingForWorker = waiting[r.AITaskID]
	}
	return nil
}

// Store only user-facing milestones. Adjacent page and batch updates replace
// their previous counts, so rereading a page never inflates the timeline.
func importEvents(raw string) []dto.PaperImportEvent {
	var events []dto.PaperImportEvent
	if raw != "" && json.Unmarshal([]byte(raw), &events) != nil {
		return nil
	}
	return events
}

func addImportEvent(raw, kind, text string) string {
	events := importEvents(raw)
	next := dto.PaperImportEvent{Kind: kind, Text: text, At: time.Now()}
	if n := len(events); n > 0 && kind != "retry" && events[n-1].Kind == kind {
		if events[n-1].Text == text {
			return raw
		}
		events[n-1] = next
	} else {
		events = append(events, next)
	}
	data, err := json.Marshal(events)
	if err != nil {
		return raw
	}
	return string(data)
}

func batchEvents(
	row *model.PaperImport,
	p dto.PaperImportProgress,
	draft *dto.PaperImportDraft,
) string {
	raw := row.ProgressEvents
	if p.TotalPages > 0 && p.TotalPages != row.TotalPages && !p.CanIgnoreUnreadable {
		raw = addImportEvent(raw, "pages", fmt.Sprintf("已识别出 %d 页原件", p.TotalPages))
	}
	if p.PagesRead > row.PagesRead {
		text := fmt.Sprintf("已读 %d 页原件", p.PagesRead)
		if p.PagesRead == p.TotalPages {
			text = fmt.Sprintf("已读完 %d 页原件", p.TotalPages)
		}
		raw = addImportEvent(raw, "read", text)
	}
	if draft != nil && len(draft.Items) != row.ItemCount {
		raw = addImportEvent(raw, "saved", fmt.Sprintf("校对稿已保存 %d 道题", len(draft.Items)))
	}
	if p.Activity == "已核对跨附件题号" && p.Activity != row.Activity {
		raw = addImportEvent(raw, "alignment", p.Activity)
	}
	return raw
}
