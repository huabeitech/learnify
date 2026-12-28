package services

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var BillingService = &billingService{}

type billingService struct{}

// 不传页码时供套餐选择器使用，保留全部套餐和原有顺序。
func (*billingService) Plans(
	ctx context.Context,
	query dto.PlanQuery,
) (dto.PageResult[dto.Plan], error) {
	var result dto.PageResult[dto.Plan]
	db := sqls.DB().WithContext(ctx).Model(&model.Plan{})
	if query.Page > 0 {
		// 名称和启用状态存储在 JSONB 中，需使用 PostgreSQL 的字段提取表达式。
		if kw := strings.TrimSpace(query.Keyword); kw != "" {
			db = db.Where("(code ILIKE ? OR policy->>'name' ILIKE ?)", "%"+kw+"%", "%"+kw+"%")
		}
		if query.Status != "" {
			db = db.Where("policy->>'enabled' = ?", query.Status)
		}
		if err := db.Count(&result.Total).Error; err != nil {
			return result, err
		}
		db = db.Offset(query.Offset()).Limit(query.PageSize)
	}
	var rows []model.Plan
	if err := db.Order("id").Find(&rows).Error; err != nil {
		return result, err
	}
	result.Items = make([]dto.Plan, 0, len(rows))
	for _, row := range rows {
		plan := dto.Plan{ID: row.ID, Version: row.Version}
		if err := json.Unmarshal([]byte(row.Policy), &plan.Policy); err != nil {
			return result, err
		}
		result.Items = append(result.Items, plan)
	}
	if query.Page == 0 {
		result.Total = int64(len(rows))
	}
	return result, nil
}

func (*billingService) SavePlan(ctx context.Context, in dto.Plan) error {
	if in.Features == nil {
		in.Features = []string{}
	}
	if err := in.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(in.Code) == "" {
		return invalid("请输入套餐编码")
	}
	plan := repositories.Use(sqls.DB().WithContext(ctx)).Plan
	row := model.Plan{Code: in.Code, Policy: entitlement.JSON(in.Policy), Version: in.Version + 1}
	if in.ID == 0 {
		return plan.Create(&row)
	}
	res, err := plan.Where(plan.ID.Eq(in.ID), plan.Code.Eq(in.Code), plan.Version.Eq(in.Version)).
		Updates(row)
	if err != nil {
		return err
	}
	if res.RowsAffected != 1 {
		return invalid("套餐已变更，请刷新")
	}
	return nil
}

func (*billingService) Update(
	ctx context.Context,
	id uint64,
	actor string,
	in dto.UpdateBillingRequest,
) error {
	return sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		current, ver, err := entitlement.Load(tx, id, true)
		if err != nil {
			return err
		}
		if ver == 0 {
			return gorm.ErrRecordNotFound
		}
		if ver != in.Version {
			return invalid("权益已更新，请刷新后重试")
		}
		q := repositories.Use(tx)
		next := current
		if in.Gift != 0 {
			if err = grantTokens(q, id, in); err != nil {
				return err
			}
		} else {
			next, err = updatedEntitlement(tx, current, in.Service)
			if err != nil {
				return err
			}
		}
		policy := q.OrganizationEntitlement
		if _, err = policy.Where(policy.OrganizationID.Eq(id)).UpdateSimple(
			policy.Policy.Value(entitlement.JSON(next)),
			policy.Version.Value(ver+1),
		); err != nil {
			return err
		}
		return q.EntitlementChange.Create(&model.EntitlementChange{
			OrganizationID: id, Actor: actor,
			Detail: entitlement.JSON(
				map[string]any{
					"before": current,
					"after":  next,
					"gift":   in.Gift,
					"reason": in.Reason,
				},
			),
		})
	})
}

func grantTokens(q *repositories.Query, id uint64, in dto.UpdateBillingRequest) error {
	if in.Gift < 0 || in.Gift > 1e15 || uuid.Validate(in.Request) != nil ||
		strings.TrimSpace(in.Reason) == "" {
		return invalid("请检查追加数量及原因")
	}
	grant := model.TokenGrant{OrganizationID: id, Key: "gift:" + in.Request, Amount: in.Gift}
	if in.Until != "" {
		end := entitlement.Date(in.Until).AddDate(0, 0, 1).UTC()
		if !end.After(time.Now()) {
			return invalid("有效期不正确")
		}
		grant.End = &end
	}
	return q.TokenGrant.Create(&grant)
}

func updatedEntitlement(tx *gorm.DB, current, p entitlement.Service) (entitlement.Service, error) {
	if p.Features == nil {
		p.Features = []string{}
	}
	if err := p.Validate(); err != nil {
		return p, err
	}
	if p.Start == "" || entitlement.Date(p.Start).IsZero() ||
		p.End != "" &&
			(p.End < p.Start || entitlement.Date(p.End).IsZero()) || p.Trial && p.End == "" {
		return p, invalid("请检查服务起止日期")
	}
	p.Anchor = current.Anchor
	p.Snapshot = current.Snapshot
	if p.PlanID != current.PlanID {
		p.Snapshot = nil
		if p.PlanID != 0 {
			base, err := entitlement.Template(tx, p.PlanID)
			if err != nil {
				return p, err
			}
			p.Snapshot = &base
		}
	}
	if current.Trial && !p.Trial || current.Mode != p.Mode || current.Anchor == "1970-01-01" {
		p.Anchor = max(p.Start, entitlement.Today())
	}
	return p, nil
}

