package entitlement

import (
	"strings"
	"time"

	"learnify/server/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Unit 是每积分的最小记账单位数。
const Unit int64 = 10_000

// 费率按百万 Token 报价，正向扣费和反推输出上限共用精度。
const rateDivisor = 1_000_000 / Unit

// 每次模型调用合并输入输出后向上取整到万分之一积分。
func charge(in, out, inputRate, outputRate int64) int64 {
	return (in*inputRate + out*outputRate + rateDivisor - 1) / rateDivisor
}

func modelRate(db *gorm.DB, name string) (model.AIModelRate, error) {
	var rate model.AIModelRate
	err := db.Where("model IN ?", []string{name, "*"}).
		Order("model = '*' ASC").
		Take(&rate).
		Error
	return rate, err
}

// 调用方持有组织权益行锁。预占只冻结可用额度，实际收支才入账。
func post(
	db *gorm.DB,
	g *model.CreditGrant,
	target int64,
	actor, reason string,
	task uint64,
) error {
	delta := target - g.Posted
	if delta == 0 {
		return nil
	}
	var last model.CreditEntry
	if err := db.Where("organization_id=?", g.OrganizationID).Order("id DESC").Limit(1).Find(&last).Error; err != nil {
		return err
	}
	if err := db.Create(&model.CreditEntry{OrganizationID: g.OrganizationID, GrantID: g.ID, Delta: delta, Balance: last.Balance + delta, Actor: actor, Reason: reason, TaskID: task}).Error; err != nil {
		return err
	}
	g.Posted = target
	return db.Model(g).Update("posted", target).Error
}

// Available 返回同步后尚未预占的积分，单位为万分之一积分。
func Available(g model.CreditGrant) int64 {
	return g.Posted - g.Held
}

func syncPlanGrant(tx *gorm.DB, id uint64, p Service, now time.Time) (string, error) {
	// 宽限期保留教学服务，不为逾期订阅发放下一期积分。
	if !p.Active() || p.Mode == "unlimited" ||
		p.Mode == "monthly" && p.End != "" && p.End < Today() {
		return "", nil
	}
	key, end := Period(p, now)
	if p.Mode == "once" && p.Edition == "free" {
		key = "once:free"
	}
	g := model.CreditGrant{OrganizationID: id, Key: key, Amount: p.CreditUnits, End: end}
	conflict := clause.OnConflict{
		Columns:   []clause.Column{{Name: "organization_id"}, {Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"amount"}),
		Where: clause.Where{
			Exprs: []clause.Expression{gorm.Expr("credit_grant.amount <> excluded.amount")},
		},
	}
	return key, tx.Clauses(conflict).Create(&g).Error
}

// 同时读取仍有账面余额的失效批次，按到期顺序分配积分。
func loadGrants(db *gorm.DB, id uint64, key string, now time.Time) ([]model.CreditGrant, error) {
	var rows []model.CreditGrant
	err := db.Where(`organization_id=? AND (posted>0 OR key=? OR (key LIKE 'gift:%' AND ("end" IS NULL OR "end">?)))`, id, key, now.UTC()).
		Order(`"end" ASC NULLS LAST,id`).
		Find(&rows).
		Error
	return rows, err
}

// SyncGrants 在组织权益行锁内同步发放和失效，返回当前有效批次。
func SyncGrants(tx *gorm.DB, id uint64, p Service) ([]model.CreditGrant, error) {
	now := time.Now().In(zone)
	key, err := syncPlanGrant(tx, id, p, now)
	if err != nil {
		return nil, err
	}
	rows, err := loadGrants(tx, id, key, now)
	if err != nil {
		return nil, err
	}
	active := rows[:0]
	for _, g := range rows {
		gift := strings.HasPrefix(g.Key, "gift:")
		valid := (g.Key == key || gift) && (g.End == nil || g.End.After(now))
		target := max(g.Held, g.Amount-g.Used)
		reason := "套餐积分发放"
		switch {
		case !valid:
			target = g.Held
			reason = "批次到期或套餐变更"
		case gift:
			reason = "赠送积分"
		case g.Used > 0 || g.Posted > 0:
			reason = "积分余额调整"
		}
		if err = post(tx, &g, target, "system", reason, 0); err != nil {
			return nil, err
		}
		if valid {
			active = append(active, g)
		}
	}
	return active, nil
}

// Adjust 仅供运营手工发放、补偿或扣减，不能扣除其他任务的预占。
func Adjust(
	tx *gorm.DB,
	id uint64,
	p Service,
	amount int64,
	key, actor, reason string,
	end *time.Time,
) error {
	grants, err := SyncGrants(tx, id, p)
	if err != nil {
		return err
	}
	if amount > 0 {
		g := model.CreditGrant{OrganizationID: id, Key: "gift:" + key, Amount: amount, End: end}
		if err = tx.Create(&g).Error; err != nil {
			return err
		}
		return post(tx, &g, amount, actor, reason, 0)
	}
	for _, g := range grants {
		n := min(-amount, Available(g))
		if n <= 0 {
			continue
		}
		if err = tx.Model(&g).Update("used", g.Used+n).Error; err != nil {
			return err
		}
		if err = post(tx, &g, g.Posted-n, actor, reason, 0); err != nil {
			return err
		}
		amount += n
		if amount == 0 {
			return nil
		}
	}
	return Invalid("扣减数量超过可用积分")
}
