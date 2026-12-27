package admin

import (
	"strconv"
	"strings"

	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/renders"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
)

func ListUsers(c *gin.Context) error {
	query := params.NewQueryParams(c)
	page, err := query.Page()
	if err != nil {
		return err
	}
	input := dto.PlatformUserQuery{
		PageQuery: page,
		Keyword:   strings.TrimSpace(query.Get("keyword")),
	}
	if err := query.ReadFilters(
		params.Filter("userType", &input.UserType, parseUserType).IgnoringEmpty(),
		params.Filter("userId", &input.UserID, httpx.ParseUUID).IgnoringEmpty(),
		params.Filter("organizationId", &input.OrganizationID, params.PositiveUint64("组织ID错误")).IgnoringEmpty(),
		params.Filter("status", &input.Status, parseUserStatus).IgnoringEmpty(),
	); err != nil {
		return err
	}
	items, total, err := services.PlatformService.ListUsers(c.Request.Context(), input)
	if err != nil {
		return err
	}
	result, err := renders.PlatformUsers(c.Request.Context(), items, total)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func parseUserType(raw string) (enums.UserType, error) {
	kind := enums.UserType(raw)
	if kind != enums.UserTypeAdmin && kind != enums.UserTypeUser {
		return "", httpx.NewError(httpx.CodeInvalidParam, "用户类型错误")
	}
	return kind, nil
}

func parseUserStatus(raw string) (constant.UserStatus, error) {
	value, err := strconv.ParseInt(raw, 10, 16)
	status := constant.UserStatus(value)
	if err != nil ||
		(status != constant.UserStatusEnabled && status != constant.UserStatusDisabled && status != constant.UserStatusPendingActivation) {
		return 0, httpx.NewError(httpx.CodeInvalidParam, "用户状态错误")
	}
	return status, nil
}
