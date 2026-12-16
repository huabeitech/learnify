package externallogin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	WeCom    = "wecom"
	DingTalk = "dingtalk"
	Feishu   = "feishu"
)

type Provider interface {
	Namespace() [2]string
	PublicConfig() any
	Authorize(redirect, state string) string
	Identity(ctx context.Context, redirect, code string) (string, error)
}

var ErrConfig = errors.New("第三方登录配置无效")
var ErrIdentity = errors.New("无法确认第三方企业成员身份")

func Parse(kind, config string) (Provider, error) {
	var provider Provider
	switch kind {
	case WeCom:
		provider = &WeComConfig{}
	case DingTalk:
		provider = &DingTalkConfig{}
	case Feishu:
		provider = &FeishuConfig{}
	default:
		return nil, ErrConfig
	}
	decoder := json.NewDecoder(strings.NewReader(config))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(provider); err != nil || decoder.Decode(new(any)) != io.EOF {
		return nil, ErrConfig
	}
	var secret string
	switch p := provider.(type) {
	case *WeComConfig:
		secret = p.Secret
	case *DingTalkConfig:
		secret = p.ClientSecret
	case *FeishuConfig:
		secret = p.AppSecret
	}
	namespace := provider.Namespace()
	for _, value := range []string{namespace[0], namespace[1], secret} {
		if value == "" || value != strings.TrimSpace(value) || len(value) > 1024 {
			return nil, ErrConfig
		}
	}
	return provider, nil
}

func memberID(value string, verified bool) (string, error) {
	if !verified || value == "" || len(value) > 255 {
		return "", ErrIdentity
	}
	return value, nil
}

func endpoint(base string, query url.Values) string {
	return base + "?" + strings.ReplaceAll(query.Encode(), "+", "%20")
}

var client = &http.Client{
	Timeout: 8 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func call(
	ctx context.Context,
	method, target string,
	payload any,
	headers map[string]string,
	result any,
) error {
	var body io.Reader
	contentType := ""
	switch value := payload.(type) {
	case nil:
	case url.Values:
		body = strings.NewReader(value.Encode())
		contentType = "application/x-www-form-urlencoded"
	default:
		data, err := json.Marshal(value)
		if err != nil {
			return ErrIdentity
		}
		body = bytes.NewReader(data)
		contentType = "application/json"
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return ErrIdentity
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	res, err := client.Do(req)
	if err != nil {
		return ErrIdentity
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK ||
		json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(result) != nil {
		return ErrIdentity
	}
	return nil
}
