package admin

import (
	"net/http"
	"strings"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
)

func Plans(c *gin.Context) error {
	ctx := c.Request.Context()
	if c.Request.Method == http.MethodGet {
		q := params.NewQueryParams(c)
		page, err := q.PageWithDefault(dto.DefaultPageSize)
		if err != nil {
			return err
		}
		var query dto.PlanQuery
		if c.Query("page") != "" {
			query = dto.PlanQuery{
				PageQuery: page,
				Keyword:   q.Get("keyword"),
				Status:    q.Get("status"),
			}
		}
		result, err := services.BillingService.Plans(ctx, query)
		if err != nil {
			return err
		}
		if query.Page == 0 {
			return httpx.WriteJSON(c, result.Items)
		}
		return httpx.WriteJSON(c, result)
	}
	var in dto.Plan
	if err := params.ReadBody(c, &in); err != nil {
		return err
	}
	if err := services.BillingService.SavePlan(ctx, in); err != nil {
		return err
	}
	logPlatformAudit(c, "plan:save", in.Code, nil)
	return httpx.WriteJSON(c, nil)
}

func Billing(c *gin.Context) error {
	id, err := organizationIDFromPath(c)
	if err != nil {
		return err
	}
	if c.Request.Method == http.MethodGet {
		return billingSummary(c, id, true)
	}
	var in dto.UpdateBillingRequest
	if err = params.ReadBody(c, &in); err != nil {
		return err
	}
	actor, _ := middleware.CurrentUser(c)
	err = services.BillingService.Update(c.Request.Context(), id, actor.Username, in)
	logPlatformAudit(c, "entitlement:update", id, err)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func Mine(c *gin.Context) error {
	user, _ := middleware.CurrentUser(c)
	return billingSummary(c, *user.OrganizationID, false)
}

func billingSummary(c *gin.Context, id uint64, includeLogs bool) error {
	out, err := services.BillingService.Summary(c.Request.Context(), id, includeLogs)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, out)
}

func TokenStats(c *gin.Context) error {
	q := params.NewQueryParams(c)
	page, err := q.PageWithDefault(dto.DefaultPageSize)
	if err != nil {
		return err
	}
	out, err := services.BillingService.TokenStats(c.Request.Context(), dto.TokenStatsQuery{
		PageQuery: page,
		Keyword:   q.Get("keyword"),
		Feature:   q.Get("feature"),
	})
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, out)
}

func Reconcile(c *gin.Context) error {
	id, err := organizationIDFromPath(c)
	if err != nil {
		return err
	}
	var in dto.ReconcileTokensRequest
	if err = params.ReadBody(c, &in); err != nil {
		return err
	}
	if in.ID == 0 || in.Input < 0 || in.Output < 0 || in.Input > 1<<30 || in.Output > 1<<30 ||
		strings.TrimSpace(in.Reason) == "" {
		return httpx.NewError(httpx.CodeInvalidParam, "请填写核对原因及实际用量")
	}
	actor, _ := middleware.CurrentUser(c)
	err = services.BillingService.Reconcile(c.Request.Context(), id, actor.Username, in)
	logPlatformAudit(c, "token:reconcile", id, err)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
