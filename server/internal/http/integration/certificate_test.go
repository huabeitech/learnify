package integration

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"learnify/server/internal/pkg/certificate"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
)

func TestCertificateScopeAndRevocation(t *testing.T) {
	f := newTrainingFixture(t)
	path := "/api/v1/org/"
	f.call("GET", path+"certificates", f.peerToken, "", httpx.CodeForbidden, nil)
	c := dto.SaveCertificateRequest{
		Name:    "入职结业",
		Enabled: true,
		Design: certificate.Design{
			Issuer: "测试学院",
			Title:  "结业证书",
			Body:   "已完成培训",
			Prefix: "LF",
			Unit:   "forever",
			Style:  "blue",
		},
	}
	id, err := services.CertificateService.Save(f.svc, c)
	if err != nil {
		t.Fatal(err)
	}
	in := dto.AwardCertificateRequest{
		Date:    time.Now().Format(time.DateOnly),
		Note:    "线下培训",
		Users:   []string{f.svc.User, f.svc.User},
		Confirm: true,
	}
	for n := 0; n < 2; n++ {
		list, err := services.CertificateService.Award(f.svc, id, in)
		if err != nil || len(list) != 1 || (list[0].Skip != "") != (n == 1) {
			t.Fatalf("issue %v %v", list, err)
		}
	}
	var page dto.PageResult[dto.CertificateIssueResponse]
	f.call("GET", path+"my-certificates", f.token, "", 0, &page)
	if page.Total != 1 {
		t.Fatal(page)
	}
	row := page.Items[0]
	f.call("GET", path+"my-certificates", f.peerToken, "", 0, &page)
	if page.Total != 0 {
		t.Fatal("exposed another learner's certificate")
	}
	f.call("GET", path+"certificate-check/"+row.Token, f.otherToken, "", httpx.CodeNotFound, nil)
	f.call("GET", path+"public-certificates/"+row.Token, "", "", httpx.CodeNotFound, nil)
	c.Public = true
	c.ID = id
	c.Design.Title = "新标题"
	if _, err = services.CertificateService.Save(f.svc, c); err != nil {
		t.Fatal(err)
	}
	var v dto.CertificateVerificationResponse
	f.call("GET", path+"public-certificates/"+row.Token, "", "", 0, &v)
	if v.Holder == row.Holder || v.Status != "有效" {
		t.Fatal(v)
	}
	revoke := fmt.Sprintf("%scertificate-issues/%d/revoke", path, row.ID)
	f.call("POST", revoke, f.token, `{"reason":"误发"}`, 0, nil)
	f.call("GET", path+"public-certificates/"+row.Token, "", "", 0, &v)
	if v.Status != "已撤销" {
		t.Fatal(v)
	}
	f.call("GET", path+"my-certificates", f.token, "", 0, &page)
	if page.Items[0].Proof.Title != "结业证书" {
		t.Fatal("snapshot changed")
	}
	if services.CertificateService.Delete(f.svc, id) == nil {
		t.Fatal("deleted issued certificate")
	}
}

