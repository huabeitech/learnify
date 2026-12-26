package http

import (
	"fmt"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	tr "learnify/server/internal/services/training"
	"testing"
	"time"
)

func TestCertificateScopeAndRevocation(t *testing.T) {
	f := newExamTestSetup(t)
	path := "/api/v1/org/"
	f.call("GET", path+"certificates", f.peerToken, "", httpx.CodeForbidden, nil)
	c := tr.Certificate{
		Name:    "入职结业",
		Enabled: true,
		Design: tr.Design{
			Issuer: "测试学院",
			Title:  "结业证书",
			Body:   "已完成培训",
			Prefix: "LF",
			Unit:   "forever",
			Style:  "blue",
		},
	}
	id, err := f.svc.SaveCertificate(c)
	if err != nil {
		t.Fatal(err)
	}
	in := tr.AwardInput{
		Source:  "manual",
		Date:    time.Now().Format(time.DateOnly),
		Note:    "线下培训",
		Users:   []string{f.svc.User, f.svc.User},
		Confirm: true,
	}
	for n := 0; n < 2; n++ {
		list, err := f.svc.Award(id, in)
		if err != nil || len(list) != 1 || (list[0].Skip != "") != (n == 1) {
			t.Fatalf("issue %v %v", list, err)
		}
	}
	var page dto.PageResult[tr.Issue]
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
	if _, err = f.svc.SaveCertificate(c); err != nil {
		t.Fatal(err)
	}
	var v tr.Verification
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
	if f.svc.DeleteCertificate(id) == nil {
		t.Fatal("deleted issued certificate")
	}
}

func TestCertificateHistoryAndExpiry(t *testing.T) {
	f := newExamTestSetup(t)
	s := f.svc
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	draft, err := s.SaveCourseDraft(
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
	check(s.PublishCourse(draft.CourseID, draft.UpdatedAt))
	enrollment, err := s.JoinCourse(draft.CourseID)
	check(err)
	detail, err := s.LearningDetail("library", draft.CourseID)
	check(err)
	chapter := detail.Lessons[0].ID
	check(s.OpenChapter(enrollment, chapter))
	_, err = s.StudyChapter(enrollment, chapter, dto.StudyInput{Complete: true})
	check(err)
	source := fmt.Sprint("course:", draft.CourseID)
	c := tr.Certificate{
		Name:    "安全",
		Enabled: true,
		Sources: []string{source},
		Design: tr.Design{
			Issuer:   "测试学院",
			Title:    "安全",
			Body:     "完成【课程名称】",
			Prefix:   "A",
			Unit:     "day",
			Duration: 10,
			Style:    "gold",
		},
	}
	id, err := s.SaveCertificate(c)
	check(err)
	if _, err = s.SaveCertificate(c); err == nil {
		t.Fatal("duplicate rule")
	}
	in := tr.AwardInput{Source: source}
	preview, err := s.Award(id, in)
	check(err)
	if len(preview) != 1 || preview[0].Skip != "" {
		t.Fatal(preview)
	}
	page := dto.PageQuery{Page: 1, PageSize: 10}
	list, err := s.Certificates(page, "")
	check(err)
	if len(list.Items) != 1 || list.Items[0].Count != 0 {
		t.Fatal("unexpected retroactive issue")
	}
	in.Confirm = true
	in.Users = []string{s.User}
	_, err = s.Award(id, in)
	check(err)
	_, err = s.Award(id, in)
	check(err)
	list, err = s.Certificates(page, "")
	check(err)
	if list.Items[0].Count != 1 {
		t.Fatal(list)
	}
	results, err := s.Issues(
		page,
		tr.IssueQuery{Certificate: fmt.Sprint(id), Status: "即将到期"},
		false,
	)
	check(err)
	if results.Total != 1 ||
		results.Items[0].Until != time.Now().AddDate(0, 0, 9).Format(time.DateOnly) {
		t.Fatal(results)
	}
}
