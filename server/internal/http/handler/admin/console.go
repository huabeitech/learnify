package admin

import (
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
)

func Overview(c *gin.Context) error {
	data, err := services.PlatformService.Overview(c.Request.Context())
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}
func Logs(c *gin.Context) error {
	q := params.NewQueryParams(c)
	page, err := q.Page()
	if err != nil {
		return err
	}
	var org uint64
	if err = q.ReadFilters(params.Filter("organizationId", &org, params.PositiveUint64("组织 ID 无效")).IgnoringEmpty()); err != nil {
		return err
	}
	data, err := services.PlatformService.Logs(c.Request.Context(), page, org, q.Get("keyword"))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}
func Member(c *gin.Context) error {
	org, err := organizationIDFromPath(c)
	if err != nil {
		return err
	}
	id, err := httpx.GetPathUUID(c, "userID")
	if err != nil {
		return err
	}
	data, err := services.PlatformService.Member(c.Request.Context(), org, id)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}
func Status(c *gin.Context) error {
	org, err := organizationIDFromPath(c)
	if err != nil {
		return err
	}
	id, err := httpx.GetPathUUID(c, "userID")
	if err != nil {
		return err
	}
	var in dto.UpdateUserStatusRequest
	if err = params.ReadBody(c, &in); err != nil {
		return err
	}
	actor, _ := middleware.CurrentUser(c)
	err = services.PlatformService.SetStatus(c.Request.Context(), org, actor.ID, id, in.Status)
	action := "user:disable"
	if in.Status == 1 {
		action = "user:enable"
	}
	logPlatformAudit(c, action, id, err)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
func Profile(c *gin.Context) error {
	var in dto.UpdateProfileRequest
	if err := params.ReadBody(c, &in); err != nil {
		return err
	}
	actor, _ := middleware.CurrentUser(c)
	err := services.PlatformService.Profile(actor.ID, in.DisplayName, in.Phone)
	logPlatformAudit(c, "profile:update", actor.ID, err)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func OrganizationOptions(c *gin.Context) error {
	items, err := services.PlatformService.OrganizationOptions(c.Request.Context())
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, gin.H{"items": items})
}

func EditMember(c *gin.Context) error {
	org, err := organizationIDFromPath(c)
	if err != nil {
		return err
	}
	id, err := httpx.GetPathUUID(c, "userID")
	if err != nil {
		return err
	}
	var in dto.AdminUpdateUserRequest
	if err = params.ReadBody(c, &in); err != nil {
		return err
	}
	err = services.PlatformService.EditMember(c.Request.Context(), org, id, in)
	logPlatformAudit(c, "user:update", id, err)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