func TestCertificateHistoryAndExpiry(t *testing.T) {
	f := newTrainingFixture(t)
	s := f.svc
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	draft, err := services.CourseService.SaveDraft(s,
		0,
		dto.CourseDraftInput{
			Title:   "安全",
			Summary: "规范",
			Lessons: []dto.CourseLessonInput{
				{Kind: enums.LessonKindText, Title: "第一章", Content: "学习内容"},
			},
		},
		nil,
		nil,
	)
	check(err)
	check(services.CourseService.Publish(s, draft.CourseID, draft.UpdatedAt))
	enrollment, err := services.LearningService.JoinCourse(s, draft.CourseID)
	check(err)
	detail, err := services.LearningService.Detail(s, "library", draft.CourseID)
	check(err)
	chapter := detail.Lessons[0].ID
	check(services.LearningService.OpenChapter(s, enrollment, chapter))
	_, err = services.LearningService.StudyChapter(
		s,
		enrollment,
		chapter,
		dto.StudyInput{Complete: true},
	)
	check(err)
	source := fmt.Sprint("course:", draft.CourseID)
	c := dto.SaveCertificateRequest{
		Name:    "安全",
		Enabled: true,

		Design: certificate.Design{
			Issuer:   "测试学院",
			Title:    "安全",
			Body:     "完成【课程名称】",
			Prefix:   "A",
			Unit:     "day",
			Duration: 10,
			Style:    "gold",
		},
	}
	id, err := services.CertificateService.Save(s, c)
	check(err)
	cfg := dto.SaveCertificateRuleRequest{
		CertificateID: id,
		Sources:       []string{source},
		Enabled:       true,
	}
	rules, err := services.CertificateService.SaveRules(s, 0, cfg)
	check(err)
	if _, err = services.CertificateService.SaveRules(s, 0, cfg); err == nil {
		t.Fatal("duplicate rule")
	}
	in := dto.AwardCertificateRequest{RuleID: &rules[0]}
	preview, err := services.CertificateService.Award(s, id, in)
	check(err)
	if len(preview) != 1 || preview[0].Skip != "" {
		t.Fatal(preview)
	}
	page := dto.PageQuery{Page: 1, PageSize: 10}
	list, err := services.CertificateService.List(s, page, "")
	check(err)
	if len(list.Items) != 1 || list.Items[0].Count != 0 {
		t.Fatal("unexpected retroactive issue")
	}
	in.Confirm = true
	in.Users = []string{s.User}
	_, err = services.CertificateService.Award(s, id, in)
	check(err)
	_, err = services.CertificateService.Award(s, id, in)
	check(err)
	// Submitting a list item must not override the rule and issue counts.
	update := list.Items[0]
	update.RuleCount, update.Count = 99, 99
	body, err := json.Marshal(update)
	check(err)
	f.call("POST", "/api/v1/org/certificates", f.token, string(body), httpx.CodeOK, nil)
	f.call("GET", "/api/v1/org/certificates", f.token, "", httpx.CodeOK, &list)
	if len(list.Items) != 1 || list.Items[0].Count != 1 || list.Items[0].RuleCount != 1 {
		t.Fatal(list)
	}
	results, err := services.CertificateService.Issues(s,
		page,
		dto.CertificateIssueQuery{Certificate: fmt.Sprint(id), Status: "即将到期"},
		false,
	)
	check(err)
	if results.Total != 1 ||
		results.Items[0].Until != time.Now().AddDate(0, 0, 9).Format(time.DateOnly) {
		t.Fatal(results)
	}

	check(services.CertificateService.DeleteRule(s, rules[0]))
	results, err = services.CertificateService.Issues(
		s,
		page,
		dto.CertificateIssueQuery{Rule: fmt.Sprint(rules[0])},
		false,
	)
	check(err)
	if results.Total != 1 {
		t.Fatal("removing a rule must retain issue history")
	}
	if _, err = services.CertificateService.Award(s, id, in); err == nil {
		t.Fatal("deleted rule allowed backfill")
	}
}
func TestIndependentCertificateRules(t *testing.T) {
	f := newTrainingFixture(t)
	s := f.svc
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	f.input.Publish = true
	exam, err := services.ExamService.Save(s, "", f.input)
	check(err)
	source := "exam:" + exam
	def := dto.SaveCertificateRequest{
		Name:    "考试合格",
		Enabled: true,
		Design: certificate.Design{
			Issuer: "学院",
			Title:  "合格证",
			Body:   "已达标",
			Prefix: "QA",
			Unit:   "forever",
			Style:  "blue",
		},
	}
	id, err := services.CertificateService.Save(s, def)
	check(err)
	def.ID = id
	path := "/api/v1/org/certificate-rules"
	f.call("GET", path, "", "", httpx.CodeUnauthorized, nil)
	f.call("GET", path, f.peerToken, "", httpx.CodeForbidden, nil)
	f.call("GET", path+"?page=0", f.token, "", httpx.CodeInvalidParam, nil)
	cfg := dto.SaveCertificateRuleRequest{
		CertificateID: id,
		Sources:       []string{source, source},
		Enabled:       true,
	}
	if _, err = services.CertificateService.SaveRules(s, 0, cfg); err == nil {
		t.Fatal("duplicated batch must roll back")
	}
	cfg.Sources = []string{source}
	ids, err := services.CertificateService.SaveRules(s, 0, cfg)
	check(err)
	if services.CertificateService.Delete(s, id) == nil {
		t.Fatal("deleted a certificate in use")
	}
	route := fmt.Sprintf("%s/%d", path, ids[0])
	f.call("DELETE", route, f.otherToken, "", httpx.CodeConflict, nil)
	var list dto.PageResult[dto.CertificateRuleResponse]
	f.call("GET", path+"?kind=exam&status=enabled", f.token, "", 0, &list)
	if list.Total != 1 {
		t.Fatal(list)
	}
	first := list.Items[0].EffectiveAt
	def.Enabled = false
	def.Design.Title = "新版证书"
	_, err = services.CertificateService.Save(s, def)
	check(err)
	f.call("GET", path, f.token, "", 0, &list)
	row := list.Items[0]
	if row.CertificateEnabled || !row.Enabled || !row.EffectiveAt.Equal(first) {
		t.Fatal("certificate edit modified rule", row)
	}
	def.Enabled = true
	_, err = services.CertificateService.Save(s, def)
	check(err)
	body := fmt.Sprintf(`{"certificateId":%d,"sources":[%q],"enabled":false}`, id, source)
	f.call("PUT", route, f.token, body, 0, nil)
	if _, err = services.CertificateService.Award(s, id, dto.AwardCertificateRequest{RuleID: &ids[0]}); err == nil {
		t.Fatal("disabled rule allowed backfill")
	}
	_, err = services.CertificateService.SaveRules(s, ids[0], cfg)
	check(err)
	f.call("GET", path+"?source="+source, f.token, "", 0, &list)
	if list.Total != 1 || !list.Items[0].EffectiveAt.After(first) {
		t.Fatal("rule did not restart")
	}
	f.call("DELETE", route, f.token, "", 0, nil)
	check(services.CertificateService.Delete(s, id))
}

