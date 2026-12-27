package admin

import (
	"encoding/json"
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/pkg/sqls"
	b "learnify/server/internal/services/entitlement"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type planDTO struct {
	b.Policy
	ID      uint64 `json:"id"`
	Version int64  `json:"version"`
}

func Plans(c *gin.Context) error {
	db := sqls.DB().WithContext(c.Request.Context())
	if c.Request.Method == "GET" {
		var total int64
		q := params.NewQueryParams(c)
		page, err := q.PageWithDefault(10)
		if err != nil {
			return err
		}
		if c.Query("page") != "" {
			db = db.Model(&model.Plan{})
			if kw := strings.TrimSpace(q.Get("keyword")); kw != "" {
				db = db.Where("(code ILIKE ? OR policy->>'name' ILIKE ?)", "%"+kw+"%", "%"+kw+"%")
			}
			if st := q.Get("status"); st != "" {
				db = db.Where("policy->>'enabled' = ?", st)
			}
			if err := db.Count(&total).Error; err != nil {
				return err
			}
			db = db.Offset(page.Offset()).Limit(page.PageSize)
		}
		var rows []model.Plan
		if e := db.Order("id").Find(&rows).Error; e != nil {
			return e
		}
		out := []planDTO{}
		for _, r := range rows {
			p := planDTO{ID: r.ID, Version: r.Version}
			if e := json.Unmarshal([]byte(r.Policy), &p.Policy); e != nil {
				return e
			}
			out = append(out, p)
		}
		if c.Query("page") != "" {
			return httpx.WriteJSON(c, gin.H{"items": out, "total": total})
		}
		return httpx.WriteJSON(c, out)
	}
	var v planDTO
	if e := params.ReadBody(c, &v); e != nil {
		return e
	}
	if v.Features == nil {
		v.Features = []string{}
	}
	if e := v.Validate(); e != nil {
		return e
	}
	if strings.TrimSpace(v.Code) == "" {
		return b.Invalid("请输入套餐编码")
	}
	row := model.Plan{Code: v.Code, Policy: b.JSON(v.Policy), Version: v.Version + 1}
	var res *gorm.DB
	if v.ID == 0 {
		res = db.Create(&row)
	} else {
		res = db.Model(&model.Plan{}).Where("id=? AND code=? AND version=?", v.ID, v.Code, v.Version).Updates(row)
	}
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return b.Invalid("套餐已变更，请刷新")
	}
	logPlatformAudit(c, "plan:save", v.Code, nil)
	return httpx.WriteJSON(c, nil)
}

type change struct {
	Service b.Service `json:"service"`
	Version int64     `json:"version"`
	Gift    int64     `json:"gift"`
	Until   string    `json:"until"`
	Reason  string    `json:"reason"`
	Request string    `json:"request"`
}

