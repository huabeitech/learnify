package integration

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"

	serverhttp "learnify/server/internal/http"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/services"
)

// Run with LEARNIFY_BROWSER_TEST=1 and a local Next.js server.
func TestBrowserTraining(t *testing.T) {
	if os.Getenv("LEARNIFY_BROWSER_TEST") != "1" {
		t.Skip("browser test requires a running web client")
	}

	f := newTrainingFixture(t)
	s := f.svc
	conn, err := f.db.DB()
	if err != nil {
		t.Fatal(err)
	}
	// All browser requests must share the same in-memory SQLite database.
	conn.SetMaxOpenConns(1)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	qs, err := services.QuestionService.List(s, "", 0)
	check(err)
	if len(qs) != 1 {
		t.Fatalf("expected one question, got %d", len(qs))
	}
	q := qs[0]
	_, err = services.PracticeService.Save(s,
		0,
		dto.PracticeInput{
			Title:       "入职练习",
			QuestionIDs: []string{q.ID},
			Audience:    dto.Audience{All: true},
			Publish:     true,
		},
	)
	check(err)
	f.input.Publish = true
	_, err = services.ExamService.Save(s, "", f.input)
	check(err)
	check(
		services.PaperService.Save(s,
			dto.Material{
				NamedItem: dto.NamedItem{Name: "结业试卷"},
				Items:     []dto.MaterialItem{{QuestionID: q.ID, Points: 100}},
			},
		),
	)
	papers, err := services.CourseService.FinalPapers(s, dto.PageQuery{Page: 1, PageSize: 10})
	check(err)
	if len(papers.Items) != 1 {
		t.Fatalf("expected one paper, got %d", len(papers.Items))
	}
	paper := papers.Items[0]
	draft, err := services.CourseService.SaveDraft(s,
		0,
		dto.CourseDraftInput{
			Title:   "入职培训",
			Summary: "安全培训",
			FinalExamConfig: &dto.FinalExamConfig{
				PaperID:         paper.ID,
				PaperVersionID:  paper.VersionID,
				PassScore:       80,
				DurationSeconds: 1800,
			},
			Lessons: []dto.CourseLessonInput{
				{Kind: enums.LessonKindText, Title: "第一章", Content: "入职培训正文"},
			},
		},
		nil,
		nil,
	)
	check(err)
	check(services.CourseService.Publish(s, draft.CourseID, draft.UpdatedAt))
	_, err = services.CourseService.Assign(s,
		0,
		dto.AssignmentInput{
			AssignmentFields: dto.AssignmentFields{Title: "全员培训"},
			CourseID:         draft.CourseID,
			Audience:         dto.ExamAudience{Audience: dto.Audience{All: true}},
		},
	)
	check(err)

	server := httptest.NewServer(serverhttp.NewRouter())
	defer server.Close()
	cmd := exec.CommandContext(
		t.Context(),
		"pnpm",
		"exec",
		"playwright",
		"test",
		"training.spec.ts",
	)
	cmd.Dir = "../../../../web"
	cmd.Env = append(os.Environ(), "LEARNIFY_TEST_API="+server.URL)
	output, err := cmd.CombinedOutput()
	t.Log(string(output))
	check(err)
}
