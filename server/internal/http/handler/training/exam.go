package training

import (
	"errors"
	tr "learnify/server/internal/services/training"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/renders"
)

func Exams(c *gin.Context) error {
	query := params.NewQueryParams(c)
	page, err := query.Page()
	if err != nil {
		return err
	}
	phase := dto.ExamPhase(query.Get("phase"))
	switch phase {
	case "", dto.ExamDraft, dto.ExamScheduled, dto.ExamOpen, dto.ExamClosed, dto.ExamClosing:
	default:
		return httpx.NewError(httpx.CodeInvalidParam, "考试阶段无效")
	}
	var enabled *bool
	if value := query.Get("enabled"); value != "" {
		flag, err := strconv.ParseBool(value)
		if err != nil {
			return httpx.NewError(httpx.CodeInvalidParam, "启用状态无效")
		}
		enabled = &flag
	}
	user, _ := middleware.CurrentUser(c)
	publishedOnly := !constant.HasPermission(user.IsOrgAdmin, user.Permissions, "exam:manage")
	rows, err := tr.TrainingService.Exams(
		trainingScope(c),
		page,
		query.Get("keyword"),
		phase,
		enabled,
		publishedOnly,
	)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, rows)
}

func Exam(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return err
	}
	value, err := tr.TrainingService.Exam(trainingScope(c), id)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, value)
}

func SaveExam(c *gin.Context) error {
	var id string
	var err error
	status := http.StatusCreated
	if c.Param("id") != "" {
		id, err = httpx.GetPathUUID(c, "id")
		if err != nil {
			return err
		}
		status = http.StatusOK
	}
	var in dto.ExamInput
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	id, err = tr.TrainingService.SaveExam(trainingScope(c), id, in)
	if err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "40001" {
			return httpx.NewError(httpx.CodeConflict, "考试配置或来源刚刚更新，请重试")
		}
		return err
	}
	return httpx.WriteHTTPStatusJSON(c, status, id)
}

func SetExamEnabled(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return err
	}
	var in struct {
		Enabled *bool `json:"enabled"`
	}
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	if in.Enabled == nil {
		return httpx.NewError(httpx.CodeInvalidParam, "请填写启用状态")
	}
	if err := tr.TrainingService.SetExamEnabled(trainingScope(c), id, *in.Enabled); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func ExamAudienceCount(c *gin.Context) error {
	var in dto.ExamAudience
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	count, err := tr.TrainingService.ExamAudienceCount(trainingScope(c), in)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, count)
}

func CheckExamRule(c *gin.Context) error {
	var in dto.ExamRuleInput
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	value, err := tr.TrainingService.CheckExamRule(trainingScope(c), in)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, value)
}

func ExamPaperOption(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "paperId")
	if err != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "试卷 ID 无效")
	}
	value, err := tr.TrainingService.ExamPaperOption(trainingScope(c), id)
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	data, err := renders.QuestionView(c.Request.Context(), value)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}

func ExamRoster(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return err
	}
	query := params.NewQueryParams(c)
	page, err := query.Page()
	if err != nil {
		return err
	}
	result, err := tr.TrainingService.ExamRoster(
		trainingScope(c),
		id,
		page,
		query.Get("keyword"),
		query.Get("status"),
	)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func ExamAttempt(c *gin.Context) error {
	id, attemptID, err := examAttemptIDs(c)
	if err != nil {
		return err
	}
	value, err := tr.TrainingService.ExamAttemptDetail(trainingScope(c), id, attemptID)
	if err != nil {
		return err
	}
	data, err := renders.QuestionView(c.Request.Context(), value)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}

func SaveExamReview(c *gin.Context) error {
	id, attemptID, err := examAttemptIDs(c)
	if err != nil {
		return err
	}
	in := dto.ExamReviewInput{Revision: -1}
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err := tr.TrainingService.SaveExamReview(trainingScope(c), id, attemptID, in); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func ExamPeople(c *gin.Context) error {
	query := params.NewQueryParams(c)
	page, err := query.Page()
	if err != nil {
		return err
	}
	result, err := tr.TrainingService.ExamPeople(trainingScope(c), page, query.Get("keyword"))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func FinalPapers(c *gin.Context) error {
	page, err := params.NewQueryParams(c).Page()
	if err != nil {
		return err
	}
	result, err := tr.TrainingService.FinalPapers(trainingScope(c), page)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}
func ExamPaperOptions(c *gin.Context) error {
	query := params.NewQueryParams(c)
	page, err := query.Page()
	if err != nil {
		return err
	}
	result, err := tr.TrainingService.ExamPaperOptions(trainingScope(c), page, query.Get("keyword"))
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	data, err := renders.QuestionView(c.Request.Context(), result)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}

func ManagedExamRecords(c *gin.Context) error {
	q := params.NewQueryParams(c)
	page, err := q.Page()
	if err != nil {
		return err
	}
	user, _ := middleware.CurrentUser(c)
	f := dto.ExamRecordFilter{Source: c.Query("source"),
		Learner:         q.Get("learner"),
		Title:           q.Get("title"),
		Status:          enums.ExamAttemptStatus(q.Get("status")),
		ShowIntegrity:   constant.HasPermission(user.IsOrgAdmin, user.Permissions, "exam:results"),
		TraceCode:       q.Get("traceCode"),
		IntegrityStatus: q.Get("integrityStatus"),
		SubmitType:      q.Get("submitType"),
	}
	if !f.ShowIntegrity && (f.TraceCode != "" || f.IntegrityStatus != "") {
		return httpx.NewError(httpx.CodeForbidden, "需要查看考试成绩权限")
	}
	switch f.IntegrityStatus {
	case "", "pending", "follow_up", "completed":
	default:
		return httpx.NewError(httpx.CodeInvalidParam, "无效复核状态")
	}
	switch f.SubmitType {
	case "", "manual", "timeout", "forced":
	default:
		return httpx.NewError(httpx.CodeInvalidParam, "无效交卷方式")
	}
	switch f.Status {
	case "", enums.ExamAttemptStatusInProgress, enums.ExamAttemptStatusSubmitted:
	default:
		return httpx.NewError(httpx.CodeInvalidParam, "作答状态无效")
	}
	timestamp := func(raw string) (time.Time, error) {
		v, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return v, httpx.NewError(httpx.CodeInvalidParam, "开考日期范围无效")
		}
		return v, nil
	}
	readBoolean := func(raw string) (*bool, error) {
		if raw != "true" && raw != "false" {
			return nil, httpx.NewError(httpx.CodeInvalidParam, "筛选条件无效")
		}
		value := raw == "true"
		return &value, nil
	}
	err = q.ReadFilters(
		params.Filter("pendingReview", &f.PendingReview, readBoolean),
		params.Filter("from", &f.From, timestamp),
		params.Filter("until", &f.Until, timestamp),
		params.Filter("passed", &f.Passed, readBoolean),
	)
	if err != nil {
		return err
	}
	if !f.From.IsZero() && !f.Until.IsZero() && !f.From.Before(f.Until) {
		return httpx.NewError(httpx.CodeInvalidParam, "开考日期范围无效")
	}
	result, err := tr.TrainingService.ManagedExamRecords(trainingScope(c), page, f)
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	return httpx.WriteJSON(c, result)
}
