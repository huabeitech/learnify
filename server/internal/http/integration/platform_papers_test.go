package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime"
	"net/http/httptest"
	"strings"
	"testing"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

func (f *platformFixture) paperImport(t *testing.T) {
	const path = "/api/v1/org/training/paper-imports"
	for _, r := range []struct{ method, suffix string }{{"GET", ""}, {"POST", ""}, {"GET", "/7"}, {"GET", "/7/source"}, {"GET", "/7/items"}, {"PATCH", "/7/draft"}, {"POST", "/7/publish"}, {"POST", "/7/retry"}} {
		f.call(t, r.method, path+r.suffix, "", "{}", 401, httpx.CodeUnauthorized)
		f.call(t, r.method, path+r.suffix, f.root.AccessToken, "{}", 403, httpx.CodeForbidden)
	}
	f.call(t, "GET", path+"/invalid", f.tenantLogin.AccessToken, "", 400, httpx.CodeInvalidParam)
	f.call(t, "GET", path+"/7", f.tenantLogin.AccessToken, "", 404, httpx.CodeNotFound)
	f.call(t, "POST", path, f.tenantLogin.AccessToken, "{}", 400, httpx.CodeInvalidParam)
}

func (f *platformFixture) papers(t *testing.T, otherTenantLogin dto.LoginResponse) {
	papersPath := "/api/v1/org/training/papers"
	paperService := services.NewScope(
		tenant.DB(f.db, tenant.WithOrganization(t.Context(), f.org.ID)),
		f.tenantLogin.User.ID,
	)

	if err := services.QuestionService.Save(paperService, []dto.Question{{
		Kind: qkind.QuestionKindSingleChoice, Stem: questioncontent.FromText("请选择正确选项"), Explanation: questioncontent.FromText("参考材料"),
		AnswerKey: dto.AnswerKey{OptionIDs: []uint64{1}}, Options: []dto.Choice{{Content: questioncontent.FromText("选项甲"), ClientID: 1}, {Content: questioncontent.FromText("选项乙")}},
	}}); err != nil {
		t.Fatal(err)
	}
	questions, err := services.QuestionService.List(paperService, "", 0)
	if err != nil || len(questions) != 1 {
		t.Fatalf("question fixture: %+v, %v", questions, err)
	}
	if err := services.PaperService.Save(paperService, dto.Material{
		NamedItem: dto.NamedItem{Name: "培训试卷"},
		Items:     []dto.MaterialItem{{QuestionID: questions[0].ID, Points: 10}},
	}); err != nil {
		t.Fatal(err)
	}
	papers, err := services.PaperService.List(
		paperService,
		dto.PageQuery{Page: 1, PageSize: 10},
		"", nil,
	)
	if err != nil || len(papers.Items) != 1 {
		t.Fatalf("paper fixture: %+v, %v", papers, err)
	}
	paper := papers.Items[0]
	t.Run("question display and authoring", func(t *testing.T) {
		path := "/api/v1/org/training/questions"
		token := f.tenantLogin.AccessToken
		list := f.call(t, "GET", path, token, "", 200, httpx.CodeOK)
		if strings.Contains(string(list), "schemaVersion") {
			t.Fatal("list exposed source document")
		}
		var rows dto.PageResult[struct {
			Stem, Explanation string
			Options           []struct{ Content string }
		}]
		if err := json.Unmarshal(list, &rows); err != nil {
			t.Fatal(err)
		}
		if len(rows.Items) != 1 || !strings.Contains(rows.Items[0].Stem, "<p>请选择正确选项</p>") ||
			!strings.Contains(rows.Items[0].Options[0].Content, "<p>选项甲</p>") {
			t.Fatal("missing rendered question or option")
		}
		sourcePath := fmt.Sprintf("%s/%s/source", path, questions[0].ID)
		f.call(t, "GET", sourcePath, "", "", 401, httpx.CodeUnauthorized)
		f.call(t, "GET", path+"/1/source", token, "", 400, httpx.CodeInvalidParam)
		var source dto.Question
		if err := json.Unmarshal(f.call(t, "GET", sourcePath, token, "", 200, httpx.CodeOK), &source); err != nil ||
			source.Stem.Text() != "请选择正确选项" {
			t.Fatal("invalid editor source", err)
		}
		var preview string
		if err := json.Unmarshal(f.call(t, "POST", path+"/preview", token, string(source.Stem), 200, httpx.CodeOK), &preview); err != nil ||
			preview != rows.Items[0].Stem {
			t.Fatal("preview differs from saved question", err)
		}
	})
	t.Run("paper categories", func(t *testing.T) {
		categoriesPath := "/api/v1/org/training/paper-categories"
		token := f.tenantLogin.AccessToken
		f.call(t, "GET", categoriesPath, "", "", 401, httpx.CodeUnauthorized)
		f.call(t, "GET", categoriesPath, f.root.AccessToken, "", 403, httpx.CodeForbidden)
		f.call(t, "POST", categoriesPath, token, `{"name":"   "}`, 400, httpx.CodeInvalidParam)
		f.call(t, "POST", categoriesPath, token, `{"name":"  物理 "}`, 201, httpx.CodeOK)
		f.call(t, "POST", categoriesPath, token, `{"name":"物理"}`, 409, httpx.CodeConflict)
		overview := func() dto.PaperCategoryOverview {
			t.Helper()
			var result dto.PaperCategoryOverview
			if err := json.Unmarshal(f.call(t, "GET", categoriesPath, token, "", 200, httpx.CodeOK), &result); err != nil {
				t.Fatal(err)
			}
			return result
		}
		initialCategories := overview()
		if initialCategories.Total != 1 || initialCategories.Uncategorized != 1 ||
			len(initialCategories.Categories) != 1 ||
			initialCategories.Categories[0].Name != "物理" {
			t.Fatalf("unexpected categories: %+v", initialCategories)
		}
		categoryID := initialCategories.Categories[0].ID
		categoryPath := fmt.Sprintf("%s/%d", categoriesPath, categoryID)
		movePath := fmt.Sprintf("%s/%d/category", papersPath, paper.ID)
		f.call(t, "PUT", categoryPath, token, `{"name":"力学"}`, 200, httpx.CodeOK)
		f.call(t, "PUT", movePath, token, `{}`, 400, httpx.CodeInvalidParam)
		f.call(
			t,
			"PUT",
			movePath,
			token,
			fmt.Sprintf(`{"categoryId":%d}`, categoryID),
			200,
			httpx.CodeOK,
		)
		f.call(
			t,
			"PUT",
			papersPath+"/category",
			token,
			`{"paperIds":[],"categoryId":0}`,
			400,
			httpx.CodeInvalidParam,
		)
		f.call(
			t,
			"PUT",
			papersPath+"/category",
			token,
			fmt.Sprintf(`{"paperIds":[%d],"categoryId":%d}`, paper.ID, categoryID),
			200,
			httpx.CodeOK,
		)
		f.call(
			t,
			"PUT",
			papersPath+"/category",
			token,
			fmt.Sprintf(`{"paperIds":[%d,999999],"categoryId":0}`, paper.ID),
			404,
			httpx.CodeNotFound,
		)
		f.call(t, "DELETE", categoryPath, token, "", 409, httpx.CodeConflict)
		categorized := overview()
		if categorized.Uncategorized != 0 || categorized.Total != 1 ||
			categorized.Categories[0].Count != 1 {
			t.Fatalf("incorrect category counts: %+v", categorized)
		}
		type paperView struct {
			VersionID  uint64
			CategoryID *uint64
			Items      []struct{ Title string }
		}
		filtered := func(query string) dto.PageResult[paperView] {
			t.Helper()
			var result dto.PageResult[paperView]
			if err := json.Unmarshal(f.call(t, "GET", papersPath+"?"+query, token, "", 200, httpx.CodeOK), &result); err != nil {
				t.Fatal(err)
			}
			return result
		}
		matched := filtered(fmt.Sprintf("categoryId=%d&keyword=培训", categoryID))
		if matched.Total != 1 || len(matched.Items) != 1 ||
			len(
				matched.Items[0].Items,
			) != 1 || !strings.Contains(matched.Items[0].Items[0].Title, "<p>请选择正确选项</p>") || matched.Items[0].VersionID != paper.VersionID ||
			matched.Items[0].CategoryID == nil ||
			*matched.Items[0].CategoryID != categoryID {
			t.Fatalf("unexpected classified paper: %+v", matched)
		}
		if filtered("categoryId=0").Total != 0 ||
			filtered(fmt.Sprintf("categoryId=%d&keyword=未知", categoryID)).Total != 0 {
			t.Fatal("paper filters ignored")
		}
		f.call(t, "GET", papersPath+"?categoryId=-1", token, "", 400, httpx.CodeInvalidParam)
		foreign := services.NewScope(
			tenant.DB(f.db, tenant.WithOrganization(t.Context(), f.org.ID+100)),
			f.tenantLogin.User.ID,
		)
		if err := services.PaperService.SaveCategory(foreign, 0, "力学"); err != nil {
			t.Fatal(err)
		}
		other, err := services.PaperService.Categories(foreign)
		if err != nil || other.Total != 0 || len(other.Categories) != 1 {
			t.Fatalf("foreign overview: %+v %v", other, err)
		}
		if err := services.PaperService.SetCategories(paperService, []uint64{paper.ID}, other.Categories[0].ID); err == nil {
			t.Fatal("accepted foreign category")
		}
		if err := services.PaperService.SetCategories(foreign, []uint64{paper.ID}, 0); err == nil {
			t.Fatal("updated foreign paper")
		}
		f.call(t, "PUT", movePath, token, `{"categoryId":0}`, 200, httpx.CodeOK)
		f.call(t, "DELETE", categoryPath, token, "", 200, httpx.CodeOK)
		if restored := overview(); restored.Uncategorized != 1 || len(restored.Categories) != 0 {
			t.Fatalf("unexpected after removal: %+v", restored)
		}
	})
	pdfPath := fmt.Sprintf("%s/%d/pdf", papersPath, paper.ID)
	f.call(t, "GET", pdfPath, "", "", 401, httpx.CodeUnauthorized)
	f.call(t, "GET", pdfPath, f.root.AccessToken, "", 403, httpx.CodeForbidden)
	f.call(
		t,
		"GET",
		papersPath+"/invalid/pdf",
		f.tenantLogin.AccessToken,
		"",
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"GET",
		papersPath+"/99999/pdf",
		f.tenantLogin.AccessToken,
		"",
		404,
		httpx.CodeNotFound,
	)
	f.call(
		t,
		"GET",
		pdfPath+"?versionId=",
		f.tenantLogin.AccessToken,
		"",
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"GET",
		fmt.Sprintf("%s?versionId=%d", pdfPath, paper.VersionID+1),
		f.tenantLogin.AccessToken,
		"",
		409,
		httpx.CodeConflict,
	)
	f.call(
		t,
		"GET",
		pdfPath+"?includeAnswers=invalid",
		f.tenantLogin.AccessToken,
		"",
		400,
		httpx.CodeInvalidParam,
	)
	for _, tc := range []struct{ query, filename string }{
		{"", "培训试卷.pdf"},
		{"&includeAnswers=false", "培训试卷.pdf"},
		{"&includeAnswers=true", "培训试卷（含答案）.pdf"},
	} {
		pdfRequest := httptest.NewRequest(
			"GET",
			fmt.Sprintf("%s?versionId=%d%s", pdfPath, paper.VersionID, tc.query),
			nil,
		)
		pdfRequest.Header.Set("Authorization", "Bearer "+f.tenantLogin.AccessToken)
		pdfResponse := httptest.NewRecorder()
		f.router.ServeHTTP(pdfResponse, pdfRequest)
		disposition, dispositionParams, err := mime.ParseMediaType(
			pdfResponse.Header().Get("Content-Disposition"),
		)
		if pdfResponse.Code != 200 ||
			pdfResponse.Header().Get("Content-Type") != "application/pdf" ||
			!bytes.HasPrefix(pdfResponse.Body.Bytes(), []byte("%PDF-")) ||
			err != nil ||
			disposition != "attachment" ||
			dispositionParams["filename"] != tc.filename {
			t.Fatalf(
				"paper PDF: status=%d headers=%v bytes=%d",
				pdfResponse.Code,
				pdfResponse.Header(),
				pdfResponse.Body.Len(),
			)
		}
	}

	f.call(t, "GET", pdfPath, otherTenantLogin.AccessToken, "", 404, httpx.CodeNotFound)
}