func TestCertificatePageSnapshots(t *testing.T) {
	f := newTrainingFixture(t)
	const path = "/api/v1/org/certificates/background"
	f.call("POST", path, "", "{}", httpx.CodeUnauthorized, nil)
	f.call("POST", path, f.peerToken, "{}", httpx.CodeForbidden, nil)
	f.call("POST", path, f.token, "{}", httpx.CodeInvalidParam, nil)
	text := certificate.Element{
		Kind:    "text",
		Value:   "【学员姓名】",
		W:       500,
		H:       120,
		Size:    55,
		Color:   "#123456",
		Opacity: 1,
		Leading: 1.5,
	}
	sheet := certificate.Page{
		Frame:    "gold",
		Paper:    "#ffffff",
		Elements: []certificate.Element{text},
	}
	second := certificate.Page{
		Frame:    "plain",
		Portrait: true,
		Paper:    "#ffffff",
		Elements: []certificate.Element{text},
	}
	c := dto.SaveCertificateRequest{
		Name:    "跨页验收",
		Enabled: true,
		Design: certificate.Design{
			Style:  "blue",
			Issuer: "测试",
			Prefix: "QA",
			Unit:   "forever",
			Pages:  []certificate.Page{sheet, second},
		},
	}
	e := &second.Elements[0]
	for _, bad := range []certificate.Element{
		{Kind: "image", Value: "https://example.com/a.png", W: 100, H: 100, Opacity: 1},
		{Kind: "qr", W: 101, H: 100, Opacity: 1},
		{Kind: "qr", X: 1100, W: 100, H: 100, Opacity: 1},
	} {
		*e = bad
		if _, err := services.CertificateService.Save(f.svc, c); err == nil {
			t.Fatal("invalid element accepted")
		}
	}
	*e = text
	e.Value = "【课程名称】"
	id, err := services.CertificateService.Save(f.svc, c)
	if err != nil {
		t.Fatal(err)
	}
	c.ID = id
	in := dto.AwardCertificateRequest{
		Users:   []string{f.svc.User},
		Date:    time.Now().Format(time.DateOnly),
		Note:    "验收",
		Confirm: true,
	}
	list, err := services.CertificateService.Award(f.svc, id, in)
	if err == nil && (len(list) == 0 || list[0].Skip == "") {
		t.Fatal("page 2 course requirement ignored")
	}
	e.Value = "签发时的附页"
	if _, err = services.CertificateService.Save(f.svc, c); err != nil {
		t.Fatal(err)
	}
	if _, err = services.CertificateService.Award(f.svc, id, in); err != nil {
		t.Fatal(err)
	}
	e.Value = "更新后的附页"
	if _, err = services.CertificateService.Save(f.svc, c); err != nil {
		t.Fatal(err)
	}
	var page dto.PageResult[dto.CertificateIssueResponse]
	f.call("GET", "/api/v1/org/my-certificates", f.token, "", 0, &page)
	if len(page.Items) != 1 {
		t.Fatal("missing issue")
	}
	pages := page.Items[0].Proof.Pages
	if len(pages) != 2 || !pages[1].Portrait || pages[1].Elements[0].Value != "签发时的附页" {
		t.Fatal("snapshot did not survive edit")
	}
}
