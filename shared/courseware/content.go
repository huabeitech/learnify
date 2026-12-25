// Package courseware defines the web course authoring protocol.
package courseware

import (
	"bytes"
	"errors"
	"image/jpeg"
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"learnify/shared/agentapi"
)

var Key = agentapi.Key{Kind: "courseware.generate", Version: 8}

// Intent is inferred by the agent from the conversation, never selected by the client.
type Intent string

const (
	Answer   Intent = "answer"
	Outline  Intent = "outline"
	Generate Intent = "generate"
	Verify   Intent = "verify"
	Restore  Intent = "restore"
)

func (v Intent) IsMessage() bool { return v == Answer || v == Outline }

type Settings struct {
	Title  string `json:"title"`
	Prompt string `json:"prompt"`
}

func (s Settings) Validate() error {
	if !has(s.Title, 100) || !has(s.Prompt, 3000) {
		return errors.New("请检查标题和创作需求")
	}
	return nil
}

type Input struct {
	Course       *Content `json:"course,omitempty"`
	Revision     int      `json:"revision"`     // Latest saved version.
	BaseRevision int      `json:"baseRevision"` // Preview used for this turn. Zero denotes an unversioned draft.
	History      []Turn   `json:"history,omitempty"`
	Settings     Settings `json:"settings"`
	Attachments  []string `json:"attachments,omitempty"`
	Files        []string `json:"files"`
	Instruction  string   `json:"instruction,omitempty"`
}

func (in Input) CanRestore(revision int) bool {
	return in.Course != nil && revision > 0 && (revision < in.Revision ||
		(revision == in.Revision && in.BaseRevision == 0))
}

type Update struct {
	Restore    int      `json:"restore,omitempty"`
	Activities []string `json:"activities,omitempty"`
	Reply      string   `json:"reply,omitempty"`
	Intent     Intent   `json:"intent,omitempty"`
	Stage      string   `json:"stage"`
	Progress   int      `json:"progress"`
	Content    *Content `json:"content,omitempty"`
}

func fits(
	v string,
	n int,
) bool {
	return utf8.RuneCountInString(v) <= n && !strings.ContainsRune(v, 0)
}
func has(v string, n int) bool { return fits(v, n) && strings.TrimSpace(v) != "" }

type Turn struct {
	ID         uint64    `json:"id,omitempty"`
	Intent     Intent    `json:"intent,omitempty"`
	Activities []string  `json:"activities,omitempty"`
	Files      []string  `json:"files,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	Prompt     string    `json:"prompt"`
	Reply      string    `json:"reply"`
	Revision   int       `json:"revision"`
}

const Version = 6
const MaxImageBytes = 112 << 10
const MaxAssetBytes = 640 << 10

type Verification struct {
	Ambiguous bool   `json:"ambiguous,omitempty"`
	Path      bool   `json:"path,omitempty"`
	Issue     string `json:"issue,omitempty"`
	Detail    string `json:"detail,omitempty"`
	Steps     int    `json:"steps"`
}

// Content keeps editable sources. Only the isolated frame executes JS.
// Steps are trial actions, never a description of what to render.
type Content struct {
	Version      int               `json:"version"`
	Title        string            `json:"title"`
	Subtitle     string            `json:"subtitle"`
	HTML         string            `json:"html"`
	CSS          string            `json:"css"`
	JS           string            `json:"js"`
	Steps        []string          `json:"steps"`
	Assets       map[string][]byte `json:"assets,omitempty"`
	Passing      int               `json:"passing"`
	Verification *Verification     `json:"verification,omitempty"`
}

var action = regexp.MustCompile(`^([A-Za-z0-9_-]{1,64}|@[^=\r\n]{1,160})(=[^\r\n]{0,200})?$`)
var asset = regexp.MustCompile(`asset:([a-zA-Z0-9_-]+)`)

var unsupportedHTML = regexp.MustCompile(
	`(?i)<\s*/?\s*(script|iframe|object|embed|base|meta|link|html|head|body)\b`,
)

func (c Content) Validate() error {
	if err := c.ValidateSource(); err != nil {
		return err
	}
	return c.ValidatePath()
}

// ValidateSource checks what the preview actually runs. A missing or incorrect
// trial path must not discard a usable draft.
func (c Content) ValidateSource() error {
	if c.Version != Version || !has(c.Title, 100) || !fits(c.Subtitle, 500) || c.Passing < 1 ||
		c.Passing > 100 {
		return errors.New("请检查课件版本、标题和及格分")
	}
	if !has(c.HTML, 100000) || !fits(c.CSS, 60000) || !has(c.JS, 100000) ||
		len(c.HTML)+len(c.CSS)+len(c.JS) > 300<<10 ||
		unsupportedHTML.MatchString(c.HTML) {
		return errors.New("请提供正文 HTML 片段、独立的 CSS 和 JS 文件，合计不超过 300 KiB")
	}
	size := 0
	for _, img := range c.Assets {
		info, err := jpeg.DecodeConfig(bytes.NewReader(img))
		size += len(img)
		if err != nil || len(img) > MaxImageBytes || size > MaxAssetBytes || info.Width > 1280 ||
			info.Height > 1280 {
			return errors.New("课件图片无效或过大")
		}
	}
	for _, id := range c.AssetIDs() {
		if len(c.Assets[id]) == 0 {
			return errors.New("缺少课件图片 " + id)
		}
	}
	return nil
}

func (c Content) ValidatePath() error {
	if len(c.Steps) < 1 || len(c.Steps) > 80 {
		return errors.New("请提供 1 到 80 步完整的试学路径")
	}
	for _, id := range c.Steps {
		if !action.MatchString(id) {
			return errors.New("试学操作需使用 data-action 的标识或 @可见文本，填写时追加 =输入值")
		}
	}
	return nil
}

func (c Content) AssetIDs() []string {
	var ids []string
	for _, match := range asset.FindAllStringSubmatch(c.HTML+"\n"+c.CSS+"\n"+c.JS, -1) {
		ids = append(ids, match[1])
	}
	return ids
}
func (c Content) SameDraft(other Content) bool {
	// Trial instructions and diagnostics are not part of the authored source.
	c.Verification, other.Verification = nil, nil
	c.Steps, other.Steps = nil, nil
	return reflect.DeepEqual(c, other)
}

func (c Content) Verified() bool {
	v := c.Verification
	return v != nil && v.Issue == "" && v.Steps > 0 && v.Steps == len(c.Steps) &&
		c.ValidatePath() == nil
}

func (u Update) Acceptable(in Input) bool {
	if !has(u.Reply, 12000) {
		return false
	}
	if u.Intent == Restore {
		return u.Content == nil && in.CanRestore(u.Restore)
	}
	if u.Restore != 0 {
		return false
	}
	if u.Intent.IsMessage() {
		return u.Content == nil
	}
	c := u.Content
	if (u.Intent != Generate && u.Intent != Verify) || c == nil || c.ValidateSource() != nil ||
		c.Verification == nil {
		return false
	}
	if u.Intent == Verify && (in.Course == nil || !in.Course.SameDraft(*c)) {
		return false
	}
	return c.Verified() || has(c.Verification.Issue, 500) && fits(c.Verification.Detail, 2000)
}