func (*billingService) Summary(
	ctx context.Context,
	id uint64,
	includeLogs bool,
) (dto.BillingSummary, error) {
	var out dto.BillingSummary
	err := sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, v, err := entitlement.Load(tx, id, true)
		if err != nil {
			return err
		}
		if v == 0 {
			return gorm.ErrRecordNotFound
		}
		out.Service, out.Version, out.Active = p, v, p.Active()
		q := repositories.Use(tx)
		u := q.User
		out.Members, err = u.Where(u.OrganizationID.Eq(id), u.UserType.Eq(string(enums.UserTypeUser))).
			Count()
		if err != nil {
			return err
		}
		a := q.Attachment
		var size struct{ Bytes *int64 }
		if err = a.Where(a.OrganizationID.Eq(id)).Select(a.Size.Sum().As("bytes")).Scan(&size); err != nil {
			return err
		}
		if size.Bytes != nil {
			out.Bytes = *size.Bytes
		}
		grants, err := entitlement.Grants(tx, id, p)
		if err != nil {
			return err
		}
		for _, g := range grants {
			out.Used += g.Used
			out.Held += g.Held
			out.Available += max(0, g.Amount-g.Used-g.Held)
		}
		if p.Mode == "monthly" {
			_, out.Next = entitlement.Period(
				p,
				time.Now().In(entitlement.Date(entitlement.Today()).Location()),
			)
		}
		usage := q.TokenUsage
		out.Usage = []dto.TokenUsage{}
		err = usage.Where(usage.OrganizationID.Eq(id)).
			Select(usage.ID, usage.TaskID, usage.Feature, usage.Actor, usage.Model,
				usage.Input, usage.Output, usage.Settled, usage.CreatedAt).
			Order(usage.ID.Desc()).Limit(50).Scan(&out.Usage)
		if err != nil {
			return err
		}
		if includeLogs {
			log := q.EntitlementChange
			out.Logs = []dto.BillingLog{}
			return log.Where(log.OrganizationID.Eq(id)).
				Select(log.Actor, log.Detail, log.CreatedAt).
				Order(log.ID.Desc()).Limit(30).Scan(&out.Logs)
		}
		return nil
	})
	return out, err
}

func (*billingService) TokenStats(
	ctx context.Context,
	query dto.TokenStatsQuery,
) (dto.PageResult[dto.TokenStats], error) {
	var out dto.PageResult[dto.TokenStats]
	// 在同一聚合子查询上计数和分页，使用 FILTER 只统计未结算的调用。
	db := sqls.DB().WithContext(ctx)
	grouped := db.Table("token_usage AS u").
		Joins("JOIN organization o ON o.id=u.organization_id").
		Where("u.created_at >= now()-interval '30 days'")
	if kw := strings.TrimSpace(query.Keyword); kw != "" {
		grouped = grouped.Where("(o.name ILIKE ? OR o.code ILIKE ?)", "%"+kw+"%", "%"+kw+"%")
	}
	if f := query.Feature; f != "" {
		grouped = grouped.Where("u.feature=?", f)
	}
	grouped = grouped.Select(`o.id, o.name, u.feature, count(*) AS calls,
			sum(input) AS input, sum(output) AS output,
			count(*) FILTER (WHERE NOT settled) AS pending`).
		Group("o.id,u.feature")

	result := db.Table("(?) AS usage", grouped)
	if err := result.Count(&out.Total).Error; err != nil {
		return out, err
	}
	out.Items = []dto.TokenStats{}
	err := result.Order("input+output DESC,id,feature").
		Offset(query.Offset()).
		Limit(query.PageSize).
		Find(&out.Items).
		Error
	return out, err
}

// 对账与在线结算使用同一把组织锁，只允许处理超过一小时的未结算预占。
func (*billingService) Reconcile(
	ctx context.Context,
	id uint64,
	actor string,
	in dto.ReconcileTokensRequest,
) error {
	return sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, _, err := entitlement.Load(tx, id, true); err != nil {
			return err
		}
		q := repositories.Use(tx)
		usage := q.TokenUsage
		row, err := usage.Where(
			usage.OrganizationID.Eq(id),
			usage.ID.Eq(in.ID),
			usage.Settled.Is(false),
			usage.CreatedAt.Lt(time.Now().Add(-time.Hour)),
		).Take()
		if err != nil {
			return err
		}
		if err = entitlement.Settle(tx, id, row.Reservation, in.Input, in.Output); err != nil {
			return err
		}
		return q.EntitlementChange.Create(&model.EntitlementChange{
			OrganizationID: id,
			Actor:          actor,
			Detail: entitlement.JSON(map[string]any{
				"reconcile": in.ID, "reason": in.Reason, "tokens": in.Input + in.Output,
			}),
		})
	})
}
