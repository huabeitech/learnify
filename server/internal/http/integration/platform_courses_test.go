package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http/httptest"
	"testing"
	"time"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"
)

const coursesPath = "/api/v1/org/training/courses"
const recordsPath = "/api/v1/org/training/course-enrollments"

func (f *platformFixture) courses(t *testing.T, otherTenantLogin dto.LoginResponse) {
	courseID, currentCourse := f.publishCourse(t)
	coursePath := fmt.Sprintf("%s/%d", coursesPath, courseID)
	t.Run("organization course count after publication", func(t *testing.T) {
		path := fmt.Sprintf("/api/v1/admin/organizations/%d", f.org.ID)
		raw := f.call(t, "GET", path, f.root.AccessToken, "", 200, httpx.CodeOK)
		var org dto.PlatformOrganizationResponse
		if err := json.Unmarshal(raw, &org); err != nil || org.ID != f.org.ID || org.Courses != 1 {
			t.Fatalf("expected one course in organization %d: %s, %v", f.org.ID, raw, err)
		}
	})
	t.Run("course categories preserve content and enrollment", func(t *testing.T) {
		f.courseCategories(t, courseID, currentCourse, otherTenantLogin)
	})
	t.Run("soft delete an unlisted course", func(t *testing.T) {
		f.deleteCourse(t, coursePath)
	})
	var otherRecords dto.PageResult[dto.CourseEnrollmentRecord]
	rawRecords := f.call(t, "GET", recordsPath, otherTenantLogin.AccessToken, "", 200, httpx.CodeOK)
	if err := json.Unmarshal(rawRecords, &otherRecords); err != nil || otherRecords.Total != 0 ||
		len(otherRecords.Items) != 0 {
		t.Fatalf("unexpected records for another tenant: %s", rawRecords)
	}
	f.call(t, "GET", coursePath, otherTenantLogin.AccessToken, "", 404, httpx.CodeNotFound)
}

func (f *platformFixture) currentDraft(t *testing.T, coursePath string) dto.SavedCourseDraft {
	t.Helper()
	var draft dto.SavedCourseDraft
	raw := f.call(
		t,
		"GET",
		coursePath+"/editable",
		f.tenantLogin.AccessToken,
		"",
		200,
		httpx.CodeOK,
	)
	if err := json.Unmarshal(raw, &draft); err != nil {
		t.Fatal(err)
	}
	return draft
}

