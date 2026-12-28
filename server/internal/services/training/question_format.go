package training

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"learnify/server/internal/pkg/dto"
	content "learnify/shared/question/content"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	table "github.com/yuin/goldmark/extension/ast"
	mdtext "github.com/yuin/goldmark/text"
)

// Use the same editor document for preview and publication. Unsupported Markdown
// (including raw HTML and external assets) falls back to escaped plain text.
var studioMarkdown = goldmark.New(goldmark.WithExtensions(extension.Table))
var studioMath = regexp.MustCompile(`\$([^$\n]+)\$`)

type studioNode struct {
	Type    string            `json:"type"`
	Text    string            `json:"text,omitempty"`
	Attrs   map[string]string `json:"attrs,omitempty"`
	Marks   []studioNode      `json:"marks,omitempty"`
	Content []studioNode      `json:"content,omitempty"`
}

func formattedText(s string) content.Document {
	if !strings.ContainsAny(s, "\n$`*_") {
		return content.FromText(s)
	}
	src := []byte(s)
	root := studioMarkdown.Parser().Parse(mdtext.NewReader(src))
	nodes, ok := studioBlocks(src, root, 0)
	if !ok {
		return content.FromText(s)
	}
	raw, err := json.Marshal(
		map[string]any{"schemaVersion": 1, "doc": studioNode{Type: "doc", Content: nodes}},
	)
	var doc content.Document
	if err != nil || doc.UnmarshalJSON(raw) != nil {
		return content.FromText(s)
	}
	return doc
}

func blankID(n int) string { return "blank" + strconv.Itoa(n) }

// A codeBlock only accepts text. Keep answer fields inline with code marks so
// they stay editable and retain their order when a program contains blanks.
func formattedBlankStem(s string) content.Document {
	var nodes []studioNode
	inCode := false
	count := 0
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") && !strings.Contains(line, "____") {
			inCode = !inCode
			continue
		}
		if len(nodes) > 0 {
			nodes = append(nodes, studioNode{Type: "hardBreak"})
		}
		for j, part := range strings.Split(line, "____") {
			if j > 0 {
				count++
				nodes = append(
					nodes,
					studioNode{Type: "blank", Attrs: map[string]string{"id": blankID(count)}},
				)
			}
			if inCode && part != "" {
				nodes = append(
					nodes,
					studioNode{Type: "text", Text: part, Marks: []studioNode{{Type: "code"}}},
				)
			} else {
				nodes = append(nodes, studioInline(part)...)
			}
		}
	}
	return content.Document(
		jsonText(
			map[string]any{
				"schemaVersion": 1,
				"doc": studioNode{
					Type:    "doc",
					Content: []studioNode{{Type: "paragraph", Content: nodes}},
				},
			},
		),
	)
}

func studioBlocks(src []byte, parent ast.Node, depth int) ([]studioNode, bool) {
	if depth > 12 {
		return nil, false
	}
	var result []studioNode
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		var node studioNode
		switch v := n.(type) {
		case *ast.Paragraph, *ast.TextBlock:
			node.Type = "paragraph"
		case *ast.Text:
			result = append(result, studioInline(string(v.Segment.Value(src)))...)
			if v.SoftLineBreak() || v.HardLineBreak() {
				result = append(result, studioNode{Type: "hardBreak"})
			}
			continue
		case *ast.CodeSpan:
			node = studioNode{Type: "text", Text: string(v.Text(src)), Marks: []studioNode{{Type: "code"}}}
		case *ast.FencedCodeBlock, *ast.CodeBlock:
			node = studioNode{Type: "codeBlock", Content: []studioNode{{Type: "text", Text: strings.TrimSuffix(string(n.Lines().Value(src)), "\n")}}}
		case *ast.List:
			node.Type = "bulletList"
			if v.IsOrdered() {
				node.Type = "orderedList"
			}
		case *ast.ListItem:
			node.Type = "listItem"
		case *table.Table:
			node.Type = "table"
		case *table.TableRow, *table.TableHeader:
			node.Type = "tableRow"
		case *table.TableCell:
			node.Type = "tableCell"
			if _, ok := parent.(*table.TableHeader); ok {
				node.Type = "tableHeader"
			}
		default:
			return nil, false
		}
		if node.Type != "text" && node.Type != "codeBlock" {
			children, ok := studioBlocks(src, n, depth+1)
			if !ok {
				return nil, false
			}
			if node.Type == "tableHeader" || node.Type == "tableCell" {
				children = []studioNode{{Type: "paragraph", Content: children}}
			}
			node.Content = children
		}
		result = append(result, node)
	}
	return result, true
}

func studioInline(s string) []studioNode {
	var nodes []studioNode
	last := 0
	for _, p := range studioMath.FindAllStringSubmatchIndex(s, -1) {
		if p[0] > last {
			nodes = append(nodes, studioNode{Type: "text", Text: s[last:p[0]]})
		}
		nodes = append(
			nodes,
			studioNode{Type: "inlineMath", Attrs: map[string]string{"latex": s[p[2]:p[3]]}},
		)
		last = p[1]
	}
	if last < len(s) {
		nodes = append(nodes, studioNode{Type: "text", Text: s[last:]})
	}
	return nodes
}

func (v StudioView) PreviewQuestions() []dto.Question {
	rows := make([]dto.Question, len(v.Items))
	for i, item := range v.Items {
		q, edited := v.Edits[item.Key]
		if !edited {
			q = studioQuestion(item)
			for j := range q.Options {
				q.Options[j].ID, q.Options[j].ClientID = q.Options[j].ClientID, 0
			}
		}
		rows[i] = q
	}
	return rows
}

func normalizeBlankSettings(ids []string, key *dto.AnswerKey) error {
	if len(ids) == 0 {
		return invalid("请在题干中插入至少一个空位")
	}
	// Keep every stem ID, including blanks without a key, so learner responses
	// can be checked against the stem even when no answers are provided.
	if key.Blanks == nil {
		key.Blanks = make(dto.BlankSettings, len(ids))
	}
	settings := key.Blanks
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			return invalid("题干空位 ID 重复")
		}
		seen[id] = true
		setting := settings[id]
		setting.Answer = strings.TrimSpace(setting.Answer)
		unique := map[string]bool{setting.Answer: true}
		alternatives := make([]string, 0, len(setting.Alternatives))
		for _, text := range setting.Alternatives {
			text = strings.TrimSpace(text)
			if text != "" && !unique[text] {
				alternatives = append(alternatives, text)
				unique[text] = true
			}
		}
		setting.Alternatives = alternatives
		settings[id] = setting
	}
	if len(settings) != len(ids) {
		return invalid("填空答案与题干中的空位不一致")
	}
	return nil
}

func validateBlankResponses(settings dto.BlankSettings, responses map[string]string) error {
	for id := range responses {
		if _, ok := settings[id]; !ok {
			return invalid("提交的空位不存在")
		}
	}
	return nil
}

func hasBlankResponse(responses map[string]string) bool {
	for _, value := range responses {
		if strings.TrimSpace(value) != "" {
			return true
		}
	}
	return false
}

func blankAnswersCorrect(settings dto.BlankSettings, responses map[string]string) bool {
	for id, setting := range settings {
		answer := strings.TrimSpace(responses[id])
		if answer == "" ||
			(answer != setting.Answer && !slices.Contains(setting.Alternatives, answer)) {
			return false
		}
	}
	return len(settings) > 0
}
