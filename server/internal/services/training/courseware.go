package training

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	cw "learnify/shared/courseware"
)

type CoursewareTurn struct {
	ID         uint64    `json:"id,omitempty"`
	Intent     string    `json:"intent,omitempty"`
	Activities []string  `json:"activities,omitempty"`
	Files      []string  `json:"files,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	Prompt     string    `json:"prompt"`
	Reply      string    `json:"reply"`
	Revision   int       `json:"revision"`
}

type CoursewareView struct {
	DraftID     uint64             `json:"draftId,omitempty"`
	DraftTitle  string             `json:"draftTitle,omitempty"`
	DraftIssue  string             `json:"draftIssue,omitempty"`
	Issue       string             `json:"issue,omitempty"`
	Sources     []CoursewareSource `json:"sources,omitempty"`
	Files       []string           `json:"files,omitempty"`
	Partial     string             `json:"partial,omitempty"`
	Prompt      string             `json:"prompt,omitempty"`
	Turns       []CoursewareTurn   `json:"turns,omitempty"`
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
		var c cw.Content
		if json.Unmarshal([]byte(row.Content), &c) != nil {
			return out, invalid("课件源稿无效")
		}
		if c.Version != cw.Version {
			out.Legacy = true
			out.Turns, e = s.turns(id)
			return out, e
		}
		out.CourseTitle, out.Subtitle = c.Title, c.Subtitle
		out.Issue = verificationIssue(c)
	}
	out.Turns, e = s.turns(id)
	if e != nil {
		return out, e
	}
	draft, e := s.workingDraft(id)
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
		type courseSettings struct {
			Prompt string `json:"prompt"`
		}
		var in struct {
			Settings    courseSettings `json:"settings"`
			Instruction string         `json:"instruction"`
			Files       []string       `json:"files"`
			Attachments []string       `json:"attachments"`
		}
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
			var settings courseSettings
			if json.Unmarshal([]byte(row.Settings), &settings) == nil {
				out.Prompt = settings.Prompt
			}
			out.Sources, e = s.coursewareSources(id)
			if e != nil {
				return out, e
			}
		}
		var u struct {
			Reply      string   `json:"reply"`
			Activities []string `json:"activities"`
		}
		if json.Unmarshal([]byte(task.Result), &u) == nil {
			out.Partial = u.Reply
			out.Activities = u.Activities
		}
	}
	return out, e
}
func (s *Service) turns(id uint64) ([]CoursewareTurn, error) {
	q := s.Q.CoursewareTurn
	rows, e := q.Where(q.CoursewareID.Eq(id)).
		Omit(q.Content).
		Order(q.ID).
		Find()
	var out []CoursewareTurn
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
func coursewareTurn(row *model.CoursewareTurn) (CoursewareTurn, error) {
	turn := CoursewareTurn{ID: row.ID, Intent: row.Intent,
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
	if json.Unmarshal([]byte(r.Content), &c) != nil || c.ValidateSource() != nil {
		return nil, invalid("源稿格式无效，请新建课件")
	}
	return &c, nil
}
func checkCoursewareRevision(row *model.Courseware, revision int) error {
	if row.Status == "running" || row.Status == "queued" ||
		row.Revision != revision {
		return conflict("课件正在生成或已更新，请重新打开")
	}
	return nil
}

func (s *Service) PackCourseware(id uint64, revision int) (dto.ScormPackage, error) {
	var out dto.ScormPackage
	row, e := s.ownedCourseware(id, false)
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
		return s.ScormInfo(pkg.ID, pkg.Status == "failed")
	}
	if !missing(e) {
		return out, e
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
		if e = tx.discardCoursewareSources(id); e != nil {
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