func (f *platformFixture) publishCourse(t *testing.T) (uint64, dto.CourseDetail) {
	f.call(t, "GET", coursesPath, "", "", 401, httpx.CodeUnauthorized)
	f.call(t, "GET", coursesPath, f.root.AccessToken, "", 403, httpx.CodeForbidden)
	f.call(
		t,
		"GET",
		coursesPath+"?page=0",
		f.tenantLogin.AccessToken,
		"",
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"POST",
		coursesPath,
		f.tenantLogin.AccessToken,
		`{"title":""}`,
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"POST",
		coursesPath,
		f.tenantLogin.AccessToken,
		`{"title":"缺少摘要"}`,
		400,
		httpx.CodeInvalidParam,
	)
	var createdDraft dto.SavedCourseDraft
	rawCreated := f.call(
		t,
		"POST",
		coursesPath,
		f.tenantLogin.AccessToken,
		`{"title":"入门课程","summary":"认识课程的基本内容","introduction":"<p>课程简介</p>"}`,
		201,
		httpx.CodeOK,
	)
	if err := json.Unmarshal(rawCreated, &createdDraft); err != nil || createdDraft.CourseID == 0 ||
		createdDraft.Lessons == nil ||
		createdDraft.Summary != "认识课程的基本内容" || createdDraft.Introduction != "<p>课程简介</p>" {
		t.Fatalf("create draft response: %s, %v", rawCreated, err)
	}
	var coursePage dto.PageResult[dto.CourseListItem]
	rawCourses := f.call(
		t,
		"GET",
		coursesPath+"?pageSize=1",
		f.tenantLogin.AccessToken,
		"",
		200,
		httpx.CodeOK,
	)
	if err := json.Unmarshal(rawCourses, &coursePage); err != nil || coursePage.Total != 1 ||
		len(coursePage.Items) != 1 {
		t.Fatalf("course page: %+v, %v", coursePage, err)
	}
	course := coursePage.Items[0]
	if course.Status != "draft" || course.ID != createdDraft.CourseID ||
		course.HasChanges || course.Summary != createdDraft.Summary ||
		course.UpdatedBy != "Tenant Operator" {
		t.Fatalf("created draft: %+v", course)
	}
	coursePath := fmt.Sprintf("%s/%d", coursesPath, course.ID)
	draftPath := coursePath + "/draft"
	publish := func(d dto.SavedCourseDraft, status, code int) {
		t.Helper()
		f.call(
			t,
			"POST",
			coursePath+"/publish",
			f.tenantLogin.AccessToken,
			fmt.Sprintf(`{"updatedAt":%q}`, d.UpdatedAt.Format(time.RFC3339Nano)),
			status,
			code,
		)
	}
	f.call(t, "GET", coursePath+"/editable", f.root.AccessToken, "", 403, httpx.CodeForbidden)
	if draft := f.currentDraft(t, coursePath); draft.PublishIssue == "" ||
		draft.Introduction != "<p>课程简介</p>" {
		t.Fatalf("incomplete editable draft: %+v", draft)
	}
	publish(createdDraft, 400, httpx.CodeInvalidParam)
	for _, lessons := range []string{
		`[{"title":"目录","kind":"folder"}]`,
		`[{"title":"章节","kind":"text","children":[{"title":"子章节","kind":"text"}]}]`,
		`[{"title":"章节","kind":"text","parentId":1}]`,
	} {
		body := fmt.Sprintf(`{"title":"入门课程","summary":"认识课程的基本内容","lessons":%s}`, lessons)
		f.call(t, "POST", coursesPath, f.tenantLogin.AccessToken, body, 400, httpx.CodeInvalidParam)
	}
	first := fmt.Sprintf(
		`{"baseUpdatedAt":%q,"title":"入门课程","summary":"认识课程的基本内容","lessons":[{"title":"第一节","kind":"text","content":"<h1>初始正文</h1>"}]}`,
		createdDraft.UpdatedAt.Format(time.RFC3339Nano),
	)
	var savedDraft dto.SavedCourseDraft
	rawSaved := f.call(t, "PUT", draftPath, f.tenantLogin.AccessToken, first, 200, httpx.CodeOK)
	if err := json.Unmarshal(rawSaved, &savedDraft); err != nil ||
		savedDraft.CourseID != course.ID ||

		len(savedDraft.Lessons) != 1 {
		t.Fatalf("save draft response: %s, %v", rawSaved, err)
	}
	next := fmt.Sprintf(
		`{"baseUpdatedAt":%q,"title":"入门课程","summary":"认识课程的基本内容","lessons":[{"title":"第一节","kind":"text","content":"<h1>初始正文</h1>"}]}`,
		savedDraft.UpdatedAt.Format(time.RFC3339Nano),
	)
	f.call(t, "PUT", draftPath, f.tenantLogin.AccessToken, next, 200, httpx.CodeOK)
	f.call(t, "PUT", draftPath, f.tenantLogin.AccessToken, first, 409, httpx.CodeConflict)
	publish(createdDraft, 409, httpx.CodeConflict)
	firstDraft := f.currentDraft(t, coursePath)
	publish(firstDraft, 200, httpx.CodeOK)
	publish(firstDraft, 409, httpx.CodeConflict)
	before := f.call(t, "GET", coursePath, f.tenantLogin.AccessToken, "", 200, httpx.CodeOK)
	base := f.currentDraft(t, coursePath)
	if base.HasChanges || base.Status != "listed" {
		t.Fatalf("not listed: %+v", base)
	}
	second := fmt.Sprintf(
		`{"baseUpdatedAt":%q,"title":"更新后的课程","summary":"新版摘要","lessons":[{"title":"第二版","kind":"text","content":"<p>更新</p>"}]}`,
		base.UpdatedAt.Format(time.RFC3339Nano),
	)
	f.call(t, "PUT", draftPath, f.tenantLogin.AccessToken, second, 200, httpx.CodeOK)
	rawCourses = f.call(
		t,
		"GET",
		coursesPath+"?keyword=更新后的课程",
		f.tenantLogin.AccessToken,
		"",
		200,
		httpx.CodeOK,
	)
	if err := json.Unmarshal(rawCourses, &coursePage); err != nil || coursePage.Total != 1 ||
		coursePage.Items[0].Title != "入门课程" || !coursePage.Items[0].HasChanges {
		t.Fatalf("draft search: %s, %v", rawCourses, err)
	}
	if current := f.call(t, "GET", coursePath, f.tenantLogin.AccessToken, "", 200, httpx.CodeOK); !bytes.Equal(
		before,
		current,
	) {
		t.Fatalf("saving a draft changed the published course: %s", current)
	}
	secondDraft := f.currentDraft(t, coursePath)
	publish(secondDraft, 200, httpx.CodeOK)
	var currentCourse dto.CourseDetail
	rawCurrent := f.call(
		t,
		"GET",
		fmt.Sprintf("%s/%d", coursesPath, course.ID),
		f.tenantLogin.AccessToken,
		"",
		200,
		httpx.CodeOK,
	)
	if err := json.Unmarshal(rawCurrent, &currentCourse); err != nil ||
		currentCourse.Title != "更新后的课程" || currentCourse.Summary != "新版摘要" {
		t.Fatalf("current course: %+v, %v", currentCourse, err)
	}

	return course.ID, currentCourse
}

