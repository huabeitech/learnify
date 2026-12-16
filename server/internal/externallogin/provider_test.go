package externallogin

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type responseTransport map[string]string

func (transport responseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	key := req.Method + " " + req.URL.Host + req.URL.Path
	data, ok := transport[key]
	if !ok {
		return nil, errors.New("unexpected provider request")
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(data)),
	}, nil
}

func TestProviderIdentityRequiresEnterpriseMembership(t *testing.T) {
	original := client
	t.Cleanup(func() { client = original })
	const wecomMember = "GET qyapi.weixin.qq.com/cgi-bin/auth/getuserinfo"
	const dingMember = "POST oapi.dingtalk.com/topapi/user/getbyunionid"
	const feishuMember = "GET open.feishu.cn/open-apis/authen/v1/user_info"
	cases := []struct {
		name           string
		config         string
		memberEndpoint string
		eligible       string
		ineligible     string
		steps          responseTransport
	}{
		{
			name: WeCom, config: `{"corpId":"corp","agentId":"app","secret":"secret"}`,
			memberEndpoint: wecomMember,
			eligible:       `{"errcode":0,"UserId":"member"}`, ineligible: `{"errcode":0,"OpenId":"guest"}`,
			steps: responseTransport{
				"GET qyapi.weixin.qq.com/cgi-bin/gettoken": `{"errcode":0,"access_token":"token"}`,
			},
		},
		{
			name: DingTalk, config: `{"corpId":"corp","clientId":"app","clientSecret":"secret"}`,
			memberEndpoint: dingMember,
			eligible:       `{"errcode":"0","result":{"contact_type":"0","userid":"member"}}`,
			ineligible:     `{"errcode":0,"result":{"contact_type":1,"userid":"external"}}`,
			steps: responseTransport{
				"POST api.dingtalk.com/v1.0/oauth2/userAccessToken": `{"accessToken":"user-token","corpId":"corp"}`,
				"GET api.dingtalk.com/v1.0/contact/users/me":        `{"unionId":"person"}`,
				"POST api.dingtalk.com/v1.0/oauth2/accessToken":     `{"accessToken":"app-token"}`,
			},
		},
		{
			name: Feishu, config: `{"tenantKey":"corp","appId":"app","appSecret":"secret"}`,
			memberEndpoint: feishuMember,
			eligible:       `{"code":0,"data":{"open_id":"member","tenant_key":"corp"}}`,
			ineligible:     `{"code":0,"data":{"open_id":"member","tenant_key":"other"}}`,
			steps: responseTransport{
				"POST accounts.feishu.cn/oauth/v3/token": `{"code":0,"access_token":"token"}`,
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			provider, err := Parse(tc.name, tc.config)
			if err != nil {
				t.Fatal(err)
			}
			client = &http.Client{Transport: tc.steps}
			tc.steps[tc.memberEndpoint] = tc.eligible
			member, err := provider.Identity(
				t.Context(),
				"https://learnify.example/callback",
				"code",
			)
			if err != nil || member != "member" {
				t.Fatalf("identity = %q, error = %v", member, err)
			}
			tc.steps[tc.memberEndpoint] = tc.ineligible
			if _, err := provider.Identity(context.Background(), "https://learnify.example/callback", "code"); !errors.Is(
				err,
				ErrIdentity,
			) {
				t.Fatalf("unexpected ineligible member error: %v", err)
			}
		})
	}
}
