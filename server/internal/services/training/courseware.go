package training

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/services/aitask"
	cw "learnify/shared/courseware"
)

type CoursewareView struct {
	Proposal    *CoursewareProposal `json:"proposal,omitempty"`
	Ask         bool                `json:"ask,omitempty"`
	Sources     []CoursewareSource  `json:"sources,omitempty"`
	Files       []string            `json:"files,omitempty"`
	Partial     string              `json:"partial,omitempty"`
	Prompt      string              `json:"prompt,omitempty"`
	Turns       []cw.Turn           `json:"turns,omitempty"`
	ID          uint64              `json:"id"`
	Title       string              `json:"title"`
	Status      string              `json:"status"`
	Progress    int                 `json:"progress"`
	Activity    string              `json:"activity"`
	Revision    int                 `json:"revision"`
	UpdatedAt   time.Time           `json:"updatedAt"`
	Retryable   bool                `json:"retryable,omitempty"`
	Legacy      bool                `json:"legacy,omitempty"`
	Activities  []string            `json:"activities,omitempty"`
	Subtitle    string              `json:"subtitle,omitempty"`
	CourseTitle string              `json:"courseTitle,omitempty"`
}

func view(row *model.Courseware) CoursewareView {
	if row.Name != "" {
		row.Title = row.Name
	}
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
		var c struct {
			Version         int
			Title, Subtitle string
		}
		if json.Unmarshal([]byte(row.Content), &c) != nil {
			return out, invalid("课件源稿无效")
		}
		if c.Version != cw.Version {
			out.Legacy = true
			out.Turns, e = s.turns(id)
			return out, e
		}
		out.CourseTitle, out.Subtitle = c.Title, c.Subtitle
	}
	if row.Status == "review" {
		out.Proposal, e = s.proposal(id)
		if e != nil {
			return out, e
		}
	} else if row.Status != "ready" {
		a := s.Q.AITask
		task, err := a.Select(a.Input, a.Result, a.Version, a.Deadline).Where(a.ID.Eq(row.AITaskID)).First()
		if err != nil {
			return out, err
		}
		out.Retryable = row.Status == "failed" && task.Version == cw.Key.Version && task.Deadline.After(time.Now())
		var in cw.Input
		if json.Unmarshal([]byte(task.Input), &in) == nil {
			out.Ask = in.Ask
			out.Prompt = in.Instruction
			out.Files = in.Attachments
			if in.Course == nil {
				out.Files = in.Files
			}
			if out.Prompt == "" {
				out.Prompt = in.Settings.Prompt
			}
		}
		if row.Revision == 0 && (row.Status == "failed" || row.Status == "cancelled") {
			var settings cw.Settings
			if json.Unmarshal([]byte(row.Settings), &settings) == nil {
				out.Prompt = settings.Prompt
			}
			out.Sources, e = s.coursewareSources(id)
			if e != nil {
				return out, e
			}
		}
		var u cw.Update
		if json.Unmarshal([]byte(task.Result), &u) == nil {
			out.Partial = u.Reply
			out.Activities = u.Activities
		}
	}
	out.Turns, e = s.turns(id)
	return out, e
}
func (s *Service) turns(id uint64) ([]cw.Turn, error) {
	q := s.Q.CoursewareTurn
	rows, e := q.Where(q.CoursewareID.Eq(id), q.Where(q.Revision.Gt(0)).Or(q.Content.Eq(""))).
		Omit(q.Content).
		Order(q.ID).
		Find()
	var out []cw.Turn
	for _, r := range rows {
		turn, err := coursewareTurn(r)
		if err != nil {
			return nil, err
		}
		out = append(out, turn)
	}
	return out, e
}

func coursewareTurn(row *model.CoursewareTurn) (cw.Turn, error) {
	turn := cw.Turn{
		Prompt:    row.Prompt,
		Reply:     row.Reply,
		Revision:  row.Revision,
		CreatedAt: row.CreatedAt,
	}
	if row.Focus != "" {
		turn.Prompt = "引用「" + row.Focus + "」\n" + turn.Prompt
	}
	if row.Activities != "" {
		if err := json.Unmarshal([]byte(row.Activities), &turn.Activities); err != nil {
			return turn, err
		}
	}
	if row.Files != "" {
		if err := json.Unmarshal([]byte(row.Files), &turn.Files); err != nil {
			return turn, err
		}
	}
	return turn, nil
}

func (s *Service) Snapshot(id uint64, v int) (*cw.Content, error) {
	if _, err := s.ownedCourseware(id, false); err != nil {
		return nil, err
	}
	q := s.Q.CoursewareTurn
	r, err := q.Where(q.CoursewareID.Eq(id), q.Revision.Eq(v), q.Revision.Gt(0)).First()
	if err != nil {
		return nil, err
	}
	var c cw.Content
	if json.Unmarshal([]byte(r.Content), &c) != nil || c.Validate() != nil {
		return nil, invalid("源稿格式无效，请新建课件")
	}
	return &c, nil
}
func (s *Service) remember(id uint64, t cw.Turn, data string) error {
	files, _ := json.Marshal(t.Files)
	activities, _ := json.Marshal(t.Activities)
	return s.Q.CoursewareTurn.Create(
		&model.CoursewareTurn{
			CoursewareID: id,
			Prompt:       t.Prompt,
			Reply:        t.Reply,
			Files:        string(files),
			Activities:   string(activities),
			Revision:     t.Revision,
			Content:      data,
		},
	)
}
func editable(row *model.Courseware, revision int) error {
	if row.Status == "review" {
		return conflict("请先采用或放弃待确认的修改")
	}
	if row.Status == "running" || row.Status == "queued" || row.Revision == 0 ||
		row.Revision != revision {
		return conflict("课件正在生成或已更新，请重新打开")
	}
	return nil
}

