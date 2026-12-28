package certificate

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	_ "image/jpeg"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"learnify/server/internal/config"
	"learnify/server/internal/pkg/httpx"
)

type BackgroundInput struct {
	Prompt   string `json:"prompt"`
	Portrait bool   `json:"portrait"`
}

var backgroundSlots = make(chan struct{}, 3)

func GenerateBackground(ctx context.Context, in BackgroundInput) (string, error) {
	if strings.TrimSpace(in.Prompt) == "" || utf8.RuneCountInString(in.Prompt) > 500 {
		return "", httpx.NewError(httpx.CodeInvalidParam, "请输入 1–500 字的背景描述")
	}
	cfg := config.Current().CertificateImage
	if cfg.Endpoint == "" || cfg.Model == "" {
		return "", httpx.NewError(httpx.CodeConflict, "尚未配置 AI 图片服务，请联系管理员或上传背景")
	}
	select {
	case backgroundSlots <- struct{}{}:
		defer func() { <-backgroundSlots }()
	default:
		return "", httpx.NewError(httpx.CodeConflict, "当前生成任务较多，请稍后重试")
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
	failure := httpx.NewError(httpx.CodeConflict, "图片生成失败，请稍后重试或检查图片服务配置")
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
