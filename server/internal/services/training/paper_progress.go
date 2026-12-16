package training

import (
	"encoding/json"
	"fmt"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
)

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
