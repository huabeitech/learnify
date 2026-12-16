package training

import (
	"testing"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
)

func TestPaperProgressMilestones(t *testing.T) {
	row := &model.PaperImport{ProgressEvents: "[]"}
	p := dto.PaperImportProgress{TotalPages: 3, Activity: "阅读原件"}
	for _, read := range []int{0, 1, 1, 2, 3, 3} {
		p.PagesRead = read
		row.ProgressEvents = batchEvents(row, p, nil)
		row.PagesRead, row.TotalPages = read, p.TotalPages
	}
	d := &dto.PaperImportDraft{Items: make([]dto.PaperImportItem, 2)}
	row.ProgressEvents = batchEvents(row, p, d)
	row.ItemCount = 2
	p.Activity = "核对图表与选项"
	if batchEvents(row, p, d) != row.ProgressEvents {
		t.Fatal("unchanged draft added an event")
	}
	events := importEvents(row.ProgressEvents)
	if len(events) != 3 || events[0].Kind != "pages" || events[1].Text != "已读完 3 页原件" ||
		events[2].Text != "校对稿已保存 2 道题" {
		t.Fatalf("unexpected events: %+v", events)
	}
}
