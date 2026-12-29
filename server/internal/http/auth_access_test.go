package http

import (
	"testing"
	"time"

	"learnify/server/internal/entitlement"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"
)

func TestOrgAccessPolicies(t *testing.T) {
	setup := newExamTestSetup(t)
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

	// 第一个用户保留名额，另一位组织管理员仍可管理组织。
	u := svc.Q.User
	_, err := u.Where(u.ID.Eq(svc.User)).UpdateSimple(u.CreatedAt.Value(time.Now().Add(-time.Hour)))
	check(err)
	policy.Members = 1
	save()
	admin := setup.graderToken
	call("GET", org+"/exams", admin, "", httpx.CodeForbidden, nil)
	call("GET", org+"/users", admin, "", httpx.CodeOK, nil)
	call("GET", org+"/users", setup.peerToken, "", httpx.CodeForbidden, nil)
	call("GET", org+"/login-providers", admin, "", httpx.CodeForbidden, nil)
	call("POST", org+"/billing/requests", admin, "{}", httpx.CodeForbidden, nil)
	call("GET", org+"/auth/username-available", admin, "", httpx.CodeInvalidParam, nil)

	// 同一个组织账号具有平台管理员身份后，学员入口仍检查服务，但不占名额。
	_, err = u.Where(u.Username.Eq("exam-grader")).
		UpdateSimple(u.UserType.Value(string(enums.UserTypeAdmin)))
	check(err)
	call("GET", org+"/exams", admin, "", httpx.CodeOK, nil)
	call("GET", "/api/v1/admin/auth/me", admin, "", httpx.CodeForbidden, nil)

	setup.input.Publish = true
	id, err := services.ExamService.Save(svc, "", setup.input)
	check(err)
	exam := org + "/exams/" + id
	call("POST", exam+"/start", token, `{"attemptNo":1}`, httpx.CodeOK, nil)
	var detail struct{ Active struct{ ID string } }
	call("GET", exam, token, "", httpx.CodeOK, &detail)
	attempt := exam + "/attempts/" + detail.Active.ID

	// 服务到期后保留原有作答和账单查询入口。
	policy.Start, policy.End = "2000-01-01", "2000-01-02"
	save()
	call("GET", org+"/exams", admin, "", httpx.CodeForbidden, nil)
	call("GET", org+"/users", token, "", httpx.CodeForbidden, nil)
	call("GET", org+"/auth/username-available", token, "", httpx.CodeForbidden, nil)
	call("GET", org+"/billing", token, "", httpx.CodeOK, nil)
	call("GET", org+"/billing/credits", token, "", httpx.CodeOK, nil)
	call("GET", org+"/billing", setup.peerToken, "", httpx.CodeForbidden, nil)
	call("POST", org+"/billing/requests", token, "{}", httpx.CodeForbidden, nil)
	call("POST", exam+"/start", token, `{"attemptNo":1}`, httpx.CodeForbidden, nil)
	call("POST", attempt+"/submit", setup.peerToken, "", httpx.CodeNotFound, nil)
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
