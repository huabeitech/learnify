package admin

import (
	"fmt"
	"learnify/server/internal/pkg/enums"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
)

func MailRecords(c *gin.Context) error {
	query := params.NewQueryParams(c)
	page, e := query.Page()
	if e != nil {
		return e
	}
	result, e := services.MailRecords(
		c.Request.Context(),
		dto.MailQuery{
			PageQuery: page,
			Keyword:   query.Get("keyword"),
			Type:      enums.MailType(query.Get("type")),
			Status:    enums.MailStatus(query.Get("status")),
			Start:     query.Get("start"),
			End:       query.Get("end"),
		},
	)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, result)
}
func MailRecord(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "recordID")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "邮件编号错误")
	}
	result, e := services.MailRecord(c.Request.Context(), id)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, result)
}
func ResendMail(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "recordID")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "邮件编号错误")
	}
	record, e := services.MailRecord(c.Request.Context(), id)
	if e != nil {
		return e
	}

	return applyActivationChange(
		c,
		services.ActivationChange{
			RecordID:       id,
			OrganizationID: record.OrganizationID,
			Action:         "resend",
		},
	)
}
func ChangeActivation(action string) func(*gin.Context) error {
	return func(c *gin.Context) error {
		org, e := organizationIDFromPath(c)
		if e != nil {
			return e
		}
		user, e := httpx.GetPathUUID(c, "userID")
		if e != nil {
			return e
		}
		var input struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if action != "resend" {
			if e = params.ReadBody(c, &input); e != nil {
				return e
			}
		}
		return applyActivationChange(
			c,
			services.ActivationChange{
				OrganizationID: org,
				UserID:         user,
				Action:         action,
				Email:          input.Email,
				Password:       input.Password,
			},
		)
	}
}
func applyActivationChange(c *gin.Context, in services.ActivationChange) error {
	actor, _ := middleware.CurrentUser(c)
	id, e := services.ChangeActivation(c.Request.Context(), in, actor)
	target := in.UserID
	if in.RecordID != 0 {
		target = fmt.Sprint("mail#", in.RecordID)
	}
	auditOrganization(c, in.OrganizationID, "activation:"+in.Action, target, e)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, gin.H{"mailRecordId": id})
}
func Activate(confirm bool) func(*gin.Context) error {
	return func(c *gin.Context) error {
		var input struct {
			Token    string `json:"token"`
			Password string `json:"password"`
		}
		if e := params.ReadBody(c, &input); e != nil {
			return e
		}
		c.Header("Cache-Control", "no-store")
		result, e := services.Activate(c.Request.Context(), input.Token, input.Password, confirm)
		if e != nil {
			return e
		}
		return httpx.WriteJSON(c, result)
	}
}
