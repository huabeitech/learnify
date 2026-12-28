package training

import (
	"learnify/server/internal/services"
	"net/http"
	"strings"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"

	"github.com/gin-gonic/gin"
)

func CourseAssignments(c *gin.Context) error {
	q := params.NewQueryParams(c)
	page, err := q.Page()
	if err != nil {
		return err
	}
	result, err := services.CourseService.Assignments(
		trainingScope(c),
		page,
		strings.TrimSpace(q.Get("keyword")),
		q.Get("status"),
	)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func AssignmentMembers(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil {
		return err
	}
	q := params.NewQueryParams(c)
	page, err := q.Page()
	if err != nil {
		return err
	}
	result, err := services.CourseService.AssignmentMembers(trainingScope(c),
		id, page, strings.TrimSpace(q.Get("keyword")), strings.TrimSpace(q.Get("department")),
		q.Get("state"), q.Get("timing"),
	)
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
	return httpx.WriteJSON(c, result)
}

func PreviewAssignment(c *gin.Context) error {
	var in dto.AssignmentInput
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	var id uint64
	q := params.NewQueryParams(c)
	if err := q.ReadFilters(params.Filter("id", &id, params.PositiveUint64("任务无效"))); err != nil {
		return err
	}
	result, err := services.CourseService.PreviewAssignment(trainingScope(c), id, in)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func AssignCourse(c *gin.Context) error {
	var id uint64
	if c.Param("id") != "" {
		var err error
		id, err = httpx.GetPathUint64(c, "id")
		if err != nil || id == 0 {
			return httpx.NewError(httpx.CodeInvalidParam, "任务无效")
		}
	}
	var in dto.AssignmentInput
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	result, err := services.CourseService.Assign(trainingScope(c), id, in)
	if err != nil {
		return err
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, result)
}

func UpdateAssignment(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil {
		return err
	}
	var in dto.AssignmentFields
	if err = params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err = services.CourseService.UpdateAssignment(trainingScope(c), id, in); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func RevokeAssignment(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil {
		return err
	}
	if err = services.CourseService.RevokeAssignment(trainingScope(c), id); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func RemoveAssignmentMember(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil {
		return err
	}
	member, err := httpx.GetPathUint64(c, "member")
	if err != nil {
		return err
	}
	if err = services.CourseService.RemoveAssignmentMember(trainingScope(c), id, member); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
