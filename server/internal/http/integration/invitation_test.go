package integration

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"learnify/server/internal/config"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
)

func TestInvitationBoundaries(t *testing.T) {
	f := newTrainingFixture(t)
	cfg := config.Current()
	cfg.PublicWebURL = "https://app.example.com"
	cfg.MailEncryptionKey = base64.StdEncoding.EncodeToString(make([]byte, 32))
	cfg.SMTP = config.SMTPConfig{
		Host:     "localhost",
		Port:     465,
		Username: "test",
		Password: "test",
		From:     "test@example.com",
	}
	config.SetCurrent(&cfg)
	t.Cleanup(func() { config.SetCurrent(nil) })
	const path = "/api/v1/org/invitations"
	f.call("GET", path, "", "", httpx.CodeUnauthorized, nil)
	f.call("POST", path, f.peerToken, "{}", httpx.CodeForbidden, nil)
	for _, body := range []string{
		`{"days":5}`,
		`{"maxUses":-1}`,
		`{"maxUses":100000}`,
		`{"note":"123456789012345678901234567890123"}`,
	} {
		f.call("POST", path, f.token, body, httpx.CodeInvalidParam, nil)
	}
	f.call("POST", path, f.token, `{"departmentId":9999}`, httpx.CodeNotFound, nil)
	f.call("GET", path+"?page=0", f.token, "", httpx.CodeInvalidParam, nil)
	f.call("GET", path+"?status=wrong", f.token, "", httpx.CodeInvalidParam, nil)
	invite, err := services.InvitationService.Create(
		f.svc,
		dto.InvitationInput{Note: "测试", Days: 7},
	)
	if err != nil {
		t.Fatal(err)
	}
	detail := fmt.Sprintf("%s/%d", path, invite.ID)
	var list dto.PageResult[dto.Invitation]
	f.call("GET", path, f.otherToken, "", 0, &list)
	if list.Total != 0 {
		t.Fatal("跨组织可见")
	}
	f.call("GET", detail+"/members", f.otherToken, "", httpx.CodeNotFound, nil)
	f.call("POST", detail+"/revoke", f.otherToken, "", httpx.CodeNotFound, nil)
	f.call("GET", path+"?status=active", f.token, "", 0, &list)
	if list.Total != 1 || list.Items[0].Link != invite.Link {
		t.Fatal("记录不匹配")
	}
	const join = "/api/v1/org/auth/join"
	token := strings.TrimPrefix(invite.Link, cfg.PublicWebURL+"/join/")
	var public map[string]any
	f.call("GET", join+"/"+token, "", "", 0, &public)
	if len(public) != 3 || public["organization"] != "考试测试" {
		t.Fatalf("公开详情字段异常: %v", public)
	}
	f.call("GET", join+"/unknown", "", "", httpx.CodeNotFound, nil)
	f.call(
		"POST",
		join,
		"",
		fmt.Sprintf(
			`{"token":%q,"name":"李明","email":"user@example.com","password":"Hello2027"}`,
			token,
		),
		httpx.CodeInvalidParam,
		nil,
	)
	f.call("POST", detail+"/revoke", f.token, "{}", 0, nil)
	f.call("GET", join+"/"+token, "", "", httpx.CodeConflict, nil)
	f.call(
		"POST",
		join+"/code",
		"",
		fmt.Sprintf(`{"token":%q,"email":"user@example.com"}`, token),
		httpx.CodeConflict,
		nil,
	)
}
