package integration

import (
	"fmt"
	"testing"

	"learnify/server/internal/entitlement"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"
)

func TestOrgAccessPolicies(t *testing.T) {
	setup := newTrainingFixture(t)
	svc, call, token := setup.svc, setup.call, setup.token
	const org = "/api/v1/org"
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	policy := entitlement.Default()
	save := func() {
		t.Helper()
		e := svc.Q.OrganizationEntitlement
		_, err := e.Where(e.OrganizationID.Eq(tenant.ID(svc.DB))).
			UpdateSimple(e.Policy.Value(entitlement.JSON(policy)))
		check(err)
	}

	// 两名组织管理员和一名普通学员都计入上限。刚好满额时仍可学习。
	admin := setup.graderToken
	policy.Members = 3
	save()
	call("GET", org+"/exams", token, "", httpx.CodeOK, nil)
	call("GET", org+"/courses?group=mine", setup.peerToken, "", httpx.CodeOK, nil)

	policy.Members = 2
	save()
	for _, member := range []string{token, admin, setup.peerToken} {
		call("GET", org+"/exams", member, "", httpx.CodeForbidden, nil)
		call("GET", org+"/courses?group=mine", member, "", httpx.CodeForbidden, nil)
		call("GET", org+"/practices", member, "", httpx.CodeForbidden, nil)
	}
	call("GET", org+"/exams", setup.otherToken, "", httpx.CodeOK, nil)
	call("GET", org+"/users", admin, "", httpx.CodeOK, nil)
	call("GET", org+"/users", setup.peerToken, "", httpx.CodeForbidden, nil)
	call("GET", org+"/billing", setup.peerToken, "", httpx.CodeForbidden, nil)
	var bill struct{ Members int64 }
	call("GET", org+"/billing", admin, "", httpx.CodeOK, &bill)
	if bill.Members != 3 {
		t.Fatalf("启用人数 = %d，期望 3", bill.Members)
	}
	call("GET", org+"/login-providers", admin, "", httpx.CodeOK, nil)
	call("GET", org+"/login-providers", setup.peerToken, "", httpx.CodeForbidden, nil)
	call("POST", org+"/billing/requests", admin, "{}", httpx.CodeInvalidParam, nil)
	call("GET", org+"/auth/username-available", admin, "", httpx.CodeInvalidParam, nil)

	// 管理员可以从管理端停用成员，恢复后无需重新登录。
	u := svc.Q.User
	peer, err := u.Where(u.Username.Eq("exam-peer")).First()
	check(err)
	member := org + "/users/" + peer.ID
	call("GET", member+"/external-identities", admin, "", httpx.CodeOK, nil)
	status := member + "/status"
	call("PATCH", status, admin, `{"status":2}`, httpx.CodeOK, nil)
	call("GET", org+"/exams", token, "", httpx.CodeOK, nil)
	call("GET", org+"/exams", admin, "", httpx.CodeOK, nil)
	call("PATCH", status, admin, `{"status":1}`, httpx.CodeConflict, nil)
	policy.Members = -1
	save()
	call("PATCH", status, admin, `{"status":1}`, httpx.CodeOK, nil)

	// 平台账号不计入组织人数，但以组织身份学习时同样受超额限制。
	_, err = u.Where(u.Username.Eq("exam-grader")).
		UpdateSimple(u.UserType.Value(string(enums.UserTypeAdmin)))
	check(err)
	policy.Members = 1
	save()
	call("GET", org+"/exams", admin, "", httpx.CodeForbidden, nil)
	call("GET", "/api/v1/admin/auth/me", admin, "", httpx.CodeForbidden, nil)
	policy.Members = 2
	save()
	call("GET", org+"/exams", admin, "", httpx.CodeOK, nil)

	setup.input.Publish = true
	id, err := services.ExamService.Save(svc, "", setup.input)
	check(err)
	exam := org + "/exams/" + id
	call("POST", exam+"/start", token, `{"attemptNo":1}`, httpx.CodeOK, nil)
	var detail struct {
		Active struct {
			ID    string
			Items []struct{ ID uint64 }
		}
	}
	call("GET", exam, token, "", httpx.CodeOK, &detail)
	if len(detail.Active.Items) != 1 {
		t.Fatal("期望有一道试题")
	}
	attempt := exam + "/attempts/" + detail.Active.ID

	policy.Members = 1
	save()
	call("POST", exam+"/start", token, `{"attemptNo":1}`, httpx.CodeForbidden, nil)
	position := fmt.Sprintf(`{"currentPaperItemId":%d}`, detail.Active.Items[0].ID)
	call("PUT", attempt+"/current-question", token, position, httpx.CodeOK, nil)
	policy.Members = -1
	save()
	call("GET", org+"/exams", token, "", httpx.CodeOK, nil)

	// 服务到期后保留原有作答和账单查询入口。
	policy.Start, policy.End = "2000-01-01", "2000-01-02"
	save()
	call("GET", org+"/exams", admin, "", httpx.CodeForbidden, nil)
	call("GET", org+"/users", token, "", httpx.CodeForbidden, nil)
	call("GET", org+"/auth/username-available", token, "", httpx.CodeForbidden, nil)
	call("GET", org+"/billing", token, "", httpx.CodeOK, nil)
	call("GET", org+"/billing/credits", token, "", httpx.CodeOK, nil)
	call("POST", org+"/billing/requests", token, "{}", httpx.CodeForbidden, nil)
	call("POST", exam+"/start", token, `{"attemptNo":1}`, httpx.CodeForbidden, nil)
	call("POST", attempt+"/submit", admin, "", httpx.CodeNotFound, nil)
	call("POST", attempt+"/submit", token, "", httpx.CodeOK, nil)
	call("GET", attempt+"/results", token, "", httpx.CodeNotFound, nil)

	// 强制改密优先于订阅豁免。
	_, err = u.Where(u.ID.Eq(svc.User)).UpdateSimple(u.MustChangePassword.Value(true))
	check(err)
	call("GET", org+"/billing", token, "", httpx.CodeForbidden, nil)
	call("GET", attempt+"/results", token, "", httpx.CodeForbidden, nil)
	call("GET", org+"/auth/me", token, "", httpx.CodeOK, nil)
	call("PUT", org+"/auth/password", token, "{}", httpx.CodeInvalidParam, nil)
	call("POST", org+"/auth/logout", token, "", httpx.CodeOK, nil)
	call("GET", org+"/auth/me", token, "", httpx.CodeUnauthorized, nil)
}
