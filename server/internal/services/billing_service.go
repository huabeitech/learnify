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
	"gorm.io/gorm/clause"
)

var BillingService = &billingService{}

type billingService struct{}

func (*billingService) Plans(
	ctx context.Context,
	query dto.PlanQuery,
) (dto.PageResult[dto.Plan], error) {
	var result dto.PageResult[dto.Plan]
	db := sqls.DB().WithContext(ctx).Model(&model.Plan{})
	// 名称和启用状态存储在 JSONB 中，需使用 PostgreSQL 的字段提取表达式。
	if kw := strings.TrimSpace(query.Keyword); kw != "" {
		db = db.Where("(code ILIKE ? OR policy->>'name' ILIKE ?)", "%"+kw+"%", "%"+kw+"%")
	}
	if query.Status != "" {
		db = db.Where("policy->>'enabled' = ?", query.Status)
	}
	if !query.Options {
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
		plan.Start = entitlement.Today()
		plan.End = plan.Policy.Service(plan.ID, plan.Start).End
		result.Items = append(result.Items, plan)
	}
	if query.Options {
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
	if in.Code == "free" && (!in.Enabled || in.Edition != enums.PlanEditionFree) {
		return invalid("免费版用于到期降级，须保持启用且版本不变")
	}
	if in.Code == "trial" && in.Edition != enums.PlanEditionTrial {
		return invalid("试用套餐不可更改版本")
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
		if ver != in.Version {
			return invalid("权益已更新，请刷新后重试")
		}
		next := current
		if in.Gift != 0 {
			if in.Gift < -1e15 || in.Gift > 1e15 || uuid.Validate(in.Request) != nil ||
				strings.TrimSpace(in.Reason) == "" {
				return invalid("请检查积分数量及调整原因")
			}
			var end *time.Time
			if in.Purchased {
				if current.Edition == enums.PlanEditionFree ||
					current.Edition == enums.PlanEditionTrial ||
					current.Mode == enums.CreditModeUnlimited {
					return invalid("当前套餐不支持增购积分")
				}
				if in.Gift < 0 {
					return invalid("增购积分须大于零")
				}
				expiry := time.Now().
					In(entitlement.Date(entitlement.Today()).Location()).
					AddDate(1, 0, 0).
					UTC()
				end = &expiry
			} else if in.Until != "" {
				expiry := entitlement.Date(in.Until).AddDate(0, 0, 1).UTC()
				if !expiry.After(time.Now()) {
					return invalid("有效期不正确")
				}
				end = &expiry
			}
			key := in.Request
			if in.Purchased {
				key = "paid:" + key
			}
			if err = entitlement.Adjust(tx, id, current, in.Gift, key, actor, in.Reason, end); err != nil {
				return err
			}
		} else {
			next, err = updatedEntitlement(tx, current, in.Service)
			if err != nil {
				return err
			}
			if current.Edition == enums.PlanEditionFree && next.Edition != enums.PlanEditionFree {
				if err = closeTrial(tx, id, actor, next); err != nil {
					return err
				}
			}
			if _, err = entitlement.SyncGrants(tx, id, next); err != nil {
				return err
			}
		}
		if err = entitlement.SaveService(tx, id, ver, current, next, actor, in.Reason, in.Gift); err != nil {
			return err
		}
		// 预约开通在生效前变更时，撤回旧通知，按最新套餐和生效日重新排队。
		rescheduled := current.Edition == enums.PlanEditionPro &&
			current.Start > entitlement.Today() &&
			in.Gift == 0
		if rescheduled {
			m := repositories.Use(tx).MailRecord
			if _, err = m.Where(m.OrganizationID.Eq(id), m.Type.Eq(string(enums.MailTypeProActivated)),
				m.Status.Eq(string(enums.MailStatusPending)), m.NextAttemptAt.Gte(entitlement.Date(current.Start))).
				UpdateSimple(m.Status.Value(string(enums.MailStatusCancelled))); err != nil {
				return err
			}
		}
		if (current.Edition != enums.PlanEditionPro || rescheduled) &&
			next.Edition == enums.PlanEditionPro {
			return queueProActivation(tx, id, ver+1, actor, next)
		}
		return nil
	})
}