func (f *platformFixture) courseCategories(
	t *testing.T,
	courseID uint64,
	currentCourse dto.CourseDetail,
	otherTenantLogin dto.LoginResponse,
) {
	coursePath := fmt.Sprintf("%s/%d", coursesPath, courseID)
	draftPath := coursePath + "/draft"

	const categoriesPath = "/api/v1/org/training/course-categories"
	token := f.tenantLogin.AccessToken
	f.call(t, "GET", categoriesPath, f.root.AccessToken, "", 403, httpx.CodeForbidden)
	f.call(t, "GET", coursesPath+"?categoryId=-1", token, "", 400, httpx.CodeInvalidParam)
	overview := func() dto.CourseCategoryOverview {
		t.Helper()
		var result dto.CourseCategoryOverview
		raw := f.call(t, "GET", categoriesPath, token, "", 200, httpx.CodeOK)
		if err := json.Unmarshal(raw, &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	f.call(t, "POST", categoriesPath, token, `{"name":"入门"}`, 201, httpx.CodeOK)
	f.call(t, "POST", categoriesPath, token, `{"name":" 入门 "}`, 409, httpx.CodeConflict)
	f.call(t, "POST", categoriesPath, token, `{"name":"进阶"}`, 201, httpx.CodeOK)
	initial := overview()
	if initial.Total != 1 || initial.Uncategorized != 1 || len(initial.Categories) != 2 {
		t.Fatalf("unexpected initial overview: %+v", initial)
	}
	first, second := initial.Categories[0], initial.Categories[1]
	firstPath := fmt.Sprintf("%s/%d", categoriesPath, first.ID)
	f.call(t, "PUT", firstPath, token, `{"name":"基础"}`, 200, httpx.CodeOK)
	f.call(t, "PUT", firstPath+"/move", token, fmt.Sprintf(
		`{"targetId":%d,"placement":"after"}`, second.ID,
	), 200, httpx.CodeOK)
	moved := overview().Categories
	if moved[0].ID != second.ID || moved[1].ID != first.ID || moved[1].Name != "基础" {
		t.Fatalf("unexpected category order: %+v", moved)
	}

	f.call(t, "GET", coursesPath+"?status=invalid", token, "", 400, httpx.CodeInvalidParam)
	f.call(t, "PUT", coursePath+"/listed", token, `{}`, 400, httpx.CodeInvalidParam)
	f.call(
		t,
		"PUT",
		coursePath+"/listed",
		f.root.AccessToken,
		`{"listed":true}`,
		403,
		httpx.CodeForbidden,
	)
	f.call(t, "PUT", coursePath+"/listed", token, `{"listed":true}`, 200, httpx.CodeOK)
	joinPath := fmt.Sprintf("/api/v1/org/courses/library/%d/join", courseID)
	var enrollment uint64
	if err := json.Unmarshal(f.call(t, "POST", joinPath, token, "", 200, httpx.CodeOK), &enrollment); err != nil {
		t.Fatal(err)
	}
	t.Run("managed enrollment records", func(t *testing.T) {
		f.enrollmentRecords(
			t,
			joinPath,
			enrollment,
			currentCourse.Title,
			otherTenantLogin.AccessToken,
		)
	})
	learningPath := fmt.Sprintf("/api/v1/org/courses/learning/%d", enrollment)
	for _, action := range []string{"visit", "complete"} {
		path := fmt.Sprintf(
			"%s/chapters/%d/%s",
			learningPath,
			currentCourse.Lessons[0].ID,
			action,
		)
		f.call(t, "PUT", path, token, "", 404, httpx.CodeNotFound)
	}
	publishedDetail := f.call(t, "GET", learningPath, token, "", 200, httpx.CodeOK)

	assignment := fmt.Sprintf(
		`{"categoryId":%d,"baseUpdatedAt":%q}`,
		first.ID,
		f.currentDraft(t, coursePath).UpdatedAt.Format(time.RFC3339Nano),
	)
	f.call(t, "PUT", coursePath+"/category", token, assignment, 200, httpx.CodeOK)
	f.call(t, "PUT", coursePath+"/category", token, assignment, 409, httpx.CodeConflict)
	if current := f.call(t, "GET", learningPath, token, "", 200, httpx.CodeOK); !bytes.Equal(
		publishedDetail,
		current,
	) {
		t.Fatalf("changing category altered the published course detail: %s", current)
	}
	f.call(t, "DELETE", firstPath, token, "", 409, httpx.CodeConflict)
	f.call(t, "POST", coursesPath, token, fmt.Sprintf(
		`{"title":"分类草稿","summary":"按分类浏览课程","categoryId":%d}`, first.ID,
	), 201, httpx.CodeOK)
	filter := fmt.Sprintf("?categoryId=%d&status=listed", first.ID)
	var result dto.PageResult[dto.CourseListItem]
	raw := f.call(t, "GET", coursesPath+filter, token, "", 200, httpx.CodeOK)
	if err := json.Unmarshal(raw, &result); err != nil || result.Total != 1 ||
		len(result.Items) != 1 || result.Items[0].ID != courseID ||
		result.Items[0].CategoryID == nil || *result.Items[0].CategoryID != first.ID {
		t.Fatalf("unexpected published course after category change: %s", raw)
	}
	editablePath := coursePath + "/editable"
	var editable dto.SavedCourseDraft
	raw = f.call(t, "GET", editablePath, token, "", 200, httpx.CodeOK)
	if err := json.Unmarshal(raw, &editable); err != nil || editable.CategoryID == nil ||
		*editable.CategoryID != first.ID || editable.Title != currentCourse.Title {
		t.Fatalf("editable course should include its category and published content: %s", raw)
	}
	draftInput := fmt.Sprintf(
		`{"baseUpdatedAt":%q,"title":"分类及内容修改","summary":"新版摘要","categoryId":0}`,
		editable.UpdatedAt.Format(time.RFC3339Nano),
	)
	raw = f.call(t, "PUT", draftPath, token, draftInput, 200, httpx.CodeOK)
	var edited dto.SavedCourseDraft
	if err := json.Unmarshal(raw, &edited); err != nil || edited.CategoryID != nil ||
		edited.Title != "分类及内容修改" {
		t.Fatalf("draft save should persist both changes: %s", raw)
	}
	raw = f.call(
		t,
		"GET",
		coursesPath+"?status=listed",
		token,
		"",
		200,
		httpx.CodeOK,
	)
	if err := json.Unmarshal(raw, &result); err != nil || len(result.Items) != 1 ||
		result.Items[0].Status != "listed" || !result.Items[0].HasChanges || result.Items[0].Summary != editable.Summary {
		t.Fatalf("pending course should display the published summary: %s", raw)
	}
	if current := f.call(t, "GET", learningPath, token, "", 200, httpx.CodeOK); !bytes.Equal(
		publishedDetail,
		current,
	) {
		t.Fatalf("draft save altered the published course detail: %s", current)
	}
	discard := func(at time.Time, status, code int) {
		f.call(
			t,
			"DELETE",
			draftPath,
			token,
			fmt.Sprintf(`{"updatedAt":%q}`, at.Format(time.RFC3339Nano)),
			status,
			code,
		)
	}
	discard(editable.UpdatedAt, 409, httpx.CodeConflict)
	discard(edited.UpdatedAt, 200, httpx.CodeOK)
	if reset := f.currentDraft(t, coursePath); reset.HasChanges ||
		reset.Title != currentCourse.Title {
		t.Fatalf("failed to discard: %+v", reset)
	}
	f.call(t, "DELETE", firstPath, token, "", 409, httpx.CodeConflict)
	f.call(
		t,
		"DELETE",
		fmt.Sprintf("%s/%d", categoriesPath, second.ID),
		token,
		"",
		200,
		httpx.CodeOK,
	)
	if current := overview(); current.Uncategorized != 1 || current.Categories[0].Count != 1 {
		t.Fatalf("unexpected final overview: %+v", current)
	}
}

func (f *platformFixture) enrollmentRecords(
	t *testing.T,
	joinPath string,
	enrollment uint64,
	title, otherToken string,
) {
	token := f.tenantLogin.AccessToken

	f.call(t, "POST", joinPath, token, "", 200, httpx.CodeOK)
	f.call(t, "GET", recordsPath, "", "", 401, httpx.CodeUnauthorized)
	f.call(t, "GET", recordsPath, f.root.AccessToken, "", 403, httpx.CodeForbidden)
	f.call(t, "GET", recordsPath+"?from=invalid", token, "", 400, httpx.CodeInvalidParam)
	var records dto.PageResult[dto.CourseEnrollmentRecord]
	raw := f.call(
		t,
		"GET",
		recordsPath+"?learner=tenant-admin&pageSize=1",
		token,
		"",
		200,
		httpx.CodeOK,
	)
	if err := json.Unmarshal(raw, &records); err != nil || records.Total != 1 ||
		len(records.Items) != 1 {
		t.Fatalf("unexpected course enrollments: %s", raw)
	}
	row := records.Items[0]
	if row.ID != enrollment || row.Name != f.tenantLogin.User.DisplayName ||
		row.DepartmentName != "" ||
		row.Title != title ||
		row.EnrolledAt.IsZero() ||
		row.Avatar != "" ||
		bytes.Contains(raw, []byte("tenant-admin")) {
		t.Fatalf("unexpected enrollment details: %s", raw)
	}
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	scoped := services.UserService.WithContext(tenant.WithOrganization(t.Context(), f.org.ID))
	recordAvatarPath, err := scoped.UpdateAvatar(f.tenantLogin.User, picture.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", recordAvatarPath, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	f.router.ServeHTTP(response, req)
	if _, err := png.Decode(response.Body); response.Code != 200 ||
		response.Header().Get("Content-Type") != "image/png" ||
		err != nil {
		t.Fatalf("reading enrollment avatar: HTTP %d, %v", response.Code, err)
	}
	raw = f.call(t, "GET", recordsPath, token, "", 200, httpx.CodeOK)
	if err := json.Unmarshal(raw, &records); err != nil || len(records.Items) != 1 ||
		records.Items[0].Avatar != recordAvatarPath {
		t.Fatalf("missing enrollment avatar: %s", raw)
	}
	f.call(t, "GET", recordAvatarPath, otherToken, "", 404, httpx.CodeNotFound)
	for _, filter := range []string{"department=missing", "title=missing", "until=2000-01-01T00:00:00Z", "page=2"} {
		raw = f.call(t, "GET", recordsPath+"?"+filter, token, "", 200, httpx.CodeOK)
		if err := json.Unmarshal(raw, &records); err != nil || len(records.Items) != 0 {
			t.Fatalf("unexpected filtered enrollment page: %s", raw)
		}
	}
}

func (f *platformFixture) deleteCourse(t *testing.T, coursePath string) {
	token := f.tenantLogin.AccessToken
	f.call(t, "DELETE", coursePath, "", "", 401, httpx.CodeUnauthorized)
	f.call(t, "DELETE", coursePath, f.root.AccessToken, "", 403, httpx.CodeForbidden)
	f.call(t, "DELETE", coursesPath+"/invalid", token, "", 400, httpx.CodeInvalidParam)
	f.call(t, "PUT", coursePath+"/listed", token, `{"listed":true}`, 200, httpx.CodeOK)
	var before dto.CourseCategoryOverview
	categoriesPath := "/api/v1/org/training/course-categories"
	if err := json.Unmarshal(f.call(t, "GET", categoriesPath, token, "", 200, httpx.CodeOK), &before); err != nil {
		t.Fatal(err)
	}
	f.call(t, "DELETE", coursePath, token, "", 409, httpx.CodeConflict)
	f.call(t, "PUT", coursePath+"/listed", token, `{"listed":false}`, 200, httpx.CodeOK)
	f.call(t, "DELETE", coursePath, token, "", 200, httpx.CodeOK)
	f.call(t, "DELETE", coursePath, token, "", 404, httpx.CodeNotFound)
	for _, path := range []string{coursePath, coursePath + "/editable"} {
		f.call(t, "GET", path, token, "", 404, httpx.CodeNotFound)
	}
	f.call(
		t,
		"PUT",
		coursePath+"/listed",
		token,
		`{"listed":true}`,
		400,
		httpx.CodeInvalidParam,
	)
	var overview dto.CourseCategoryOverview
	raw := f.call(t, "GET", categoriesPath, token, "", 200, httpx.CodeOK)
	if err := json.Unmarshal(raw, &overview); err != nil || overview.Total != before.Total-1 ||
		overview.Uncategorized != before.Uncategorized-1 {
		t.Fatalf("deleted course included in category totals: %s", raw)
	}
	var list dto.PageResult[dto.CourseListItem]
	raw = f.call(t, "GET", coursesPath+"?status=listed", token, "", 200, httpx.CodeOK)
	if err := json.Unmarshal(raw, &list); err != nil || list.Total != 0 ||
		len(list.Items) != 0 {
		t.Fatalf("deleted course visible in management list: %s", raw)
	}
	var draft dto.SavedCourseDraft
	raw = f.call(
		t,
		"POST",
		coursesPath,
		token,
		`{"title":"草稿","summary":"即将删除的草稿"}`,
		201,
		httpx.CodeOK,
	)
	if err := json.Unmarshal(raw, &draft); err != nil {
		t.Fatal(err)
	}
	f.call(
		t,
		"DELETE",
		fmt.Sprintf("%s/%d", coursesPath, draft.CourseID),
		token,
		"",
		200,
		httpx.CodeOK,
	)
}
