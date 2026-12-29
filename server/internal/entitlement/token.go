package entitlement

import (
	"encoding/json"
	"errors"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/shared/agentapi"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrReservationDenied = errors.New("无法预留 AI 积分")
var ErrBudget = errors.New("组织 AI 积分不足")

func Feature(k agentapi.Key) string {
	switch k {
	case agentapi.ProjectSkill("question-generate"):
		return QuestionGeneration
	case agentapi.ProjectSkill("courseware"):
		return Courseware
	case agentapi.SkillRun:
		return Grading
	}
	if k.IsDocumentSkill() {
		return PaperImport
	}
	return ""
}

// Clamp to month end without drifting the next anniversary.
func boundary(a time.Time, n int) time.Time {
	m := a.AddDate(0, 0, 1-a.Day()).AddDate(0, n, 0)
	return m.AddDate(0, 0, min(a.Day(), m.AddDate(0, 1, -1).Day())-1)
}
func Period(p Service, now time.Time) (string, *time.Time) {
	a := Date(p.Anchor)
	if p.Mode == enums.CreditModeOnce {
		return "once:" + p.Anchor, nil
	}
	n := (now.Year()-a.Year())*12 + int(now.Month()-a.Month())
	if boundary(a, n).After(now) {
		n--
	}
	end := boundary(a, n+1).UTC()
	return "month:" + boundary(a, n).Format(time.DateOnly), &end
}

type Part struct {
	ID     uint64
	Amount int64
}

// Preflight avoids enqueueing work when a tenant has no remaining allowance.
// Reserve performs the authoritative check after the worker builds the prompt.
func Preflight(db *gorm.DB, id uint64, f string) error {
	p, _, e := Load(db, id, true)
	if e != nil {
		return e
	}
	if e = p.check(f); e != nil || p.Mode == enums.CreditModeUnlimited {
		return e
	}
	gs, e := SyncGrants(db, id, p)
	if e != nil {
		return e
	}
	for _, g := range gs.Active {
		if Available(g) > 0 {
			return nil
		}
	}
	return Invalid(ErrBudget.Error())
}

func Reserve(
	db *gorm.DB,
	t *model.AITask,
	id string,
	c agentapi.Reserve,
	receipt *agentapi.Receipt,
) error {
	p, _, e := Load(db, t.OrganizationID, true)
	if e != nil {
		return e
	}
	f := Feature(t.TaskKey())
	if p.check(f) != nil {
		return ErrReservationDenied
	}
	parts := []Part{}
	rate, err := modelRate(db, c.Model)
	if err != nil {
		return err
	}
	if p.Mode != enums.CreditModeUnlimited {
		if c.Budget <= 0 || c.Budget > 1<<30 || c.OutputLimit <= 0 || c.OutputLimit >= c.Budget {
			return ErrReservationDenied
		}
		gs, e := SyncGrants(db, t.OrganizationID, p)
		if e != nil {
			return e
		}
		var available int64
		for _, g := range gs.Active {
			available += Available(g)
		}
		input, output := c.Budget-c.OutputLimit, c.OutputLimit
		left := charge(input, output, rate.InputRate, rate.OutputRate)
		if left > available {
			output = (available*rateDivisor - input*rate.InputRate) / rate.OutputRate
			if output < min(256, c.OutputLimit) {
				return ErrBudget
			}
			left = charge(input, output, rate.InputRate, rate.OutputRate)
		}
		receipt.OutputLimit = output
		for _, g := range gs.Active {
			n := min(left, Available(g))
			if n <= 0 {
				continue
			}
			if e = db.Model(&g).Update("held", gorm.Expr("held+?", n)).Error; e != nil {
				return e
			}
			parts = append(parts, Part{g.ID, n})
			left -= n
			if left == 0 {
				break
			}
		}
	}
	return db.Create(
		&model.TokenUsage{
			OrganizationID: t.OrganizationID,
			TaskID:         t.ID,
			Actor:          t.CreatedBy,
			Feature:        f,
			Reservation:    id,
			Allocation:     JSON(parts),
			Model:          c.Model,
			InputRate:      rate.InputRate,
			OutputRate:     rate.OutputRate,
		},
	).Error
}

func Settle(tx *gorm.DB, org uint64, reservation string, in, out int64) error {
	u := repositories.Use(tx).TokenUsage
	query := u.Where(u.OrganizationID.Eq(org), u.Reservation.Eq(reservation))
	return settle(tx, org, query, in, out, false)
}

const ReconcileDelay = time.Hour

func Reconcile(tx *gorm.DB, org, id uint64, in, out int64) error {
	u := repositories.Use(tx).TokenUsage
	query := u.Where(u.OrganizationID.Eq(org), u.ID.Eq(id))
	return settle(tx, org, query, in, out, true)
}

// 人工核对和在线上报先锁组织权益，再锁调用记录。
func settle(
	db *gorm.DB,
	org uint64,
	query repositories.ITokenUsageDo,
	in, out int64,
	manual bool,
) error {
	service, _, e := Load(db, org, true)
	if e != nil {
		return e
	}
	u, e := query.Clauses(clause.Locking{Strength: "UPDATE"}).Take()
	if e != nil {
		return e
	}
	if u.Settled {
		if manual {
			return httpx.NewError(httpx.CodeConflict, "该调用已结算")
		}
		return nil
	}
	if manual && time.Since(u.CreatedAt) < ReconcileDelay {
		return Invalid("预占满一小时后才可核对")
	}
	var parts []Part
	if e = json.Unmarshal([]byte(u.Allocation), &parts); e != nil {
		return e
	}
	if in < 0 || out < 0 || in > 1<<30 || out > 1<<30 {
		return Invalid("无效模型用量")
	}
	left := charge(in, out, u.InputRate, u.OutputRate)
	var charged int64
	for _, p := range parts {
		var g model.CreditGrant
		if e = db.Where("organization_id=? AND id=?", org, p.ID).Take(&g).Error; e != nil {
			return e
		}
		if g.Held < p.Amount || g.Posted < g.Held {
			return Invalid("积分预占记录不一致")
		}
		// 实际上报超过预占时，不透支其他并发任务的余额。
		n := min(left, p.Amount)
		g.Used += n
		g.Held -= p.Amount
		if e = db.Model(&g).Updates(map[string]any{"held": g.Held, "used": g.Used}).Error; e != nil {
			return e
		}
		if e = post(db, &g, g.Posted-n, model.CreditEntry{Type: enums.CreditEntryTypeUsage, Actor: u.Actor, Reason: u.Feature, TaskID: u.TaskID}); e != nil {
			return e
		}
		left -= n
		charged += n
	}
	if len(parts) > 0 {
		if _, err := SyncGrants(db, org, service); err != nil {
			return err
		}
	}
	return db.Model(u).
		Updates(map[string]any{"input": in, "output": out, "credit_units": charged, "settled": true}).
		Error
}
