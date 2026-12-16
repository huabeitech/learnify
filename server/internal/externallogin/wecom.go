package externallogin

import (
	"context"
	"net/http"
	"net/url"
)

type WeComConfig struct {
	CorpID  string `json:"corpId"`
	AgentID string `json:"agentId"`
	Secret  string `json:"secret"`
}

func (p WeComConfig) Namespace() [2]string { return [2]string{p.CorpID, p.AgentID} }

func (p WeComConfig) PublicConfig() any {
	return map[string]string{"corpId": p.CorpID, "agentId": p.AgentID}
}

func (p WeComConfig) Authorize(redirect, state string) string {
	return endpoint("https://login.work.weixin.qq.com/wwlogin/sso/login", url.Values{
		"login_type": {"CorpApp"}, "appid": {p.CorpID}, "agentid": {p.AgentID},
		"redirect_uri": {redirect}, "state": {state},
	})
}

func (p WeComConfig) Identity(ctx context.Context, _, code string) (string, error) {
	var token struct {
		AccessToken string `json:"access_token"`
		ErrorCode   int    `json:"errcode"`
	}
	err := call(
		ctx,
		http.MethodGet,
		endpoint("https://qyapi.weixin.qq.com/cgi-bin/gettoken", url.Values{
			"corpid": {p.CorpID}, "corpsecret": {p.Secret},
		}),
		nil,
		nil,
		&token,
	)
	if err != nil || token.ErrorCode != 0 || token.AccessToken == "" {
		return "", ErrIdentity
	}
	var member struct {
		UserID    string `json:"userid"`
		ErrorCode int    `json:"errcode"`
	}
	err = call(
		ctx,
		http.MethodGet,
		endpoint("https://qyapi.weixin.qq.com/cgi-bin/auth/getuserinfo", url.Values{
			"access_token": {token.AccessToken}, "code": {code},
		}),
		nil,
		nil,
		&member,
	)
	return memberID(member.UserID, err == nil && member.ErrorCode == 0)
}
