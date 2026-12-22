package training

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"strconv"
	"strings"
	"time"

	"learnify/server/internal/model"
	engine "learnify/server/internal/pkg/courseware"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/storage"
	cw "learnify/shared/courseware"
)

type CoursewareView struct {
	ID        uint64          `json:"id"`
	Title     string          `json:"title"`
	Status    string          `json:"status"`
	Progress  int             `json:"progress"`
	Activity  string          `json:"activity"`
	Revision  int             `json:"revision"`
	UpdatedAt time.Time       `json:"updatedAt"`
	Content   json.RawMessage `json:"content,omitempty"`
}

func view(row *model.Courseware) CoursewareView {
	return CoursewareView{
		ID:        row.ID,
		Title:     row.Title,
		Status:    row.Status,
		Progress:  row.Progress,
		Activity:  row.Activity,
		Revision:  row.Revision,
		UpdatedAt: row.UpdatedAt,
	}
}
func (s *Service) Coursewares(before uint64) ([]CoursewareView, error) {
	q := s.Q.Courseware
	query := q.Where(q.CreatedBy.Eq(s.User))
	if before > 0 {
		query = query.Where(q.ID.Lt(before))
	}
	rows, e := query.Omit(q.Content, q.Settings).Order(q.ID.Desc()).Limit(30).Find()
	if e != nil {
		return nil, e
	}
	out := make([]CoursewareView, 0, len(rows))
	for _, r := range rows {
		out = append(out, view(r))
	}
	return out, nil
}
func (s *Service) ownedCourseware(id uint64, locked bool) (*model.Courseware, error) {
	q := s.Q.Courseware
	query := q.Where(q.ID.Eq(id), q.CreatedBy.Eq(s.User))
	if locked {
		query = query.Clauses(lock)
	}
	return query.First()
}
func (s *Service) Courseware(id uint64) (CoursewareView, error) {
	row, e := s.ownedCourseware(id, false)
	if e != nil {
		return CoursewareView{}, e
	}
	out := view(row)
	if row.Revision > 0 {
		out.Content = json.RawMessage(row.Content)
	}
	return out, nil
}

func editable(row *model.Courseware, revision int) error {
	if row.Status == "running" || row.Status == "queued" || row.Revision == 0 ||
		row.Revision != revision {
		return conflict("课件正在生成或已更新，请重新打开")
	}
	return nil
}

func (s *Service) SaveCourseware(id uint64, revision int, c cw.Content) error {
	if e := c.Validate(); e != nil {
		return invalid(e.Error())
	}
	if _, e := s.images(id, &c, false); e != nil {
		return e
	}
	return s.Tx(func(tx *Service) error {
		row, e := tx.ownedCourseware(id, true)
		if e != nil {
			return e
		}
		if e = editable(row, revision); e != nil {
			return e
		}
		raw, e := json.Marshal(c)
		if e != nil || len(raw) > 2<<20 {
			return invalid("课件过大，请减少内容")
		}
		q := tx.Q.Courseware
		_, e = q.Where(q.ID.Eq(id)).
			UpdateSimple(q.Status.Value("ready"), q.Title.Value(c.Title), q.Content.Value(string(raw)), q.Revision.Add(1), q.Activity.Value("已保存"))
		return e
	})
}

