package admin

import (
	"fmt"
	"log/slog"
	"net/http"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/renders"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
)

func organizationIDFromPath(c *gin.Context) (uint64, error) {
	value, err := httpx.GetPathUint64(c, "id")
	if err != nil || value == 0 {
		return 0, httpx.NewError(httpx.CodeInvalidParam, "资源ID错误")
	}
	return value, nil
}
func logPlatformAudit(c *gin.Context, operation string, target any, err error) {
	orgID, _ := httpx.GetPathUint64(c, "id")
	if id, ok := target.(uint64); ok {
		orgID = id
	}
	auditOrganization(c, orgID, operation, target, err)
}
func auditOrganization(c *gin.Context, orgID uint64, operation string, target any, err error) {
	actor, _ := middleware.CurrentUser(c)
	if e := services.PlatformService.Record(actor, orgID, operation, fmt.Sprint(target), c.ClientIP(), err == nil); e != nil {
		slog.Error("平台日志写入失败", "error", e)
	}
	slog.Info(
		"platform audit",
		"actorId",
		actor.ID,
		"operation",
		operation,
		"targetId",
		target,
		"clientIP",
		c.ClientIP(),
		"success",
		err == nil,
	)
}
func ListOrganizations(c *gin.Context) error {
	query := params.NewQueryParams(c)
	page, err := query.PageWithDefault(20)
	if err != nil {
		return err
	}
	items, total, err := services.PlatformService.Organizations(
		c.Request.Context(),
		page,
		query.Get("keyword"), query.Get("status"),
	)
	if err != nil {
		return err
	}
	result := renders.PlatformOrganizations(items, total)
	if err := services.PlatformService.OrganizationStats(c.Request.Context(), result.Items); err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}
func CreateOrganization(c *gin.Context) error {
	var input dto.PlatformOrganizationRequest
	if err := params.ReadBody(c, &input); err != nil {
		return err
	}
	input.Admin.MustChangePassword = true
	actor, _ := middleware.CurrentUser(c)
	value, mailID, err := services.OrganizationService.Provision(c.Request.Context(), input, actor)
	var id uint64
	if value != nil {
		id = value.ID
	}
	logPlatformAudit(c, "organization:create", id, err)
	if err != nil {
		if e, ok := err.(*httpx.CodeError); ok {
			return e
		}
		return httpx.NewError(httpx.CodeInvalidParam, "创建失败，请检查组织编码、登录账号或邮箱是否重复")
	}
	result := renders.PlatformOrganization(value)
	result.MailRecordID = mailID
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, result)
}
func Organization(c *gin.Context) error {
	valueID, err := organizationIDFromPath(c)
	if err != nil {
		return err
	}
	value, err := services.PlatformService.Organization(c.Request.Context(), valueID)
	if err != nil {
		return err
	}
	items := []dto.PlatformOrganizationResponse{renders.PlatformOrganization(value)}
	if err := services.PlatformService.OrganizationStats(c.Request.Context(), items); err != nil {
		return err
	}
	return httpx.WriteJSON(c, items[0])
}
func UpdateOrganization(c *gin.Context) error {
	valueID, err := organizationIDFromPath(c)
	if err != nil {
		return err
	}
	var input dto.PlatformOrganizationUpdate
	if err := params.ReadBody(c, &input); err != nil {
		return err
	}
	err = services.PlatformService.RenameOrganization(c.Request.Context(), valueID, input.Name)
	logPlatformAudit(c, "organization:update", valueID, err)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
func SetOrganizationStatus(c *gin.Context) error {
	valueID, err := organizationIDFromPath(c)
	if err != nil {
		return err
	}
	var input dto.PlatformOrganizationStatus
	if err := params.ReadBody(c, &input); err != nil || input.Enabled == nil {
		return httpx.NewError(httpx.CodeInvalidParam, "必须指定启停状态")
	}
	err = services.PlatformService.SetOrganizationEnabled(
		c.Request.Context(),
		valueID,
		*input.Enabled,
	)
	action := "organization:disable"
	if *input.Enabled {
		action = "organization:enable"
	}
	logPlatformAudit(c, action, valueID, err)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
func Users(c *gin.Context) error {
	orgID, err := organizationIDFromPath(c)
	if err != nil {
		return err
	}
	users, err := services.PlatformService.Users(c.Request.Context(), orgID)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, users)
}
func ResetPassword(c *gin.Context) error {
	orgID, err := organizationIDFromPath(c)
	if err != nil {
		return err
	}
	userID, err := httpx.GetPathUUID(c, "userID")
	if err != nil {
		return err
	}
	var input dto.ResetPasswordRequest
	if err := params.ReadBody(c, &input); err != nil {
		return err
	}
	err = services.PlatformService.ResetPassword(
		c.Request.Context(),
		orgID,
		userID,
		input.Password,
	)
	logPlatformAudit(c, "user:reset-password", userID, err)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
