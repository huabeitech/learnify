package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"

	"learnify/server/internal/aitask"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/shared/agentapi"
	cw "learnify/shared/courseware"

	"gorm.io/gorm"
)

const (
	bodyFile   = "index.html"
	styleFile  = "style.css"
	scriptFile = "app.js"
	metaFile   = "metadata.json"
)

type coursewareMetadata struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Passing  int    `json:"passing"`
}

// No source, asset bytes or previous verification report in the model's JSON.
// The model reads just the files it needs through the project tools.
func projectInput(_ *gorm.DB, t *model.AITask) (json.RawMessage, error) {
	var in cw.Input
	if json.Unmarshal([]byte(t.Input), &in) != nil {
		return nil, aitask.ErrConflict
	}
	c := in.Course
	in.Course = nil
	hasBase := c != nil
	if c == nil {
		c = &cw.Content{Passing: 60}
	}
	m, _ := json.Marshal(
		coursewareMetadata{Title: c.Title, Subtitle: c.Subtitle, Passing: c.Passing},
	)
	p := agentapi.ProjectInput{
		Files: map[string]string{
			bodyFile:   c.HTML,
			styleFile:  c.CSS,
			scriptFile: c.JS,
			metaFile:   string(m),
		},
		Images: c.Assets,
	}
	for i, n := range append(in.Files, in.Attachments...) {
		p.Materials = append(p.Materials, agentapi.Material{Key: strconv.Itoa(i + 1), Name: n})
	}
	in.Files, in.Attachments = nil, nil
	for i := range in.History {
		in.History[i].Activities = nil
		in.History[i].Files = nil
		in.History[i].ID = 0
	}
	ctx := struct {
		cw.Input
		HasBase    bool     `json:"hasBase"`
		Steps      []string `json:"steps,omitempty"`
		Diagnostic string   `json:"diagnostic,omitempty"`
	}{Input: in, HasBase: hasBase, Steps: c.Steps}
	if v := c.Verification; v != nil {
		ctx.Diagnostic = v.Detail
	}
	// Leave room in the Skill input for the material index and diagnostics.
	for {
		p.Context, _ = json.Marshal(ctx)
		if len(p.Context) <= 32<<10 || len(ctx.History) == 0 {
			break
		}
		ctx.History = ctx.History[1:]
	}
	return json.Marshal(p)
}

type submission struct {
	Intent  cw.Intent `json:"intent"`
	Reply   string    `json:"reply"`
	Restore int       `json:"restore,omitempty"`
	Steps   []string  `json:"steps,omitempty"`
}

func strictJSON(data []byte, v any) bool {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
}

func assembleCourseware(in cw.Input, candidate agentapi.ProjectCandidate) (cw.Update, error) {
	var out submission
	if !strictJSON(candidate.Output, &out) {
		return cw.Update{}, errors.New("请按约定提交 intent、reply 和适用的 steps 或 restore")
	}
	u := cw.Update{Intent: out.Intent, Reply: out.Reply, Restore: out.Restore}
	switch out.Intent {
	case cw.Restore, cw.Answer, cw.Outline:
		if len(out.Steps) > 0 || !u.Acceptable(in) {
			return u, errors.New("请检查回复或恢复目标版本")
		}
		return u, nil
	case cw.Generate, cw.Verify:
		if out.Restore != 0 || out.Reply == "" {
			return u, errors.New("请提交简短的修改说明")
		}
	default:
		return u, errors.New("无效的操作类型")
	}
	f := candidate.Files
	var m coursewareMetadata
	required := []string{bodyFile, scriptFile, styleFile, metaFile}
	for _, path := range required {
		if _, ok := f[path]; !ok {
			return u, fmt.Errorf("缺少文件 %s", path)
		}
	}
	if len(f) != len(required) || !strictJSON([]byte(f[metaFile]), &m) {
		return u, errors.New("请填写有效的 metadata.json")
	}
	c := &cw.Content{Version: cw.Version, Title: m.Title, Subtitle: m.Subtitle, Passing: m.Passing,
		HTML: f[bodyFile], CSS: f[styleFile], JS: f[scriptFile], Steps: out.Steps}
	for _, id := range c.AssetIDs() {
		if c.Assets == nil {
			c.Assets = map[string][]byte{}
		}
		c.Assets[id] = candidate.Images[id]
	}
	if err := c.ValidateSource(); err != nil {
		return u, err
	}
	if u.Intent == cw.Verify && (in.Course == nil || !in.Course.SameDraft(*c)) {
		return u, errors.New("仅检查时不得修改文件")
	}
	u.Content = c
	return u, nil
}

func playback(c cw.Content) agentapi.ProjectPreview {
	return agentapi.ProjectPreview{Files: cw.PlaybackFiles(c), Test: c.Steps}
}

