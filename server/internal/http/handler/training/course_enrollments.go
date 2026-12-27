package training

import (
	tr "learnify/server/internal/services/training"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
)

func CourseEnrollments(c *gin.Context) error {
	q := params.NewQueryParams(c)
	page, err := q.Page()
	if err != nil {
		return err
	}
	filter := dto.CourseEnrollmentFilter{
		State:      q.Get("state"),
		Learner:    strings.TrimSpace(q.Get("learner")),
		Title:      strings.TrimSpace(q.Get("title")),
		Department: strings.TrimSpace(q.Get("department")),
	}
	timestamp := func(raw string) (time.Time, error) {
		value, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return value, httpx.NewError(httpx.CodeInvalidParam, "日期范围无效")
		}
		return value, nil
	}
	if err := q.ReadFilters(params.Filter("completedFrom", &filter.CompletedFrom, timestamp), params.Filter("completedUntil", &filter.CompletedUntil, timestamp), params.Filter("from", &filter.From, timestamp), params.Filter("until", &filter.Until, timestamp)); err != nil {
		return err
	}
	if !filter.From.IsZero() && !filter.Until.IsZero() && !filter.From.Before(filter.Until) {
		return httpx.NewError(httpx.CodeInvalidParam, "报名日期范围无效")
	}
	if !filter.CompletedFrom.IsZero() && !filter.CompletedUntil.IsZero() &&
		!filter.CompletedFrom.Before(filter.CompletedUntil) {
		return httpx.NewError(httpx.CodeInvalidParam, "完成日期范围无效")
	}
	result, err := tr.TrainingService.CourseEnrollments(trainingScope(c), page, filter)
	if err != nil {
		return err
	}
	if !courseScoresVisible(c) {
		for i := range result.Items {
			if x := result.Items[i].FinalExam; x != nil {
				x.Score = nil
			}
		}
	}
	c.Header("Cache-Control", "private, no-store")
	return httpx.WriteJSON(c, result)
}

func courseScoresVisible(c *gin.Context) bool {
	user, _ := middleware.CurrentUser(c)
	return constant.HasPermission(user.IsOrgAdmin, user.Permissions, "exam:results") ||
		constant.HasPermission(user.IsOrgAdmin, user.Permissions, "exam:grade")
}
