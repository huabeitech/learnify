package training

import (
	"errors"
	"io"
	"strings"

	"golang.org/x/net/html"
)

// Rich-text editors may submit empty paragraphs and non-breaking spaces.
func hasIntroductionText(raw string) (bool, error) {
	tokens := html.NewTokenizer(strings.NewReader(raw))
	for {
		switch tokens.Next() {
		case html.TextToken:
			if strings.TrimSpace(string(tokens.Text())) != "" {
				return true, nil
			}
		case html.ErrorToken:
			if errors.Is(tokens.Err(), io.EOF) {
				return false, nil
			}
			return false, invalid("课程简介格式无效")
		}
	}
}

// A cleared rich-text editor can still contain empty paragraphs and line breaks.
func hasCourseBody(raw string) bool {
	tokens := html.NewTokenizer(strings.NewReader(raw))
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			return false
		case html.TextToken:
			if strings.TrimSpace(string(tokens.Text())) != "" {
				return true
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			tag := tokens.Token()
			if tag.Data == "img" {
				for _, attr := range tag.Attr {
					if attr.Key == "src" && strings.HasPrefix(attr.Val, "data:image/") {
						return true
					}
				}
			}
		}
	}
}
