package training

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	_ "image/jpeg"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"learnify/server/internal/config"
)

type CertificatePage struct {
	Portrait   bool                 `json:"portrait"`
	Frame      string               `json:"frame"`
	Paper      string               `json:"paper"`
	Background string               `json:"background,omitempty"`
	Elements   []CertificateElement `json:"elements"`
}
type CertificateElement struct {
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
func (d Design) text() string {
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

func (d Design) validatePages() error {
	if len(d.Pages) > 10 {
		return invalid("证书最多支持 10 页")
	}
	for _, p := range d.Pages {
		w, h := 1684., 1190.
		if p.Portrait {
			w, h = h, w
		}
		switch p.Frame {
		case "plain", "blue", "red", "gold", "ink", "navy", "jade", "classic", "tech":
		default:
			return invalid("无效的证书模板")
		}
		if !hexColor.MatchString(p.Paper) || len(p.Elements) > 50 ||
			p.Background != "" && !validPicture(p.Background) {
			return invalid("请检查背景，每页最多 50 个元素")
		}
		visible := p.Background != ""
		for _, e := range p.Elements {
			if e.X < 0 || e.Y < 0 || e.W < 8 || e.H < 8 || e.X+e.W > w+.01 || e.Y+e.H > h+.01 ||
				e.Opacity < 0 ||
				e.Opacity > 1 {
				return invalid("请将元素放在画布内")
			}
			switch e.Kind {
			case "text":
				if !requiredText(e.Value, 800) || !hexColor.MatchString(e.Color) || e.Size < 12 ||
					e.Size > 240 ||
					e.Spacing < 0 ||
					e.Spacing > 40 ||
					e.Leading < 1 ||
					e.Leading > 3 {
					return invalid("请检查文字内容、字号和行距")
				}
				if strings.Count(e.Value, "【") != strings.Count(e.Value, "】") ||
					strings.Count(e.Value, "【") != len(placeholder.FindAllString(e.Value, -1)) {
					return invalid("请检查动态字段")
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
						return invalid("存在无效动态字段")
					}
				}
			case "image":
				if !validPicture(e.Value) {
					return invalid("图片格式无效")
				}
			case "qr":
				if e.Value != "" || e.W != e.H || e.W < 100 {
					return invalid("请使用正方形查验码")
				}
			default:
				return invalid("未知证书元素")
			}
			visible = visible || !e.Hidden && e.Opacity > 0
		}
		if !visible {
			return invalid("请先在空白页添加内容")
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

type BackgroundInput struct {
	Prompt   string `json:"prompt"`
	Portrait bool   `json:"portrait"`
}

var backgroundSlots = make(chan struct{}, 3)

func CertificateBackground(ctx context.Context, in BackgroundInput) (string, error) {
	if strings.TrimSpace(in.Prompt) == "" || utf8.RuneCountInString(in.Prompt) > 500 {
		return "", invalid("请输入 1–500 字的背景描述")
	}
	cfg := config.Current().CertificateImage
	if cfg.Endpoint == "" || cfg.Model == "" {
		return "", conflict("尚未配置 AI 图片服务，请联系管理员或上传背景")
	}
	select {
	case backgroundSlots <- struct{}{}:
		defer func() { <-backgroundSlots }()
	default:
		return "", conflict("当前生成任务较多，请稍后重试")
	}
	size := "1536x1024"
	if in.Portrait {
		size = "1024x1536"
	}
	body, _ := json.Marshal(
		map[string]any{
			"model":           cfg.Model,
			"n":               1,
			"size":            size,
			"response_format": "b64_json",
			"prompt":          "Design a print-ready blank A4 certificate background. Full bleed, elegant ornamental borders only at edges, keep central 80% empty and light for overlay. No writing, letters, numbers, seals, signatures, QR, logos or mockups. Style: " + in.Prompt,
		},
	)
	req, err := http.NewRequestWithContext(
		ctx,
		"POST",
		strings.TrimRight(cfg.Endpoint, "/")+"/images/generations",
		bytes.NewReader(body),
	)
	failure := conflict("图片生成失败，请稍后重试或检查图片服务配置")
	if err != nil {
		return "", failure
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	client := http.Client{
		Timeout:       150 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	res, err := client.Do(req)
	if err != nil {
		return "", failure
	}
	defer res.Body.Close()
	var out struct {
		Data []struct {
			Encoded string `json:"b64_json"`
		}
	}
	if res.StatusCode != 200 ||
		json.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(&out) != nil ||
		len(out.Data) == 0 {
		return "", failure
	}
	raw, err := base64.StdEncoding.DecodeString(out.Data[0].Encoded)
	if err != nil {
		return "", failure
	}
	meta, kind, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || meta.Width > 4096 || meta.Height > 4096 || (kind != "jpeg" && kind != "png") {
		return "", failure
	}
	return "data:image/" + kind + ";base64," + out.Data[0].Encoded, nil
}
