package admin

import (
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
	actor, _ := middleware.CurrentUser(c)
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
		query.Get("keyword"),
	)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, renders.PlatformOrganizations(items, total))
}
func CreateOrganization(c *gin.Context) error {
	var input dto.PlatformOrganizationRequest
	if err := params.ReadBody(c, &input); err != nil {
		return err
	}
	value, err := services.OrganizationService.Create(
		c.Request.Context(),
		input.Code,
		input.Name,
		input.Admin,
	)
	logPlatformAudit(c, "organization:create", 0, err)
	if err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "创建失败，请检查租户编码、账号、邮箱是否重复及密码是否至少8位且包含字母数字")
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, renders.PlatformOrganization(value))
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
	return httpx.WriteJSON(c, renders.PlatformOrganization(value))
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
	logPlatformAudit(c, "organization:status", valueID, err)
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
