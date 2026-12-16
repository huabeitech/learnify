package training

import (
	"strings"
	"time"

	"gorm.io/gorm"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/services/aitask"
	"learnify/shared/paperimport"
)

var PaperAgentKey = paperimport.Key

func checkPaperWorker(db *gorm.DB, t *model.AITask) error {
	workers, err := aitask.Available(db, aitask.Key{Kind: t.Kind, Version: t.Version})
	if err != nil {
		return err
	}
	if aitask.CanHandle(workers, t.RequiredCapabilities) {
		return nil
	}
	if aitask.CanHandle(workers, `["pdf"]`) && strings.Contains(t.RequiredCapabilities, `"docx"`) {
		return conflict("当前无法处理该 Word 文档，请稍后重试或转换为 PDF 后导入。")
	}
	return conflict("AI 识别服务暂不可用，请稍后重试。")
}

// Only fetch worker availability for live tasks on this page. Never return
// machine names or internal capability details to organization users.
func (s *Service) paperWaiting(rows []*model.PaperImport, out []dto.PaperImportSummary) error {
	var ids []uint64
	for i, r := range rows {
		if !out[i].Expired && (r.Status == "queued" || r.Status == "running") {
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
		if t.Status == "running" && !t.NextRunAt.After(time.Now()) {
			waiting[t.ID] = true
			continue
		}
		waiting[t.ID] = t.Version != PaperAgentKey.Version ||
			!aitask.CanHandle(workers, t.RequiredCapabilities)
	}
	for i, r := range rows {
		out[i].Progress.WaitingForWorker = waiting[r.AITaskID]
	}
	return nil
}