func (s *Service) RestoreCourseware(id uint64, revision, restore int) error {
	c, err := s.Snapshot(id, restore)
	if err != nil {
		return err
	}
	return s.Tx(func(tx *Service) error {
		row, e := tx.ownedCourseware(id, true)
		if e != nil {
			return e
		}
		if e = editable(row, revision); e != nil {
			return e
		}
		if restore >= revision {
			return invalid("请选择之前的版本")
		}
		return tx.saveDraft(
			id,
			*c,
			&cw.Turn{Reply: fmt.Sprintf("已恢复版本 %d", restore), Revision: revision + 1},
		)
	})
}

func (s *Service) ChatCourseware(
	id uint64,
	revision int,
	instruction, key string,
	ask bool,
	files []Material,
) error {
	row, e := s.ownedCourseware(id, false)
	if e != nil {
		return e
	}
	if len([]rune(instruction)) > 3000 || strings.TrimSpace(instruction) == "" {
		return invalid("请填写修改要求")
	}
	var in cw.Input
	var c cw.Content
	if json.Unmarshal([]byte(row.Settings), &in.Settings) != nil ||
		json.Unmarshal([]byte(row.Content), &c) != nil || c.Validate() != nil {
		return invalid("课件尚未就绪")
	}
	in.Settings.Title = row.Title
	in.Ask = ask
	in.Instruction = instruction
	c.Verification = nil
	in.Course = &c
	turns, err := s.turns(id)
	if err != nil {
		return err
	}
	in.History = turns[max(0, len(turns)-10):]
	assets, e := s.coursewareSources(id)
	if e != nil {
		return e
	}
	for _, file := range assets {
		in.Files = append(in.Files, file.Name)
	}
	digest, e := materials(files, &in.Attachments)
	if e != nil {
		return e
	}
	task, e := s.generationTask(in, key, fmt.Sprintf("%d/%d/%s", id, revision, digest))
	if e != nil {
		return e
	}
	if task.ID != 0 {
		return nil
	}
	staged, e := s.stageMaterials(files)
	defer aitask.DiscardInputs(s.DB, staged)
	if e != nil {
		return e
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
		for i, file := range staged {
			f := tx.Q.AIWorkspaceFile
			res, err := f.Where(f.ID.Eq(file.ID), f.WorkspaceID.Eq(0), f.Status.Eq("pending")).
				UpdateSimple(f.WorkspaceID.Value(space.ID), f.Status.Value("ready"), f.Path.Value("inputs/"+strconv.Itoa(len(assets)+i+1)))
			if err != nil {
				return err
			}
			if res.RowsAffected != 1 {
				return aitask.ErrConflict
			}
		}
		for i, ref := range assets {
			if e = aitask.Reference(tx.DB, space.ID, ref.AttachmentID, "inputs/"+strconv.Itoa(i+1)); e != nil {
				return e
			}
		}
		q := tx.Q.Courseware
		_, e = q.Where(q.ID.Eq(id)).
			UpdateSimple(q.AITaskID.Value(task.ID), q.Status.Value("queued"), q.Activity.Value("正在理解修改要求"), q.Progress.Value(0))
		return e
	})
}
func (s *Service) ControlCourseware(id uint64, cancel bool) error {
	row, e := s.ownedCourseware(id, false)
	if e != nil {
		return e
	}
	if cancel {
		return (aitask.Registry{cw.Key: CoursewareTask()}).Cancel(
			s.DB,
			row.AITaskID,
			s.User,
		)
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
		if t.Version != cw.Key.Version {
			return conflict("旧版任务请重新编辑后发送")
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
func (s *Service) PreviewCourseware(id uint64, revision int, proposalID uint64) (string, error) {
	if proposalID == 0 {
		c, e := s.Snapshot(id, revision)
		if e != nil {
			return "", e
		}
		return cw.Preview(*c)
	}
	row, e := s.ownedCourseware(id, false)
	if e != nil {
		return "", e
	}
	if row.Status != "review" || row.Revision != revision {
		return "", conflict("课件已更新")
	}
	proposal, e := s.proposal(id)
	if e != nil {
		return "", e
	}
	if proposal.ID != proposalID {
		return "", conflict("修改已更新")
	}
	return cw.Preview(proposal.Content)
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
	data, e := cw.Pack(content)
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

func (s *Service) RenameCourseware(id uint64, name string) error {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 100 {
		return invalid("请输入 1 至 100 字的记录名称")
	}
	q := s.Q.Courseware
	result, e := q.Where(q.ID.Eq(id), q.CreatedBy.Eq(s.User)).UpdateSimple(q.Name.Value(name))
	if e == nil && result.RowsAffected == 0 {
		return invalid("创作记录不存在")
	}
	return e
}

func (s *Service) DeleteCourseware(id uint64) error {
	return s.Tx(func(tx *Service) error {
		row, e := tx.ownedCourseware(id, true)
		if e != nil {
			return e
		}
		if row.Status == "queued" || row.Status == "running" {
			return conflict("请先停止生成")
		}
		p := tx.Q.CourseScormPackage
		if _, e = p.Where(p.CoursewareID.Eq(id)).UpdateSimple(p.CoursewareID.Null(), p.CoursewareRevision.Value(0)); e != nil {
			return e
		}
		if e = tx.discardCoursewareSources(id, nil); e != nil {
			return e
		}
		t := tx.Q.CoursewareTurn
		if _, e = t.Where(t.CoursewareID.Eq(id)).Delete(); e != nil {
			return e
		}
		q := tx.Q.Courseware
		_, e = q.Where(q.ID.Eq(id)).Delete()
		return e
	})
}