func (s *Service) RewritePage(id uint64, revision int, page, instruction, key string) error {
	row, e := s.ownedCourseware(id, false)
	if e != nil {
		return e
	}
	if len(instruction) > 6000 || strings.TrimSpace(instruction) == "" {
		return invalid("请填写修改要求")
	}
	var in cw.Input
	var c cw.Content
	if json.Unmarshal([]byte(row.Settings), &in.Settings) != nil ||
		json.Unmarshal([]byte(row.Content), &c) != nil {
		return invalid("课件尚未就绪")
	}
	in.Settings.Title = row.Title
	in.Instruction = instruction
	for i, p := range c.Pages {
		if p.ID == page {
			in.Page = &c.Pages[i]
		}
	}
	if in.Page == nil {
		return invalid("页面不存在")
	}
	a := s.Q.CoursewareAsset
	assets, e := a.Where(a.CoursewareID.Eq(id), a.Source.Is(true)).Order(a.ID).Find()
	if e != nil {
		return e
	}
	for _, ref := range assets {
		f := s.Q.Attachment
		file, e := f.Where(f.ID.Eq(ref.AttachmentID)).First()
		if e != nil {
			return e
		}
		in.Files = append(in.Files, file.Name)
	}
	task, e := s.generationTask(in, key, fmt.Sprintf("%d/%d", id, revision))
	if e != nil {
		return e
	}
	if task.ID != 0 {
		return nil
	}
	return s.Tx(func(tx *Service) error {
		current, e := tx.ownedCourseware(id, true)
		if e != nil {
			return e
		}
		if e = editable(current, revision); e != nil {
			return e
		}
		task.BusinessID = strconv.FormatUint(id, 10)
		if e = aitask.Create(tx.DB, task, workspaceBytes()); e != nil {
			return e
		}
		space, e := aitask.Space(tx.DB, task.ID)
		if e != nil {
			return e
		}
		for i, ref := range assets {
			if e = aitask.Reference(tx.DB, space.ID, ref.AttachmentID, "inputs/"+strconv.Itoa(i+1)); e != nil {
				return e
			}
		}
		q := tx.Q.Courseware
		_, e = q.Where(q.ID.Eq(id)).
			UpdateSimple(q.AITaskID.Value(task.ID), q.Status.Value("queued"), q.Activity.Value("等待重新生成页面"), q.Progress.Value(0))
		return e
	})
}
func (s *Service) ControlCourseware(id uint64, cancel bool) error {
	row, e := s.ownedCourseware(id, false)
	if e != nil {
		return e
	}
	if cancel {
		return (aitask.Registry{cw.Key: CoursewareTask()}).Cancel(s.DB, row.AITaskID, s.User)
	}
	return s.Tx(func(tx *Service) error {
		t, e := aitask.LockTask(tx.DB, row.AITaskID, s.User)
		if e != nil {
			return e
		}
		current, e := tx.ownedCourseware(id, true)
		if e != nil {
			return e
		}
		if current.Status != "failed" || current.AITaskID != t.ID {
			return conflict("任务状态已变化")
		}
		if e = aitask.Resume(tx.DB, t, t.Input); e != nil {
			return conflict("任务已过期，请重新生成")
		}
		q := tx.Q.Courseware
		_, e = q.Where(q.ID.Eq(id)).
			UpdateSimple(q.Status.Value("queued"), q.Activity.Value("等待恢复生成"))
		return e
	})
}
func (s *Service) CoursewareImage(id uint64, data []byte) (string, error) {
	if _, e := s.ownedCourseware(id, false); e != nil {
		return "", e
	}
	cfg, kind, e := image.DecodeConfig(bytes.NewReader(data))
	if e != nil || (kind != "jpeg" && kind != "png") || cfg.Width > 2600 || cfg.Height > 2600 ||
		len(data) > 5<<20 {
		return "", invalid("请选择 5 MiB 以内、边长不超过 2600 像素的 PNG 或 JPG")
	}
	if kind == "jpeg" {
		kind = "jpg"
	}
	name := "image." + kind
	staged, e := aitask.StageInput(s.DB, storage.AgentWorkspace, name, data)
	if e != nil {
		return "", e
	}
	defer aitask.DiscardInputs(s.DB, []*model.AIWorkspaceFile{staged})
	var aid uint64
	e = s.Tx(func(tx *Service) error {
		var err error
		aid, err = aitask.AcceptInput(tx.DB, s.User, name, data, staged.ID)
		if err != nil {
			return err
		}
		return tx.Q.CoursewareAsset.Create(
			&model.CoursewareAsset{CoursewareID: id, AttachmentID: aid},
		)
	})
	return strconv.FormatUint(aid, 10), e
}

func (s *Service) images(id uint64, c *cw.Content, load bool) (map[string][]byte, error) {
	out := map[string][]byte{}
	a, f := s.Q.CoursewareAsset, s.Q.Attachment
	var total int
	for _, v := range c.Images() {
		if *v == "" {
			continue
		}
		if _, ok := out[*v]; ok {
			continue
		}
		aid, e := strconv.ParseUint(*v, 10, 64)
		if e != nil || aid == 0 {
			return nil, invalid("无效素材")
		}
		if _, e = a.Where(a.CoursewareID.Eq(id), a.Source.Is(false), a.AttachmentID.Eq(aid)).First(); e != nil {
			return nil, invalid("素材不属于当前课件")
		}
		file, e := f.Where(f.ID.Eq(aid)).First()
		if e != nil {
			return nil, e
		}
		total += int(file.Size)
		if total > 48<<20 {
			return nil, invalid("课件配图累计不能超过 48 MiB")
		}
		out[*v] = nil
		if load {
			loc := storage.Location{Provider: file.StorageType, ObjectKey: file.ObjectKey}
			stream, e := loc.Open(s.DB.Statement.Context)
			if e != nil {
				return nil, e
			}
			b, e := io.ReadAll(io.LimitReader(stream, file.Size+1))
			stream.Close()
			if e != nil || int64(len(b)) != file.Size {
				return nil, invalid("课件配图读取失败")
			}
			out[*v] = b
		}
	}
	return out, nil
}
func (s *Service) PreviewCourseware(id uint64, c cw.Content) (string, error) {
	if _, e := s.ownedCourseware(id, false); e != nil {
		return "", e
	}
	images, e := s.images(id, &c, true)
	if e != nil {
		return "", e
	}
	return engine.Preview(c, images)
}
func (s *Service) PackCourseware(id uint64, revision int) (dto.ScormPackage, error) {
	var out dto.ScormPackage
	row, e := s.ownedCourseware(id, false)
	if e != nil {
		return out, e
	}
	if e = editable(row, revision); e != nil {
		return out, e
	}
	p := s.Q.CourseScormPackage
	pkg, e := p.Where(p.CoursewareID.Eq(id), p.CoursewareRevision.Eq(revision)).First()
	if e == nil {
		return s.ScormInfo(pkg.ID, pkg.Status == "failed")
	}
	if !missing(e) {
		return out, e
	}
	var content cw.Content
	if json.Unmarshal([]byte(row.Content), &content) != nil || content.Validate() != nil {
		return out, invalid("请检查课件内容")
	}
	images, e := s.images(id, &content, true)
	if e != nil {
		return out, e
	}
	data, e := engine.Pack(content, images)
	if e != nil {
		return out, e
	}
	return s.storeScorm(
		"courseware-"+strconv.FormatUint(id, 10)+"-v"+strconv.Itoa(revision)+".zip",
		bytes.NewReader(data),
		int64(len(data)),
		&id,
		revision,
	)
}
