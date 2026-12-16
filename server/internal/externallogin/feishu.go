package externallogin

import (
	"context"
	"net/http"
	"net/url"
)

type FeishuConfig struct {
	TenantKey string `json:"tenantKey"`
	AppID     string `json:"appId"`
	AppSecret string `json:"appSecret"`
}

func (p FeishuConfig) Namespace() [2]string { return [2]string{p.TenantKey, p.AppID} }

func (p FeishuConfig) PublicConfig() any {
	return map[string]string{"tenantKey": p.TenantKey, "appId": p.AppID}
}

func (p FeishuConfig) Authorize(redirect, state string) string {
	return endpoint("https://accounts.feishu.cn/open-apis/authen/v1/authorize", url.Values{
		"client_id": {
			p.AppID,
		}, "redirect_uri": {redirect}, "state": {state}, "response_type": {"code"},
	})
}

func (p FeishuConfig) Identity(ctx context.Context, redirect, code string) (string, error) {
	const api = "https://open.feishu.cn/open-apis/authen"
	var token struct {
		AccessToken string `json:"access_token"`
		Code        int    `json:"code"`
	}
	err := call(ctx, http.MethodPost, "https://accounts.feishu.cn/oauth/v3/token", url.Values{
		"grant_type": {
			"authorization_code",
		}, "client_id": {p.AppID}, "client_secret": {p.AppSecret},
		"code": {code}, "redirect_uri": {redirect},
	}, nil, &token)
	if err != nil || token.Code != 0 || token.AccessToken == "" {
		return "", ErrIdentity
	}
	var member struct {
		Code int `json:"code"`
		Data struct {
			OpenID    string `json:"open_id"`
			TenantKey string `json:"tenant_key"`
		} `json:"data"`
	}
	err = call(ctx, http.MethodGet, api+"/v1/user_info", nil,
		map[string]string{"Authorization": "Bearer " + token.AccessToken}, &member)
	return memberID(
		member.Data.OpenID,
		err == nil && member.Code == 0 && member.Data.TenantKey == p.TenantKey,
	)
}
