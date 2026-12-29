package services

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"learnify/server/internal/pkg/enums"
	questionenum "learnify/shared/question/enums"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"learnify/server/internal/aitask"
	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/storage"
	"learnify/shared/paperimport"

	"github.com/google/uuid"
	"gorm.io/gen"
)

func importExpiry() time.Time { return time.Now().AddDate(0, 0, 30) }

func (*paperService) SubmitImport(
	s *Scope,
	key string,
	files ...paperimport.File,
) (uint64, error) {
	if _, err := uuid.Parse(key); err != nil {
		return 0, invalid("提交标识无效")
	}
	if len(files) == 0 {
		return 0, invalid("请上传资料或粘贴文本")
	}
	hash := sha256.New()
	seen := map[string]bool{}
	var sources []*model.PaperImportSource
	size, count, pastes := 0, 0, 0
	for i, f := range files {
		if err := f.Validate(); err != nil {
			return 0, invalid(f.Name + "：" + err.Error())
		}
		if f.Name == paperimport.PastedName {
			pastes++
		} else {
			count++
			size += len(f.Data)
		}
		if size > 50<<20 || count > 10 || pastes > 1 {
			return 0, invalid("最多上传 10 个文件，合计不超过 50 MiB，可另附一段文本")
		}
		digest := fmt.Sprintf("%x", sha256.Sum256(f.Data))
		if seen[digest] {
			return 0, invalid("资料内容重复：" + f.Name)
		}
		seen[digest] = true
		fmt.Fprintf(hash, "%q/%s/", f.Name, digest)
		sources = append(
			sources,
			&model.PaperImportSource{Position: i + 1, Name: f.Name, ContentHash: digest},
		)
	}
	task := model.AITask{
		CreatedBy:    s.User,
		Kind:         PaperAgentKey.Kind,
		Version:      PaperAgentKey.Version,
		BusinessType: "paper_import",
		RequestKey:   key,
		RequestHash:  fmt.Sprintf("%x", hash.Sum(nil)),
		Deadline:     importExpiry(),
	}
	old, err := aitask.FindRequest(s.DB, &task)
	if err == nil {
		return strconv.ParseUint(old.BusinessID, 10, 64)
	}
	if !missing(err) {
		return 0, submissionError(err)
	}

	task.RequiredCapabilities = aitask.JSONList(paperimport.Requirements(files))
	if err = checkPaperWorker(s.DB, &task); err != nil {
		return 0, err
	}
	var inputs []*model.AIWorkspaceFile
	defer func() { aitask.DiscardInputs(s.DB, inputs) }()
	for _, f := range files {
		staged, err := aitask.StageInput(s.DB, storage.PaperImport, f.Name, f.Data)
		if err != nil {
			return 0, err
		}
		inputs = append(inputs, staged)
	}

	var id uint64
	err = s.Tx(func(tx *Scope) error {
		quota := int64(config.Current().Agent.Limits().WorkspaceMiB) << 20
		if err := aitask.Create(tx.DB, &task, quota); err != nil {
			return submissionError(err)
		}
		if task.BusinessID != "" {
			var err error
			id, err = strconv.ParseUint(task.BusinessID, 10, 64)
			return err
		}
		row := model.PaperImport{
			AITaskID:  task.ID,
			CreatedBy: s.User,
			Status:    enums.PaperImportStatusQueued,
			Activity:  "等待处理",
			ExpiresAt: task.Deadline,
			Sources:   "[]",
			Draft:     "{}",
		}
		if err := tx.Q.PaperImport.Create(&row); err != nil {
			return err
		}
		id = row.ID
		a := tx.Q.AITask
		if _, err := a.Where(a.ID.Eq(task.ID)).UpdateSimple(a.BusinessID.Value(strconv.FormatUint(id, 10))); err != nil {
			return err
		}
		space, err := aitask.Space(tx.DB, task.ID)
		if err != nil {
			return err
		}
		for i, f := range files {
			src := sources[i]
			src.ImportID = id
			src.FileID, err = aitask.AcceptInput(tx.DB, s.User, f.Name, f.Data, inputs[i].ID)
			if err != nil {
				return err
			}
			if err = aitask.Reference(tx.DB, space.ID, src.FileID, "inputs/"+strconv.Itoa(src.Position)); err != nil {
				return err
			}
		}
		return tx.Q.PaperImportSource.Create(sources...)
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

func submissionError(err error) error {
	if errors.Is(err, aitask.ErrConflict) {
		return conflict("提交标识已用于其他试卷")
	}
	return err
}

func paperImportSummary(
	r *model.PaperImport,
	materials []dto.PaperMaterial,
) dto.PaperImportSummary {
	return dto.PaperImportSummary{
		Materials: materials,
		Progress: dto.PaperImportProgress{
			Events:              importEvents(r.ProgressEvents),
			Activity:            r.Activity,
			PagesRead:           r.PagesRead,
			TotalPages:          r.TotalPages,
			CanIgnoreUnreadable: r.CanIgnoreUnreadable,
		},
		Expired:      !r.ExpiresAt.After(time.Now()),
		Title:        r.Title,
		ItemCount:    r.ItemCount,
		PendingCount: r.PendingCount,
		TotalPoints:  r.TotalPoints,
		ID:           r.ID,
		MatchedCount: r.MatchedCount,
		Status:       r.Status,
		Error:        r.ErrorMessage,
		Revision:     r.Revision,
		PaperID:      r.PaperID,
		CreatedAt:    r.CreatedAt,
		ExpiresAt:    r.ExpiresAt,
	}
}

func (*paperService) Imports(
	s *Scope,
	page dto.PageQuery,
	keyword, status string,
	id uint64,
) (dto.PageResult[dto.PaperImportSummary], error) {
	q := s.Q.PaperImport
	query := q.Where(q.CreatedBy.Eq(s.User))
	if id != 0 {
		query = query.Where(q.ID.Eq(id)).Omit(q.Sources, q.Draft)
	} else {
		query = query.Omit(q.ProgressEvents, q.Sources, q.Draft)
	}
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		src := s.Q.PaperImportSource
		query = query.Where(
			q.Where(repositories.SearchContains(q.Title, keyword)).
				Or(gen.Exists(src.Where(src.ImportID.EqCol(q.ID), repositories.SearchContains(src.Name, keyword)))),
		)
	}
	now := time.Now()
	switch enums.PaperImportStatus(status) {
	case "":
	case enums.PaperImportStatusExpired:
		query = query.Where(q.ExpiresAt.Lte(now), q.PaperID.Eq(0))
	case enums.PaperImportStatusPublished:
		query = query.Where(q.Status.Eq(status))
	case enums.PaperImportStatusRunning:
		query = query.Where(
			q.Status.In(
				string(enums.PaperImportStatusQueued),
				string(enums.PaperImportStatusRunning),
			),
			q.ExpiresAt.Gt(now),
		)
	case enums.PaperImportStatusReview, enums.PaperImportStatusFailed:
		query = query.Where(q.Status.Eq(status), q.ExpiresAt.Gt(now))
	default:
		return dto.PageResult[dto.PaperImportSummary]{}, invalid("导入状态无效")
	}
	rows, total, err := query.
		Order(q.ID.Desc()).
		FindByPage(page.Offset(), page.PageSize)
	if err != nil {
		return dto.PageResult[dto.PaperImportSummary]{}, err
	}
	ids := make([]uint64, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	materials, err := PaperService.ImportMaterials(s, ids...)
	if err != nil {
		return dto.PageResult[dto.PaperImportSummary]{}, err
	}
	out := make([]dto.PaperImportSummary, len(rows))
	for i, r := range rows {
		out[i] = paperImportSummary(r, materials[r.ID])
	}
	if err = PaperService.paperWaiting(s, rows, out); err != nil {
		return dto.PageResult[dto.PaperImportSummary]{}, err
	}
	return dto.NewPageResult(out, total), nil
}

func (*paperService) ownedImport(s *Scope, id uint64, forUpdate bool) (*model.PaperImport, error) {
	q := s.Q.PaperImport
	query := q.Where(q.ID.Eq(id), q.CreatedBy.Eq(s.User))
	if forUpdate {
		query = query.Clauses(lock)
	}
	return query.First()
}

func available(r *model.PaperImport) error {
	if !r.ExpiresAt.After(time.Now()) {
		return invalid("导入文件和草稿已过期")
	}
	return nil
}

func (*paperService) Import(s *Scope, id uint64) (dto.PaperImportDetail, error) {
	var d dto.PaperImportDetail
	err := s.Tx(func(tx *Scope) error {
		r, e := PaperService.ownedImport(tx, id, true)
		if e != nil {
			return e
		}
		materials, e := PaperService.ImportMaterials(tx, id)
		if e != nil {
			return e
		}
		summaries := []dto.PaperImportSummary{paperImportSummary(r, materials[id])}
		if e = PaperService.paperWaiting(tx, []*model.PaperImport{r}, summaries); e != nil {
			return e
		}
		d.PaperImportSummary = summaries[0]
		if e = available(r); e != nil {
			return e
		}
		if r.Status != enums.PaperImportStatusReview &&
			r.Status != enums.PaperImportStatusPublished {
			return nil
		}
		if e = json.Unmarshal([]byte(r.Sources), &d.Blocks); e != nil {
			return e
		}
		d.Draft, e = PaperService.loadPaperDraft(tx, r)
		if e != nil {
			return e
		}
		reviewImportDraft(&d.Draft)
		d.ItemCount, d.PendingCount, d.TotalPoints = importTotals(d.Draft)
		return nil
	})
	return d, err
}

func (*paperService) ImportFile(s *Scope, id uint64, key string) (paperimport.File, error) {
	r, e := PaperService.ownedImport(s, id, false)
	if e != nil {
		return paperimport.File{}, e
	}
	if e = available(r); e != nil {
		return paperimport.File{}, e
	}
	position, err := strconv.Atoi(key)
	if err != nil || position < 1 || position > 11 {
		return paperimport.File{}, invalid("资料不存在")
	}
	q := s.Q.PaperImportSource
	src, err := q.Where(q.ImportID.Eq(id), q.Position.Eq(position)).First()
	if missing(err) {
		return paperimport.File{}, invalid("资料不存在")
	}
	if err != nil {
		return paperimport.File{}, err
	}
	return PaperService.importFile(s, src.FileID)
}

func (*paperService) importFile(s *Scope, id uint64) (paperimport.File, error) {
	q := s.Q.Attachment
	a, e := q.Where(q.ID.Eq(id)).First()
	if e != nil {
		return paperimport.File{}, e
	}
	loc := storage.Location{Provider: a.StorageType, ObjectKey: a.ObjectKey}
	r, e := loc.Open(s.DB.Statement.Context)
	if e != nil {
		return paperimport.File{}, e
	}
	defer func() { _ = r.Close() }()
	data, e := io.ReadAll(io.LimitReader(r, (10<<20)+1))
	return paperimport.File{Name: a.Name, Data: data}, e
}

func (*paperService) RetryImport(s *Scope, id uint64, ignoreUnreadable bool) error {
	return s.Tx(func(tx *Scope) error {
		r, task, err := PaperService.lockImportAndTask(tx, id)
		if err != nil {
			return err
		}
		if err = available(r); err != nil {
			return err
		}
		if r.Status == enums.PaperImportStatusQueued {
			return nil
		}
		if r.Status != enums.PaperImportStatusFailed {
			return conflict("仅失败任务可重试")
		}
		if ignoreUnreadable && !r.CanIgnoreUnreadable {
			return invalid("本次任务没有可忽略的读取失败资料")
		}
		if err = checkPaperWorker(tx.DB, task); err != nil {
			return err
		}
		err = aitask.Resume(tx.DB, task, fmt.Sprintf(`{"ignoreUnreadable":%t}`, ignoreUnreadable))
		if errors.Is(err, aitask.ErrClosed) {
			return conflict("任务已过期或达到重试上限")
		}
		if err != nil {
			return err
		}
		q := tx.Q.PaperImport
		_, err = q.Where(q.ID.Eq(id)).UpdateSimple(
			q.Status.Value(string(enums.PaperImportStatusQueued)), q.Activity.Value("等待处理"),
			q.ProgressEvents.Value(addImportEvent(r.ProgressEvents, "retry", "已重新提交识别任务")),
			q.CanIgnoreUnreadable.Value(false), q.ErrorMessage.Value(""),
		)
		return err
	})
}

func newImportQuestion(q dto.Question) dto.Question {
	q.ID = ""
	q.UpdatedAt = time.Time{}
	q.Options = slices.Clone(q.Options)
	for i := range q.Options {
		q.Options[i].ClientID = q.Options[i].ID
		q.Options[i].ID = 0
	}
	return q
}

func defaultImportPoints(it *dto.PaperImportItem) {
	if !it.Modified && it.Points == 0 {
		it.Points = 1
		it.DefaultPoints = true
	}
}

func reviewImportItem(it *dto.PaperImportItem) {
	defaultImportPoints(it)
	it.Problem = ""
	if it.Excluded {
		return
	}
	if it.Points != math.Trunc(it.Points) || it.Points < 1 ||
		it.Points > float64(questionenum.QuestionPointsMax) {
		it.Problem = fmt.Sprintf("每题分值须为 1 至 %d 的整数", questionenum.QuestionPointsMax)
		return
	}
	q := newImportQuestion(it.Question)
	if err := validateQuestion(&q); err != nil {
		it.Problem = importErrorMessage(err)
	}
}

func reviewImportDraft(d *dto.PaperImportDraft) {
	for i := range d.Items {
		reviewImportItem(&d.Items[i])
	}
}

func checkImportRevision(r *model.PaperImport, revision int) error {
	if err := available(r); err != nil {
		return err
	}
	if r.Status != enums.PaperImportStatusReview || r.Revision != revision {
		return conflict("草稿状态或版本已变化，请重新打开校对稿")
	}
	return nil
}

func (*paperService) SaveImport(
	s *Scope,
	id uint64,
	rev int,
	d dto.PaperImportDraft,
	order []string,
) (dto.PaperImportDetail, error) {
	var out dto.PaperImportDetail
	err := s.Tx(func(tx *Scope) error {
		r, _, err := PaperService.lockImportAndTask(tx, id)
		if err != nil {
			return err
		}
		if err = checkImportRevision(r, rev); err != nil {
			return err
		}
		if len(d.Items) > 2000 {
			return invalid("校对稿最多保留 2000 项（含排除项）")
		}
		old, err := PaperService.loadPaperDraft(tx, r)
		if err != nil {
			return err
		}
		if len(order) > 2000 {
			return invalid("校对稿最多保留 2000 项")
		}
		d.Items, err = mergeDraftItems(old.Items, d.Items, order)
		if err != nil {
			return err
		}
		if err = aitask.ValidateAssets(tx.DB, r.AITaskID, PaperAssetRefs(d, true)); err != nil {
			if errors.Is(err, aitask.ErrConflict) {
				return invalid("试卷素材不属于本次导入或已失效，请检查题目")
			}
			return err
		}
		reviewImportDraft(&d)
		data, err := PaperService.writeImportRows(tx, id, old.Items, d, false)
		if err != nil {
			return err
		}
		q := tx.Q.PaperImport
		expires := importExpiry()
		_, err = q.Where(q.ID.Eq(id)).
			UpdateSimple(PaperService.importDraftFields(tx, data, d, rev+1, expires)...)
		if err != nil {
			return err
		}
		if err = aitask.Retain(tx.DB, r.AITaskID, expires); err != nil {
			return err
		}
		out, err = PaperService.Import(tx, id)
		return err
	})
	return out, err
}

func (*paperService) PublishImport(s *Scope, id uint64, rev int) (uint64, error) {
	var paperID uint64
	var released bool
	err := s.Tx(func(tx *Scope) error {
		r, _, err := PaperService.lockImportAndTask(tx, id)
		if err != nil {
			return err
		}
		if err = CheckPermission(tx.DB, s.User, constant.PermissionTrainingContent); err != nil {
			return err
		}
		if r.Status == enums.PaperImportStatusPublished {
			paperID = r.PaperID
			return nil
		}
		if err = checkImportRevision(r, rev); err != nil {
			return err
		}
		if err = lockOrganizationTreeWrites(tx); err != nil {
			return err
		}
		d, err := PaperService.loadPaperDraft(tx, r)
		if err != nil {
			return err
		}
		m := dto.Material{NamedItem: dto.NamedItem{Name: strings.TrimSpace(d.Title)}}
		for i, it := range d.Items {
			if it.Excluded {
				continue
			}
			reviewImportItem(&it)
			if it.Problem != "" {
				return invalid(fmt.Sprintf("第 %d 题：%s", i+1, it.Problem))
			}
		}
		for _, it := range d.Items {
			if it.Excluded {
				continue
			}
			var qid string
			if err = QuestionService.writeQuestion(tx, newImportQuestion(it.Question), &qid); err != nil {
				return err
			}
			m.Items = append(
				m.Items,
				dto.MaterialItem{
					QuestionID:    qid,
					Points:        int(it.Points),
					DefaultPoints: it.DefaultPoints,
				},
			)
		}
		if err = PaperService.writePaper(tx, m, &paperID); err != nil {
			return err
		}
		if err = PaperService.adoptPaperAssets(tx, r.AITaskID, paperID, d); err != nil {
			return err
		}
		if err = aitask.Release(tx.DB, r.AITaskID); err != nil {
			return err
		}
		released = true
		q := tx.Q.PaperImport
		_, err = q.Where(q.ID.Eq(id)).
			UpdateSimple(q.Status.Value(string(enums.PaperImportStatusPublished)), q.Activity.Value("已发布"), q.PaperID.Value(paperID), q.ExpiresAt.Value(importExpiry()))
		return err
	})
	if err == nil && released {
		aitask.NotifyRelease()
	}
	return paperID, err
}

func importErrorMessage(err error) string {
	var cause *httpx.CodeError
	if errors.As(err, &cause) {
		return cause.Message
	}
	return "试题校验失败"
}
