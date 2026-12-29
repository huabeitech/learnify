package entitlement

import (
	"learnify/server/internal/model"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Unit 是每积分的最小记账单位数。
const Unit int64 = 10000

// 每次模型调用合并输入输出后向上取整到万分之一积分。
func charge(in, out, inputRate, outputRate int64) int64 {
	const divisor = 1000000 / Unit
	return (in*inputRate + out*outputRate + divisor - 1) / divisor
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

func Grants(db *gorm.DB, id uint64, p Service) ([]model.CreditGrant, error) {
	now := time.Now().In(zone)
	key := ""
	if p.Active() && p.Mode != "unlimited" {
		var end *time.Time
		key, end = Period(p, now)
		if p.Mode == "once" && p.Edition == "free" {
			key = "once:free"
		}
		if p.Mode == "monthly" && p.End != "" && p.End < Today() {
			// 宽限期保留教学服务，不为逾期订阅发放下一期积分。
			key = ""
		} else {
			g := model.CreditGrant{OrganizationID: id, Key: key, Amount: p.CreditUnits, End: end}
			conflict := clause.OnConflict{
				Columns:   []clause.Column{{Name: "organization_id"}, {Name: "key"}},
				DoUpdates: clause.AssignmentColumns([]string{"amount"}),
				Where:     clause.Where{Exprs: []clause.Expression{gorm.Expr("credit_grant.amount <> excluded.amount")}},
			}
			if err := db.Clauses(conflict).Create(&g).Error; err != nil {
				return nil, err
			}
		}
	}
	var rows []model.CreditGrant
	err := db.Where(`organization_id=? AND (posted>0 OR key=? OR (key LIKE 'gift:%' AND ("end" IS NULL OR "end">?)))`, id, key, now.UTC()).
		Order(`"end" ASC NULLS LAST,id`).
		Find(&rows).
		Error
	if err != nil {
		return nil, err
	}
	active := rows[:0]
	for _, g := range rows {
		valid := (g.Key == key || strings.HasPrefix(g.Key, "gift:")) &&
			(g.End == nil || g.End.After(now))
		target := max(g.Held, g.Amount-g.Used)
		reason := "套餐积分发放"
		if g.Used > 0 || g.Posted > 0 {
			reason = "积分余额调整"
		}
		if strings.HasPrefix(g.Key, "gift:") {
			reason = "赠送积分"
		}
		if !valid {
			target = g.Held
			reason = "批次到期或套餐变更"
		}
		if err = post(db, &g, target, "system", reason, 0); err != nil {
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
	grants, err := Grants(tx, id, p)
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
		n := min(-amount, g.Posted-g.Held)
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
