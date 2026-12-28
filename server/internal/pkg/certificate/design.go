package certificate

import (
	"bytes"
	"encoding/base64"
	"image"
	_ "image/jpeg"
	"regexp"
	"strings"
	"unicode/utf8"

	"learnify/server/internal/pkg/httpx"
)

type Design struct {
	Pages    []Page `json:"pages,omitempty"`
	Title    string `json:"title"`
	Issuer   string `json:"issuer"`
	Body     string `json:"body"`
	Style    string `json:"style"`
	Prefix   string `json:"prefix"`
	Duration int    `json:"duration"`
	Unit     string `json:"unit"`
	Logo     string `json:"logo"`
	Seal     string `json:"seal"`
}

func RequiredText(v string, n int) bool {
	return strings.TrimSpace(v) != "" && utf8.RuneCountInString(v) <= n
}

type Page struct {
	Portrait   bool      `json:"portrait"`
	Frame      string    `json:"frame"`
	Paper      string    `json:"paper"`
	Background string    `json:"background,omitempty"`
	Elements   []Element `json:"elements"`
}
type Element struct {
	Kind       string  `json:"kind"`
	Value      string  `json:"value"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	W          float64 `json:"w"`
	H          float64 `json:"h"`
	Size       int     `json:"size,omitempty"`
	Color      string  `json:"color,omitempty"`
	Font       string  `json:"font,omitempty"`
	Align      string  `json:"align,omitempty"`
	DateFormat string  `json:"dateFormat,omitempty"`
	Bold       bool    `json:"bold,omitempty"`
	Italic     bool    `json:"italic,omitempty"`
	Underline  bool    `json:"underline,omitempty"`
	Spacing    float64 `json:"spacing,omitempty"`
	Leading    float64 `json:"leading,omitempty"`
	Opacity    float64 `json:"opacity"`
	Locked     bool    `json:"locked,omitempty"`
	Hidden     bool    `json:"hidden,omitempty"`
}

// Keep legacy fixed-layout certificates readable and check source requirements on every visible page.
func (d Design) Text() string {
	if len(d.Pages) == 0 {
		return d.Body
	}
	var b strings.Builder
	for _, p := range d.Pages {
		for _, e := range p.Elements {
			if e.Kind == "text" && !e.Hidden {
				b.WriteString(e.Value)
				b.WriteByte('\n')
			}
		}
	}
	return b.String()
}

var hexColor = regexp.MustCompile("^#[0-9a-fA-F]{6}$")
var placeholder = regexp.MustCompile("【[^】]*】")

func (d Design) ValidatePages() error {
	if len(d.Pages) > 10 {
		return httpx.NewError(httpx.CodeInvalidParam, "证书最多支持 10 页")
	}
	for _, p := range d.Pages {
		w, h := 1684., 1190.
		if p.Portrait {
			w, h = h, w
		}
		switch p.Frame {
		case "plain", "blue", "red", "gold", "ink", "navy", "jade", "classic", "tech":
		default:
			return httpx.NewError(httpx.CodeInvalidParam, "无效的证书模板")
		}
		if !hexColor.MatchString(p.Paper) || len(p.Elements) > 50 ||
			p.Background != "" && !validPicture(p.Background) {
			return httpx.NewError(httpx.CodeInvalidParam, "请检查背景，每页最多 50 个元素")
		}
		visible := p.Background != ""
		for _, e := range p.Elements {
			if e.X < 0 || e.Y < 0 || e.W < 8 || e.H < 8 || e.X+e.W > w+.01 || e.Y+e.H > h+.01 ||
				e.Opacity < 0 ||
				e.Opacity > 1 {
				return httpx.NewError(httpx.CodeInvalidParam, "请将元素放在画布内")
			}
			switch e.Kind {
			case "text":
				if !RequiredText(e.Value, 800) || !hexColor.MatchString(e.Color) || e.Size < 12 ||
					e.Size > 240 ||
					e.Spacing < 0 ||
					e.Spacing > 40 ||
					e.Leading < 1 ||
					e.Leading > 3 {
					return httpx.NewError(httpx.CodeInvalidParam, "请检查文字内容、字号和行距")
				}
				if strings.Count(e.Value, "【") != strings.Count(e.Value, "】") ||
					strings.Count(e.Value, "【") != len(placeholder.FindAllString(e.Value, -1)) {
					return httpx.NewError(httpx.CodeInvalidParam, "请检查动态字段")
				}
				for _, key := range placeholder.FindAllString(e.Value, -1) {
					switch key {
					case "【证书名称】",
						"【证书编号】",
						"【颁发单位】",
						"【学员姓名】",
						"【所属部门】",
						"【组织名称】",
						"【课程名称】",
						"【考试名称】",
						"【考试成绩】",
						"【达标日期】",
						"【颁发日期】",
						"【有效期至】":
					default:
						return httpx.NewError(httpx.CodeInvalidParam, "存在无效动态字段")
					}
				}
			case "image":
				if !validPicture(e.Value) {
					return httpx.NewError(httpx.CodeInvalidParam, "图片格式无效")
				}
			case "qr":
				if e.Value != "" || e.W != e.H || e.W < 100 {
					return httpx.NewError(httpx.CodeInvalidParam, "请使用正方形查验码")
				}
			default:
				return httpx.NewError(httpx.CodeInvalidParam, "未知证书元素")
			}
			visible = visible || !e.Hidden && e.Opacity > 0
		}
		if !visible {
			return httpx.NewError(httpx.CodeInvalidParam, "请先在空白页添加内容")
		}
	}
	return nil
}
func validPicture(src string) bool {
	mime, encoded, ok := strings.Cut(src, ",")
	if !ok || len(encoded) > 2<<20 {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return false
	}
	meta, kind, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || (kind != "jpeg" && kind != "png") || mime != "data:image/"+kind+";base64" ||
		meta.Width > 2560 ||
		meta.Height > 2560 {
		return false
	}
	_, _, err = image.Decode(bytes.NewReader(raw))
	return err == nil
}
