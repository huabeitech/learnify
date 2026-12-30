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
		result, err := services.BillingService.Plans(ctx, dto.PlanQuery{
			PageQuery: page,
			Keyword:   q.Get("keyword"),
			Status:    q.Get("status"),
			Options:   q.Get("options") == "true",
		})
		if err != nil {
			return err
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

func Inquire(c *gin.Context) error {
	var in dto.ServiceInquiry
	if e := params.ReadBody(c, &in); e != nil {
		return e
	}
	user, _ := middleware.CurrentUser(c)
	if e := services.BillingService.Inquire(c.Request.Context(), user, in); e != nil {
		return e
	}
	return httpx.WriteJSON(c, nil)
}

func ResolveRequest(c *gin.Context) error {
	id, e := organizationIDFromPath(c)
	if e != nil {
		return e
	}
	var in dto.ServiceDecision
	if e = params.ReadBody(c, &in); e != nil {
		return e
	}
	user, _ := middleware.CurrentUser(c)
	e = services.BillingService.Resolve(c.Request.Context(), id, user.Username, in)
	logPlatformAudit(c, "service:resolve", id, e)
	if e != nil {
		return e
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
	input := dto.TokenStatsQuery{
		PageQuery: page,
		Keyword:   q.Get("keyword"),
		Feature:   q.Get("feature"),
	}
	if err := q.ReadFilters(
		params.Filter("organizationId", &input.OrganizationID, params.PositiveUint64("组织ID错误")).IgnoringEmpty(),
	); err != nil {
		return err
	}
	out, err := services.BillingService.TokenStats(c.Request.Context(), input)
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
	if c.Request.Method == http.MethodGet {
		page, err := params.NewQueryParams(c).PageWithDefault(dto.DefaultPageSize)
		if err != nil {
			return err
		}
		out, err := services.BillingService.PendingUsage(c.Request.Context(), id, page)
		if err != nil {
			return err
		}
		return httpx.WriteJSON(c, out)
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

func Rates(c *gin.Context) error {
	if c.Request.Method == http.MethodGet {
		q := params.NewQueryParams(c)
		page, err := q.PageWithDefault(dto.DefaultPageSize)
		if err != nil {
			return err
		}
		rows, err := services.BillingService.Rates(c.Request.Context(), page, q.Get("keyword"))
		if err != nil {
			return err
		}
		return httpx.WriteJSON(c, rows)
	}
	var in dto.ModelRateRequest
	if err := params.ReadBody(c, &in); err != nil {
		return err
	}
	err := services.BillingService.SaveRate(c.Request.Context(), in)
	logPlatformAudit(c, "rate:save", in.Model, err)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
func Entries(c *gin.Context) error {
	page, err := params.NewQueryParams(c).PageWithDefault(dto.DefaultPageSize)
	if err != nil {
		return err
	}
	var id uint64
	platform := c.Param("id") != ""
	if platform {
		id, err = organizationIDFromPath(c)
		if err != nil {
			return err
		}
	} else {
		user, _ := middleware.CurrentUser(c)
		id = *user.OrganizationID
	}
	out, err := services.BillingService.Entries(c.Request.Context(), id, page, platform)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, out)
}

func ServiceRequests(c *gin.Context) error {
	q := params.NewQueryParams(c)
	page, err := q.PageWithDefault(dto.DefaultPageSize)
	if err != nil {
		return err
	}
	result, err := services.BillingService.Requests(c.Request.Context(), dto.ServiceRequestQuery{
		PageQuery: page, Keyword: q.Get("keyword"), Kind: q.Get("kind"), Status: q.Get("status"), Start: q.Get("start"), End: q.Get("end"),
	})
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}