func Billing(c *gin.Context) error {
	id, e := organizationIDFromPath(c)
	if e != nil {
		return e
	}
	if c.Request.Method == "GET" {
		return summary(c, id)
	}
	var v change
	if e = params.ReadBody(c, &v); e != nil {
		return e
	}
	actor, _ := middleware.CurrentUser(c)
	e = sqls.DB().WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		current, ver, e := b.Load(tx, id, true)
		if e != nil {
			return e
		}
		if ver == 0 {
			return gorm.ErrRecordNotFound
		}
		if ver != v.Version {
			return b.Invalid("权益已更新，请刷新后重试")
		}
		p := v.Service
		if v.Gift != 0 {
			if v.Gift < 0 || v.Gift > 1e15 || uuid.Validate(v.Request) != nil ||
				strings.TrimSpace(v.Reason) == "" {
				return b.Invalid("请检查追加数量及原因")
			}
			g := model.TokenGrant{OrganizationID: id, Key: "gift:" + v.Request, Amount: v.Gift}
			if v.Until != "" {
				d := b.Date(v.Until).AddDate(0, 0, 1)
				if !d.After(time.Now()) {
					return b.Invalid("有效期不正确")
				}
				d = d.UTC()
				g.End = &d
			}
			if e = tx.Create(&g).Error; e != nil {
				return e
			}
			p = current
		} else {
			if p.Features == nil {
				p.Features = []string{}
			}
			if e = p.Validate(); e != nil {
				return e
			}
			if b.Date(p.Start).IsZero() || p.Start == "" || p.End != "" && (p.End < p.Start || b.Date(p.End).IsZero()) || p.Trial && p.End == "" {
				return b.Invalid("请检查服务起止日期")
			}
			p.Anchor = current.Anchor
			p.Snapshot = current.Snapshot
			if p.PlanID != current.PlanID {
				p.Snapshot = nil
				if p.PlanID != 0 {
					base, e := b.Template(tx, p.PlanID)
					if e != nil {
						return e
					}
					p.Snapshot = &base
				}
			}
			if current.Trial && !p.Trial || current.Mode != p.Mode || current.Anchor == "1970-01-01" {
				p.Anchor = max(p.Start, b.Today())
			}
		}
		if e = tx.Model(&model.OrganizationEntitlement{}).Where("organization_id=?", id).Updates(map[string]any{"policy": b.JSON(p), "version": ver + 1}).Error; e != nil {
			return e
		}
		return tx.Create(
			&model.EntitlementChange{
				OrganizationID: id,
				Actor:          actor.Username,
				Detail: b.JSON(
					gin.H{"before": current, "after": p, "gift": v.Gift, "reason": v.Reason},
				),
			},
		).Error
	})
	logPlatformAudit(c, "entitlement:update", id, e)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, nil)
}
func Mine(c *gin.Context) error {
	u, _ := middleware.CurrentUser(c)
	return summary(c, *u.OrganizationID)
}
func summary(c *gin.Context, id uint64) error {
	out := gin.H{}
	e := sqls.DB().WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		p, v, e := b.Load(tx, id, true)
		if e != nil {
			return e
		}
		if v == 0 {
			return gorm.ErrRecordNotFound
		}
		out["service"] = p
		out["version"] = v
		out["active"] = p.Active()
		var members, space int64
		if e = tx.Model(&model.User{}).Where("organization_id=? AND user_type='user'", id).Count(&members).Error; e != nil {
			return e
		}
		if e = tx.Model(&model.Attachment{}).Select("coalesce(sum(size),0)").Where("organization_id=?", id).Scan(&space).Error; e != nil {
			return e
		}
		out["members"] = members
		out["bytes"] = space
		grants, e := b.Grants(tx, id, p)
		if e != nil {
			return e
		}
		var used, held, available int64
		for _, g := range grants {
			used += g.Used
			held += g.Held
			available += max(0, g.Amount-g.Used-g.Held)
		}
		if p.Mode == "monthly" {
			_, end := b.Period(p, time.Now().In(b.Date(b.Today()).Location()))
			out["next"] = end
		}
		out["used"] = used
		out["held"] = held
		out["available"] = available
		rows := []map[string]any{}
		if e = tx.Model(&model.TokenUsage{}).Select("id,task_id,feature,actor,model,input,output,settled,created_at").Where("organization_id=?", id).Order("id desc").Limit(50).Find(&rows).Error; e != nil {
			return e
		}
		out["usage"] = rows
		if c.Param("id") != "" {
			logs := []map[string]any{}
			if e = tx.Model(&model.EntitlementChange{}).Select("actor,detail::text,created_at").Where("organization_id=?", id).Order("id desc").Limit(30).Find(&logs).Error; e != nil {
				return e
			}
			out["logs"] = logs
		}
		return nil
	})
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, out)
}
func TokenStats(c *gin.Context) error {
	q := params.NewQueryParams(c)
	page, err := q.PageWithDefault(10)
	if err != nil {
		return err
	}
	db := sqls.DB().WithContext(c.Request.Context())
	grouped := db.Table("token_usage AS u").
		Joins("JOIN organization o ON o.id=u.organization_id").
		Where("u.created_at >= now()-interval '30 days'")
	if kw := strings.TrimSpace(q.Get("keyword")); kw != "" {
		grouped = grouped.Where("(o.name ILIKE ? OR o.code ILIKE ?)", "%"+kw+"%", "%"+kw+"%")
	}
	if f := q.Get("feature"); f != "" {
		grouped = grouped.Where("u.feature=?", f)
	}
	grouped = grouped.Select("o.id,o.name,u.feature,count(*) calls,sum(input) AS input,sum(output) AS output,count(*) filter(where not settled) AS pending").
		Group("o.id,u.feature")
	var total int64
	result := db.Table("(?) AS usage", grouped)
	if err = result.Count(&total).Error; err != nil {
		return err
	}
	rows := []map[string]any{}
	if err = result.Order("input+output DESC,id,feature").Offset(page.Offset()).Limit(page.PageSize).Find(&rows).Error; err != nil {
		return err
	}
	return httpx.WriteJSON(c, gin.H{"items": rows, "total": total})
}

// Reconcile only abandoned reservations. The same lock as live settlement
// prevents a delayed worker report from charging the organization twice.
func Reconcile(c *gin.Context) error {
	id, e := organizationIDFromPath(c)
	if e != nil {
		return e
	}
	var req struct {
		ID     uint64 `json:"id"`
		Input  int64  `json:"input"`
		Output int64  `json:"output"`
		Reason string `json:"reason"`
	}
	if e = params.ReadBody(c, &req); e != nil {
		return e
	}
	if req.ID == 0 || req.Input < 0 || req.Output < 0 || req.Input > 1<<30 || req.Output > 1<<30 ||
		strings.TrimSpace(req.Reason) == "" {
		return b.Invalid("请填写核对原因及实际用量")
	}
	actor, _ := middleware.CurrentUser(c)
	e = sqls.DB().WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if _, _, e := b.Load(tx, id, true); e != nil {
			return e
		}
		var row model.TokenUsage
		if e := tx.Where("organization_id=? AND id=? AND NOT settled AND created_at<?", id, req.ID, time.Now().Add(-time.Hour)).Take(&row).Error; e != nil {
			return e
		}
		if e := b.Settle(tx, id, row.Reservation, req.Input, req.Output); e != nil {
			return e
		}
		return tx.Create(
			&model.EntitlementChange{
				OrganizationID: id,
				Actor:          actor.Username,
				Detail: b.JSON(
					gin.H{
						"reconcile": req.ID,
						"reason":    req.Reason,
						"tokens":    req.Input + req.Output,
					},
				),
			},
		).Error
	})
	logPlatformAudit(c, "token:reconcile", id, e)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, nil)
}
