// Package courseware defines the structured course authoring protocol.
package courseware

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"learnify/shared/agentapi"
)

var Key = agentapi.Key{Kind: "courseware.generate", Version: 4}

type Settings struct {
	Title  string `json:"title"`
	Prompt string `json:"prompt"`
	Theme  string `json:"theme,omitempty"`
	Images bool   `json:"images,omitempty"`
	Strict bool   `json:"strict"`
}

func (s Settings) Validate() error {
	if (s.Theme != "" && !Theme(s.Theme)) || !has(s.Title, 100) || !has(s.Prompt, 3000) {
		return errors.New("请检查标题和创作需求")
	}
	return nil
}

type Input struct {
	Course      *Content `json:"course,omitempty"`
	Focus       string   `json:"focus,omitempty"`
	History     []Turn   `json:"history,omitempty"`
	Settings    Settings `json:"settings"`
	Attachments []string `json:"attachments,omitempty"`
	Files       []string `json:"files"`
	Instruction string   `json:"instruction,omitempty"`
}
type Update struct {
	Reply      string   `json:"reply,omitempty"`
	AnswerOnly bool     `json:"answerOnly,omitempty"`
	Stage      string   `json:"stage"`
	Progress   int      `json:"progress"`
	Content    *Content `json:"content,omitempty"`
}
type Verification struct {
	Goal     string   `json:"goal"`
	Repairs  []string `json:"repairs"`
	Steps    int      `json:"steps"`
	Branches int      `json:"branches"`
	Visual   string   `json:"visual"`
}

type Content struct {
	Verification *Verification `json:"verification,omitempty"`
	Scenes       []Scene       `json:"scenes"`
	Version      int           `json:"version"`
	Title        string        `json:"title"`
	Subtitle     string        `json:"subtitle"`
	Theme        string        `json:"theme"`
	Minutes      int           `json:"minutes"`
	Passing      int           `json:"passing"`
}

func fits(
	v string,
	n int,
) bool {
	return utf8.RuneCountInString(v) <= n && !strings.ContainsRune(v, 0)
}
func has(v string, n int) bool { return fits(v, n) && strings.TrimSpace(v) != "" }

type Turn struct {
	Focus     string    `json:"focus,omitempty"`
	Files     []string  `json:"files,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	Prompt    string    `json:"prompt"`
	Reply     string    `json:"reply"`
	Revision  int       `json:"revision"`
}
