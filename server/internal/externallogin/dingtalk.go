package externallogin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

type DingTalkConfig struct {
	CorpID       string `json:"corpId"`
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
}

func (p DingTalkConfig) Namespace() [2]string { return [2]string{p.CorpID, p.ClientID} }

func (p DingTalkConfig) PublicConfig() any {
	return map[string]string{"corpId": p.CorpID, "clientId": p.ClientID}
}

func (p DingTalkConfig) Authorize(redirect, state string) string {
	return endpoint("https://login.dingtalk.com/oauth2/auth", url.Values{
		"client_id": {p.ClientID}, "redirect_uri": {redirect}, "state": {state},
		"response_type": {"code"}, "scope": {"openid corpid"}, "prompt": {"consent"},
	})
}

func (p DingTalkConfig) Identity(ctx context.Context, _, code string) (string, error) {
	const api = "https://api.dingtalk.com"
	var personalToken struct {
		AccessToken string `json:"accessToken"`
		CorpID      string `json:"corpId"`
	}
	err := call(ctx, http.MethodPost, api+"/v1.0/oauth2/userAccessToken", map[string]string{
		"clientId": p.ClientID, "clientSecret": p.ClientSecret, "code": code, "grantType": "authorization_code", "refreshToken": "",
	}, nil, &personalToken)
	if err != nil || personalToken.AccessToken == "" || personalToken.CorpID != p.CorpID {
		return "", ErrIdentity
	}
	var person struct {
		UnionID string `json:"unionId"`
	}
	err = call(ctx, http.MethodGet, api+"/v1.0/contact/users/me", nil,
		map[string]string{"x-acs-dingtalk-access-token": personalToken.AccessToken}, &person)
	if err != nil || person.UnionID == "" {
		return "", ErrIdentity
	}
	var appToken struct {
		AccessToken string `json:"accessToken"`
	}
	err = call(ctx, http.MethodPost, api+"/v1.0/oauth2/accessToken", map[string]string{
		"appKey": p.ClientID, "appSecret": p.ClientSecret,
	}, nil, &appToken)
	if err != nil || appToken.AccessToken == "" {
		return "", ErrIdentity
	}
	// Resolve the personal identity in the internal app's enterprise directory.
	base := "https://oapi.dingtalk.com"
	token := url.Values{"access_token": {appToken.AccessToken}}
	var member struct {
		Code   json.Number `json:"errcode"`
		Result struct {
			UserID      string      `json:"userid"`
			ContactType json.Number `json:"contact_type"`
		} `json:"result"`
	}
	err = call(ctx, http.MethodPost, endpoint(base+"/topapi/user/getbyunionid", token),
		map[string]string{"unionid": person.UnionID}, nil, &member)
	return memberID(
		member.Result.UserID,
		err == nil && member.Code == "0" && member.Result.ContactType == "0",
	)
}