func updatedEntitlement(tx *gorm.DB, current, p entitlement.Service) (entitlement.Service, error) {
	p.Snapshot = current.Snapshot
	if p.PlanID != current.PlanID {
		p.Snapshot = nil
		if p.PlanID != 0 {
			base, err := entitlement.FromPlan(tx, p.PlanID, entitlement.Today())
			if err != nil {
				return p, err
			}
			p.Snapshot = base.Snapshot
			if p.Start == "" {
				p.Start = base.Start
			}
			if p.End == "" && base.End != "" {
				p.End = base.End
			}
		}
	}
	if base := p.Snapshot; base != nil && p.PlanID != current.PlanID {
		p.Code, p.Name, p.Edition, p.Months, p.Price = base.Code, base.Name, base.Edition, base.Months, base.Price
	}
	if (p.Edition == enums.PlanEditionPro || p.Edition == enums.PlanEditionTrial) && p.End == "" ||
		p.Edition == enums.PlanEditionFree && p.End != "" {
		return p, invalid("请核对套餐服务期限和试用状态")
	}
	if p.Features == nil {
		p.Features = []string{}
	}
	if err := p.Validate(); err != nil {
		return p, err
	}
	if p.Start == "" || entitlement.Date(p.Start).IsZero() ||
		p.End != "" &&
			(p.End < p.Start || entitlement.Date(p.End).IsZero()) {
		return p, invalid("请检查服务起止日期")
	}
	p.Anchor = current.Anchor
	if (current.Edition == enums.PlanEditionTrial) != (p.Edition == enums.PlanEditionTrial) ||
		current.Mode != p.Mode {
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
		out.Service, out.Version, out.Active = p, v, p.Active()
		if p.End != "" && p.End < entitlement.Today() && p.Active() {
			out.GraceEnd = p.GraceEnd()
		}
		q := repositories.Use(tx)
		out.Members, err = entitlement.EnabledMembers(tx, id)
		if err != nil {
			return err
		}
		if err = serviceRequests(tx, id, &out, includeLogs); err != nil {
			return err
		}
		out.Bytes, err = entitlement.StorageBytes(tx, id)
		if err != nil {
			return err
		}
		grants, err := entitlement.SyncGrants(tx, id, p)
		if err != nil {
			return err
		}
		out.Held = grants.Held
		for _, g := range grants.Active {
			out.Used += g.Used
			available := entitlement.Available(g)
			out.Available += available
			source := "套餐"
			if strings.HasPrefix(g.Key, "gift:paid:") {
				source = "增购"
			} else if strings.HasPrefix(g.Key, "gift:") {
				source = "赠送"
			}
			out.Batches = append(
				out.Batches,
				dto.CreditBatch{Source: source, Available: available, End: g.End},
			)
		}
		if p.Mode == enums.CreditModeMonthly && out.GraceEnd == "" {
			_, out.Next = entitlement.Period(
				p,
				time.Now().In(entitlement.Date(entitlement.Today()).Location()),
			)
		}
		usage := q.TokenUsage
		out.Usage = []dto.TokenUsage{}
		if !includeLogs {
			// 组织按任务汇总，不公开模型、原始用量及内部费率。
			tasks := tx.Model(&model.TokenUsage{}).
				Where("organization_id=?", id).
				Select("max(id) AS id,sum(credit_units) AS credit_units,min(case when settled then 1 else 0 end) AS settled").
				Group("task_id,feature")
			err = tx.Table("token_usage AS u").
				Joins("JOIN (?) AS t ON u.id=t.id", tasks).
				Select("u.id,u.task_id,u.feature,u.created_at,t.credit_units,t.settled").
				Order("u.id DESC").
				Limit(50).
				Scan(&out.Usage).
				Error
			return err
		}
		err = usage.Where(usage.OrganizationID.Eq(id)).
			Select(usage.ID, usage.TaskID, usage.Feature, usage.Actor, usage.Model,
				usage.Input, usage.Output, usage.InputRate, usage.OutputRate, usage.CreditUnits, usage.Settled, usage.CreatedAt).
			Order(usage.ID.Desc()).Limit(50).Scan(&out.Usage)
		if err != nil {
			return err
		}
		log := q.EntitlementChange
		out.Logs = []dto.BillingLog{}
		return log.Where(log.OrganizationID.Eq(id)).
			Select(log.Actor, log.Detail, log.CreatedAt).
			Order(log.ID.Desc()).Limit(30).Scan(&out.Logs)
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
	if query.OrganizationID != 0 {
		grouped = grouped.Where("u.organization_id = ?", query.OrganizationID)
	}
	if kw := strings.TrimSpace(query.Keyword); kw != "" {
		grouped = grouped.Where("(o.name ILIKE ? OR o.code ILIKE ?)", "%"+kw+"%", "%"+kw+"%")
	}
	if f := query.Feature; f != "" {
		grouped = grouped.Where("u.feature=?", f)
	}
	grouped = grouped.Select(`o.id, o.name, u.feature, count(*) AS calls,
			sum(credit_units) AS credit_units,sum(input) AS input, sum(output) AS output,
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

func (*billingService) PendingUsage(
	ctx context.Context,
	id uint64,
	page dto.PageQuery,
) (dto.PageResult[dto.PendingUsage], error) {
	u := repositories.Use(sqls.DB()).TokenUsage
	query := u.WithContext(ctx).Where(u.OrganizationID.Eq(id), u.Settled.Is(false))
	var out dto.PageResult[dto.PendingUsage]
	total, err := query.Count()
	if err != nil {
		return out, err
	}
	out.Total = total
	out.Items = []dto.PendingUsage{}
	err = query.Select(u.ID, u.TaskID, u.Model, u.CreatedAt).
		Order(u.CreatedAt, u.ID).Offset(page.Offset()).Limit(page.PageSize).Scan(&out.Items)
	now := time.Now()
	for i := range out.Items {
		row := &out.Items[i]
		if wait := row.CreatedAt.Add(entitlement.ReconcileDelay).Sub(now); wait > 0 {
			row.WaitSeconds = int64((wait + time.Second - 1) / time.Second)
		}
	}
	return out, err
}

func (*billingService) Reconcile(
	ctx context.Context,
	id uint64,
	actor string,
	in dto.ReconcileTokensRequest,
) error {
	return sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := entitlement.Reconcile(tx, id, in.ID, in.Input, in.Output); err != nil {
			return err
		}
		q := repositories.Use(tx)
		return q.EntitlementChange.Create(&model.EntitlementChange{
			OrganizationID: id,
			Actor:          actor,
			Detail: entitlement.JSON(map[string]any{
				"reconcile": in.ID, "reason": in.Reason, "tokens": in.Input + in.Output,
			}),
		})
	})
}

func (*billingService) Rates(
	ctx context.Context,
	page dto.PageQuery,
	keyword string,
) (dto.PageResult[dto.ModelRate], error) {
	r := repositories.Use(sqls.DB()).AIModelRate
	query := r.WithContext(ctx).Order(r.Model)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		query = query.Where(r.Model.Like("%" + keyword + "%"))
	}
	var result dto.PageResult[dto.ModelRate]
	total, err := query.Count()
	if err != nil {
		return result, err
	}
	result.Total = total
	result.Items = []dto.ModelRate{}
	err = query.Offset(page.Offset()).Limit(page.PageSize).Scan(&result.Items)
	return result, err
}

func (*billingService) SaveRate(ctx context.Context, in dto.ModelRateRequest) error {
	in.Model = strings.TrimSpace(in.Model)
	if in.Model == "" || len(in.Model) > 256 || in.InputRate < 1 || in.OutputRate < 1 ||
		in.InputRate > 1e7 ||
		in.OutputRate > 1e7 {
		return invalid("请输入模型名称和有效的输入、输出费率")
	}
	row := model.AIModelRate{Model: in.Model, InputRate: in.InputRate, OutputRate: in.OutputRate}
	db := sqls.DB().WithContext(ctx)
	if in.Create {
		result := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&row)
		if result.Error == nil && result.RowsAffected == 0 {
			return conflict("该模型已有费率，请在列表中编辑")
		}
		return result.Error
	}
	r := repositories.Use(db).AIModelRate
	result, err := r.Where(r.Model.Eq(in.Model)).Updates(row)
	if err == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return err
}

func (*billingService) Entries(
	ctx context.Context,
	id uint64,
	page dto.PageQuery,
	platform bool,
) (dto.PageResult[dto.CreditEntry], error) {
	var out dto.PageResult[dto.CreditEntry]
	db := sqls.DB().WithContext(ctx).Model(&model.CreditEntry{}).Where("organization_id=?", id)
	if !platform {
		// 组织端合并同一业务任务的多次调用，不暴露运营备注。
		grouped := db.Select("max(id) AS id,organization_id,task_id,sum(delta) AS delta").
			Group("organization_id,task_id,case when task_id=0 then id else 0 end")
		db = sqls.DB().
			WithContext(ctx).
			Table("credit_entry AS e").
			Joins("JOIN (?) AS g ON g.id=e.id", grouped).
			Select(`e.id,e.type,e.task_id,e.created_at,g.delta,
			CASE WHEN e.type=? THEN e.reason ELSE '' END AS reason`, enums.CreditEntryTypeUsage).
			Where("e.organization_id=?", id)
	}
	if err := db.Count(&out.Total).Error; err != nil {
		return out, err
	}
	order := "id DESC"
	if !platform {
		order = "e.id DESC"
	}
	err := db.Order(order).Limit(page.PageSize).Offset(page.Offset()).Find(&out.Items).Error
	return out, err
}