func previewCourseware(
	t *model.AITask,
	candidate agentapi.ProjectCandidate,
) (agentapi.ProjectPreview, error) {
	var in cw.Input
	if json.Unmarshal([]byte(t.Input), &in) != nil {
		return agentapi.ProjectPreview{}, aitask.ErrConflict
	}
	u, err := assembleCourseware(in, candidate)
	if err == nil && u.Content != nil {
		err = u.Content.ValidatePath()
	}
	if err != nil {
		return agentapi.ProjectPreview{Error: err.Error()}, nil
	}
	if u.Content == nil {
		return agentapi.ProjectPreview{}, nil
	}
	return playback(*u.Content), nil
}

func coursewareResult(in cw.Input, batch agentapi.ProjectUpdate) (cw.Update, error) {
	u, err := assembleCourseware(in, *batch.Candidate)
	if err != nil {
		return u, aitask.ErrConflict
	}
	u.Stage, u.Progress = batch.Activity, batch.Progress
	if u.Content == nil {
		return u, nil
	}
	report := batch.Report
	if report == nil {
		return u, aitask.ErrConflict
	}
	c := u.Content
	switch {
	case report.Summary != "":
		if report.Unavailable {
			report.Summary = "试运行环境暂不可用"
		}
		c.Verification = &cw.Verification{
			Issue:     report.Summary,
			Detail:    report.Issue,
			Path:      report.Path,
			Ambiguous: report.Ambiguous,
		}
		u.Reply = report.Summary + "。已保留草稿，可以继续修改或重新检查。"
		if in.Course != nil && in.Course.Verified() && in.Course.SameDraft(*c) {
			u.Reply = report.Summary + "。已保留原版本。"
		}
	case report.Unavailable || report.Issue != "" || report.Steps != len(c.Steps) || report.Digest != playback(*c).Digest():
		return u, aitask.ErrConflict
	default:
		c.Verification = &cw.Verification{Steps: report.Steps}
		message := fmt.Sprintf("手机和桌面均通过 %d 步试学，已验证完成状态与成绩", report.Steps)
		if u.Intent == cw.Verify {
			u.Reply = message + "。"
		} else {
			u.Activities = []string{message}
		}
	}
	if !u.Acceptable(in) {
		return u, aitask.ErrConflict
	}
	return u, nil
}

type coursewareSource struct {
	dto.CoursewareSource
	attachmentID uint64
}

func (*coursewareService) coursewareSources(s *Scope, id uint64) ([]coursewareSource, error) {
	a := s.Q.CoursewareAsset
	assets, e := a.Where(a.CoursewareID.Eq(id)).Order(a.ID).Find()
	if e != nil {
		return nil, e
	}
	var sources []coursewareSource
	for _, ref := range assets {
		f := s.Q.Attachment
		file, e := f.Where(f.ID.Eq(ref.AttachmentID)).First()
		if e != nil {
			return nil, e
		}
		sources = append(
			sources,
			coursewareSource{
				CoursewareSource: dto.CoursewareSource{ID: ref.ID, Name: file.Name},
				attachmentID:     file.ID,
			},
		)
	}
	return sources, nil
}

// Return removed private inputs to the staged-file cleaner after commit.
func (*coursewareService) discardCoursewareSources(s *Scope, id uint64, keep []uint64) error {
	a := s.Q.CoursewareAsset
	query := a.Where(a.CoursewareID.Eq(id))
	if len(keep) > 0 {
		query = query.Where(a.ID.NotIn(keep...))
	}
	assets, e := query.Find()
	if e != nil {
		return e
	}
	for _, asset := range assets {
		if e := discardMaterial(s, asset.AttachmentID); e != nil {
			return e
		}
	}
	_, e = query.Delete()
	return e
}

func (*coursewareService) retainedSources(
	s *Scope,
	id uint64,
	keep []uint64,
) ([]coursewareSource, *model.Courseware, error) {
	if id == 0 {
		return nil, nil, nil
	}
	row, e := CoursewareService.ownedCourseware(s, id, false)
	if e != nil {
		return nil, nil, e
	}
	if row.Revision != 0 || (row.Status != "failed" && row.Status != "cancelled") {
		return nil, nil, conflict("生成状态已变化，请刷新后重试")
	}
	q := s.Q.CoursewareTurn
	n, e := q.Where(q.CoursewareID.Eq(id)).Count()
	if e != nil {
		return nil, nil, e
	}
	if n > 0 {
		return nil, nil, conflict("请在原对话中继续")
	}
	sources, e := CoursewareService.coursewareSources(s, id)
	if e != nil {
		return nil, nil, e
	}
	sources = slices.DeleteFunc(
		sources,
		func(source coursewareSource) bool { return !slices.Contains(keep, source.ID) },
	)
	if len(sources) != len(keep) {
		return nil, nil, invalid("参考资料已变化，请刷新后再试")
	}
	return sources, row, nil
}
