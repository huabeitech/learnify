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

var Key = agentapi.Key{Kind: "courseware.generate", Version: Version}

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
	Course      *Content `json:"course,omitempty"`
	Ask         bool     `json:"ask,omitempty"`
	History     []Turn   `json:"history,omitempty"`
	Settings    Settings `json:"settings"`
	Attachments []string `json:"attachments,omitempty"`
	Files       []string `json:"files"`
	Instruction string   `json:"instruction,omitempty"`
}
type Update struct {
	Activities []string `json:"activities,omitempty"`
	Reply      string   `json:"reply,omitempty"`
	AnswerOnly bool     `json:"answerOnly,omitempty"`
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
	Steps int `json:"steps"`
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

var action = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}(=[^\r\n]{0,200})?$`)
var asset = regexp.MustCompile(`asset:([a-zA-Z0-9_-]+)`)

var unsupportedHTML = regexp.MustCompile(
	`(?i)<\s*/?\s*(script|iframe|object|embed|base|meta|link|html|head|body)\b`,
)

func (c Content) Validate() error {
	if c.Version != Version || !has(c.Title, 100) || !fits(c.Subtitle, 500) || c.Passing < 1 ||
		c.Passing > 100 {
		return errors.New("请检查课件版本、标题和及格分")
	}
	if !has(c.HTML, 100000) || !fits(c.CSS, 60000) || !has(c.JS, 100000) ||
		len(c.HTML)+len(c.CSS)+len(c.JS) > 300<<10 ||
		unsupportedHTML.MatchString(c.HTML) {
		return errors.New("请提供正文 HTML 片段、独立的 CSS 和 JS 文件，合计不超过 300 KiB")
	}
	if len(c.Steps) < 1 || len(c.Steps) > 80 {
		return errors.New("请提供 1 到 80 步完整的试学路径")
	}
	for _, id := range c.Steps {
		if !action.MatchString(id) {
			return errors.New("试学操作需使用 data-action 的标识或 标识=输入值")
		}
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

func (c Content) AssetIDs() []string {
	var ids []string
	for _, match := range asset.FindAllStringSubmatch(c.HTML+"\n"+c.CSS+"\n"+c.JS, -1) {
		ids = append(ids, match[1])
	}
	return ids
}
func (c Content) SameDraft(other Content) bool {
	c.Verification, other.Verification = nil, nil
	return reflect.DeepEqual(c, other)
}
