package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"learnify/server/internal/aitask"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	cw "learnify/shared/courseware"
)

var CoursewareService = &coursewareService{}

type coursewareService struct{}

type CoursewareView struct {
	DraftID     uint64             `json:"draftId,omitempty"`
	DraftTitle  string             `json:"draftTitle,omitempty"`
	DraftIssue  string             `json:"draftIssue,omitempty"`
	Issue       string             `json:"issue,omitempty"`
	Sources     []CoursewareSource `json:"sources,omitempty"`
	Files       []string           `json:"files,omitempty"`
	Partial     string             `json:"partial,omitempty"`
	Prompt      string             `json:"prompt,omitempty"`
	Turns       []cw.Turn          `json:"turns,omitempty"`
	ID          uint64             `json:"id"`
	Title       string             `json:"title"`
	Status      string             `json:"status"`
	Progress    int                `json:"progress"`
	Activity    string             `json:"activity"`
	Revision    int                `json:"revision"`
	UpdatedAt   time.Time          `json:"updatedAt"`
	Legacy      bool               `json:"legacy,omitempty"`
	Activities  []string           `json:"activities,omitempty"`
	Subtitle    string             `json:"subtitle,omitempty"`
	CourseTitle string             `json:"courseTitle,omitempty"`
}

func view(row *model.Courseware) CoursewareView {
	// Older studios left unnumbered snapshots in review. They remain
	// available as working drafts without blocking the conversation.
	if row.Status == "review" {
		row.Status = "ready"
	}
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
func (*coursewareService) List(s *Scope, before uint64) ([]CoursewareView, error) {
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

func (*coursewareService) ownedCourseware(
	s *Scope,
	id uint64,
	locked bool,
) (*model.Courseware, error) {
	q := s.Q.Courseware
	query := q.Where(q.ID.Eq(id), q.CreatedBy.Eq(s.User))
	if locked {
		query = query.Clauses(lock)
	}
	return query.First()
}
func (*coursewareService) Get(s *Scope, id uint64) (CoursewareView, error) {
	row, e := CoursewareService.ownedCourseware(s, id, false)
	if e != nil {
		return CoursewareView{}, e
	}
	out := view(row)
	if row.Revision > 0 {
		var c cw.Content
		if json.Unmarshal([]byte(row.Content), &c) != nil {
			return out, invalid("课件源稿无效")
		}
		if c.Version != cw.Version {
			out.Legacy = true
			out.Turns, e = CoursewareService.turns(s, id)
			return out, e
		}
		out.CourseTitle, out.Subtitle = c.Title, c.Subtitle
		out.Issue = verificationIssue(c)
	}
	out.Turns, e = CoursewareService.turns(s, id)
	if e != nil {
		return out, e
	}
	draft, e := CoursewareService.workingDraft(s, id)
	if e != nil {
		return out, e
	}
	if draft != nil {
		out.DraftID, out.DraftTitle = draft.id, draft.content.Title
		out.DraftIssue = verificationIssue(draft.content)
	}
	if row.Status != "ready" {
		a := s.Q.AITask
		task, err := a.Select(a.Input, a.Result).Where(a.ID.Eq(row.AITaskID)).First()
		if err != nil {
			return out, err
		}
		var in cw.Input
		if json.Unmarshal([]byte(task.Input), &in) == nil {
			out.Prompt = in.Instruction
			out.Files = in.Attachments
			if in.Instruction == "" {
				out.Files = in.Files
			}
			if out.Prompt == "" {
				out.Prompt = in.Settings.Prompt
			}
		}
		if row.Revision == 0 && len(out.Turns) == 0 &&
			(row.Status == "failed" || row.Status == "cancelled") {
			var settings cw.Settings
			if json.Unmarshal([]byte(row.Settings), &settings) == nil {
				out.Prompt = settings.Prompt
			}
			out.Sources, e = CoursewareService.coursewareSources(s, id)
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
	return out, e
}
func (*coursewareService) turns(s *Scope, id uint64) ([]cw.Turn, error) {
	q := s.Q.CoursewareTurn
	rows, e := q.Where(q.CoursewareID.Eq(id)).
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

// Questions do not replace an outline awaiting confirmation.
func pendingOutline(turns []cw.Turn) *cw.Turn {
	for i := len(turns) - 1; i >= 0; i-- {
		switch turns[i].Intent {
		case cw.Answer:
			continue
		case cw.Outline:
			return &turns[i]
		default:
			return nil
		}
	}
	return nil
}

func coursewareTurn(row *model.CoursewareTurn) (cw.Turn, error) {
	turn := cw.Turn{ID: row.ID, Intent: cw.Intent(row.Intent),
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

func (*coursewareService) Snapshot(s *Scope, id uint64, v int) (*cw.Content, error) {
	if _, err := CoursewareService.ownedCourseware(s, id, false); err != nil {
		return nil, err
	}
	q := s.Q.CoursewareTurn
	r, err := q.Where(q.CoursewareID.Eq(id), q.Revision.Eq(v), q.Revision.Gt(0)).First()
	if err != nil {
		return nil, err
	}
	var c cw.Content
	if json.Unmarshal([]byte(r.Content), &c) != nil || c.ValidateSource() != nil {
		return nil, invalid("源稿格式无效，请新建课件")
	}
	return &c, nil
}
func (*coursewareService) remember(s *Scope, id uint64, t cw.Turn, data string) error {
	files, _ := json.Marshal(t.Files)
	activities, _ := json.Marshal(t.Activities)
	return s.Q.CoursewareTurn.Create(
		&model.CoursewareTurn{
			CoursewareID: id,
			Prompt:       t.Prompt, Intent: string(t.Intent),
			Reply:      t.Reply,
			Files:      string(files),
			Activities: string(activities),
			Revision:   t.Revision,
			Content:    data,
		},
	)
}
func checkCoursewareRevision(row *model.Courseware, revision int) error {
	if row.Status == "running" || row.Status == "queued" ||
		row.Revision != revision {
		return conflict("课件正在生成或已更新，请重新打开")
	}
	return nil
}

func (*coursewareService) Chat(
	s *Scope,
	id uint64,
	revision int,
	instruction, key string,
	baseRevision *int, turnID uint64,
	files []Material,
) error {
	row, e := CoursewareService.ownedCourseware(s, id, false)
	if e != nil {
		return e
	}
	if len([]rune(instruction)) > 3000 || strings.TrimSpace(instruction) == "" {
		return invalid("请填写对话内容")
	}
	in := cw.Input{Revision: revision, Instruction: instruction}
	if json.Unmarshal([]byte(row.Settings), &in.Settings) != nil {
		return invalid("对话信息无效")
	}
	if e = checkCoursewareRevision(row, revision); e != nil {
		return e
	}
	in.Course, in.BaseRevision, e = CoursewareService.chatSource(s, row, baseRevision)
	if e != nil {
		return e
	}
	turns, err := CoursewareService.turns(s, id)
	if err != nil {
		return err
	}
	if len(turns) == 0 || turns[len(turns)-1].ID != turnID {
		return conflict("对话已更新，请刷新后再发送")
	}
	plan := pendingOutline(turns)
	in.History = turns[max(0, len(turns)-10):]
	if plan != nil && plan.ID < in.History[0].ID {
		in.History = append([]cw.Turn{*plan}, in.History[1:]...)
	}
	assets, e := CoursewareService.coursewareSources(s, id)
	if e != nil {
		return e
	}
	for _, file := range assets {
		in.Files = append(in.Files, file.Name)
	}
	if in.Course == nil && len(assets)+len(files) > maxMaterials {
		return invalid("制作前最多保留五份参考资料")
	}
	digest, e := materials(files, &in.Attachments)
	if e != nil {
		return e
	}
	task, e := CoursewareService.generationTask(
		s,
		in,
		key,
		fmt.Sprintf("%d/%d/%s", id, revision, digest),
	)
	if e != nil {
		return e
	}
	if task.ID != 0 {
		return nil
	}
	staged, e := stageMaterials(s, files)
	defer aitask.DiscardInputs(s.DB, staged)
	if e != nil {
		return e
	}
	return s.Tx(func(tx *Scope) error {
		current, e := CoursewareService.ownedCourseware(tx, id, true)
		if e != nil {
			return e
		}
		if e = checkCoursewareRevision(current, revision); e != nil {
			return e
		}
		if current.AITaskID != row.AITaskID {
			return conflict("对话已更新，请刷新后再操作")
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
			if in.Course == nil {
				if e = CoursewareService.attachSource(tx, id, space.ID, len(assets)+i+1, files[i], file.ID); e != nil {
					return e
				}
				continue
			}
			f := tx.Q.AIWorkspaceFile
			res, err := f.Where(f.ID.Eq(file.ID), f.WorkspaceID.Eq(0), f.Status.Eq(string(model.FilePending))).
				UpdateSimple(f.WorkspaceID.Value(space.ID), f.Status.Value(string(model.FileReady)), f.Path.Value("inputs/"+strconv.Itoa(len(assets)+i+1)))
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
			UpdateSimple(q.AITaskID.Value(task.ID), q.Status.Value("queued"), q.Activity.Value("正在排队"), q.Progress.Value(0))
		return e
	})
}
func (*coursewareService) Cancel(s *Scope, id uint64) error {
	row, e := CoursewareService.ownedCourseware(s, id, false)
	if e != nil {
		return e
	}
	return (aitask.Registry{CoursewareKey: CoursewareTask()}).Cancel(s.DB, row.AITaskID, s.User)
}

func (*coursewareService) Pack(
	s *Scope,
	id uint64,
	revision int,
) (dto.ScormPackage, error) {
	var out dto.ScormPackage
	row, e := CoursewareService.ownedCourseware(s, id, false)
	if e != nil {
		return out, e
	}
	if e = checkCoursewareRevision(row, revision); e != nil {
		return out, e
	}
	var content cw.Content
	if json.Unmarshal([]byte(row.Content), &content) != nil || !content.Verified() {
		return out, conflict("课件通过试学后才能导出或创建课程")
	}
	p := s.Q.CourseScormPackage
	pkg, e := p.Where(p.CoursewareID.Eq(id), p.CoursewareRevision.Eq(revision)).First()
	if e == nil {
		return CourseService.ScormInfo(s, pkg.ID, pkg.Status == "failed")
	}
	if !missing(e) {
		return out, e
	}
	data, e := cw.Pack(content)
	if e != nil {
		return out, e
	}
	return CourseService.storeScorm(s,
		"courseware-"+strconv.FormatUint(id, 10)+"-v"+strconv.Itoa(revision)+".zip",
		bytes.NewReader(data),
		int64(len(data)),
		&id,
		revision,
	)
}

func (*coursewareService) Rename(s *Scope, id uint64, name string) error {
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

func (*coursewareService) Delete(s *Scope, id uint64) error {
	return s.Tx(func(tx *Scope) error {
		row, e := CoursewareService.ownedCourseware(tx, id, true)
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
		if e = CoursewareService.discardCoursewareSources(tx, id, nil); e != nil {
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

func verificationIssue(c cw.Content) string {
	if c.Verified() {
		return ""
	}
	if c.Verification != nil && c.Verification.Issue != "" {
		return c.Verification.Issue
	}
	return "课件尚未通过试学"
}

// A snapshot without a version is a working draft. A newer saved version
// supersedes it. Ordinary conversation turns never change the working copy.
type workingDraft struct {
	id      uint64
	content cw.Content
}

func (*coursewareService) workingDraft(s *Scope, id uint64) (*workingDraft, error) {
	q := s.Q.CoursewareTurn
	row, err := q.Select(q.ID, q.Revision).
		Where(q.CoursewareID.Eq(id), q.Content.Neq("")).Order(q.ID.Desc()).First()
	if missing(err) || err == nil && row.Revision > 0 {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row, err = q.Select(q.ID, q.Content).Where(q.ID.Eq(row.ID), q.CoursewareID.Eq(id)).First()
	if err != nil {
		return nil, err
	}
	d := workingDraft{id: row.ID}
	if json.Unmarshal([]byte(row.Content), &d.content) != nil || d.content.ValidateSource() != nil {
		return nil, invalid("草稿格式无效")
	}
	return &d, nil
}

func (*coursewareService) chatSource(
	s *Scope,
	row *model.Courseware,
	selected *int,
) (*cw.Content, int, error) {
	if selected == nil || *selected == 0 {
		d, err := CoursewareService.workingDraft(s, row.ID)
		if err != nil {
			return nil, 0, err
		}
		if d != nil {
			return &d.content, 0, nil
		}
		if row.Revision == 0 {
			return nil, 0, nil
		}
	}
	base := row.Revision
	if selected != nil {
		base = *selected
	}
	if base < 1 || base > row.Revision {
		return nil, 0, conflict("预览版本已变化，请刷新后重试")
	}
	if base != row.Revision {
		c, err := CoursewareService.Snapshot(s, row.ID, base)
		return c, base, err
	}
	var c cw.Content
	if json.Unmarshal([]byte(row.Content), &c) != nil || c.ValidateSource() != nil {
		return nil, 0, invalid("课件尚未就绪")
	}
	return &c, base, nil
}

func (*coursewareService) Preview(
	s *Scope,
	id uint64,
	revision int,
	draftID uint64,
) (string, error) {
	if draftID == 0 {
		c, e := CoursewareService.Snapshot(s, id, revision)
		if e != nil {
			return "", e
		}
		return cw.Preview(*c)
	}
	if _, e := CoursewareService.ownedCourseware(s, id, false); e != nil {
		return "", e
	}
	d, e := CoursewareService.workingDraft(s, id)
	if e != nil {
		return "", e
	}
	if d == nil || d.id != draftID {
		return "", conflict("草稿已更新，请刷新后重试")
	}
	return cw.Preview(d.content)
}

func (*coursewareService) applyCoursewareResult(
	s *Scope,
	row *model.Courseware,
	in cw.Input,
	u cw.Update,
) error {
	row.Status, row.Progress, row.Activity = "ready", 100, "已回复"
	turn := cw.Turn{
		Prompt:     in.Instruction,
		Files:      in.Attachments,
		Reply:      u.Reply,
		Intent:     u.Intent,
		Activities: u.Activities,
	}
	if turn.Prompt == "" {
		turn.Prompt, turn.Files = in.Settings.Prompt, in.Files
	}
	if u.Intent.IsMessage() {
		return CoursewareService.remember(s, row.ID, turn, "")
	}
	c := u.Content
	if u.Intent == cw.Restore {
		// The agent can name a version but cannot supply or alter its contents.
		if row.Revision != in.Revision {
			return conflict("版本已变化")
		}
		src, err := CoursewareService.Snapshot(s, row.ID, u.Restore)
		if err != nil && !missing(err) {
			return err
		}
		if src == nil || !src.Verified() {
			turn.Reply = "这个版本尚未通过试学，已保留当前版本。"
			return CoursewareService.remember(s, row.ID, turn, "")
		}
		c = src
		turn.Reply = fmt.Sprintf("已恢复版本 %d，保存为版本 %d。", u.Restore, row.Revision+1)
	} else if in.BaseRevision > 0 && in.Course != nil && in.Course.Verified() && in.Course.SameDraft(*c) {
		// A check never downgrades a published source or creates a new version.
		return CoursewareService.remember(s, row.ID, turn, "")
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if !c.Verified() {
		row.Activity = "已保留草稿"
		if row.Revision == 0 {
			row.Title = c.Title
		}
		return CoursewareService.remember(s, row.ID, turn, string(raw))
	}
	row.Revision++
	row.Title, row.Content, row.Activity = c.Title, string(raw), "已保存"
	turn.Revision = row.Revision
	return CoursewareService.remember(s, row.ID, turn, row.Content)
}
