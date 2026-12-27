package entitlement

import (
	"encoding/json"
	"errors"
	"learnify/server/internal/model"
	"learnify/shared/agentapi"
	"slices"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrReservationDenied = errors.New("无法预留 AI Token")
var ErrBudget = errors.New("组织 AI Token 额度不足")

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
	if p.Mode == "once" {
		return "once:" + p.Anchor, nil
	}
	n := (now.Year()-a.Year())*12 + int(now.Month()-a.Month())
	if boundary(a, n).After(now) {
		n--
	}
	end := boundary(a, n+1).UTC()
	return "month:" + boundary(a, n).Format(time.DateOnly), &end
}
func Grants(db *gorm.DB, id uint64, p Service) ([]model.TokenGrant, error) {
	now := time.Now().In(zone)
	key, end := Period(p, now)
	if p.Active() && p.Mode != "unlimited" {
		g := model.TokenGrant{OrganizationID: id, Key: key, Amount: p.Tokens, End: end}
		if e := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "organization_id"}, {Name: "key"}}, DoUpdates: clause.AssignmentColumns([]string{"amount"})}).Create(&g).Error; e != nil {
			return nil, e
		}
	}
	var rows []model.TokenGrant
	e := db.Where("organization_id=? AND (key=? OR key LIKE 'gift:%') AND (\"end\" is null OR \"end\">?)", id, key, now.UTC()).
		Order("\"end\" ASC NULLS LAST,id").
		Find(&rows).
		Error
	return rows, e
}

type Part struct {
	ID     uint64
	Amount int64
}

// Preflight avoids enqueueing work when a tenant has no remaining allowance.
// Reserve performs the authoritative check after the worker builds the prompt.
func Preflight(db *gorm.DB, id uint64, f string) error {
	if e := Check(db, id, f); e != nil {
		return e
	}
	p, _, e := Load(db, id, true)
	if e != nil || p.Mode == "unlimited" {
		return e
	}
	gs, e := Grants(db, id, p)
	if e != nil {
		return e
	}
	for _, g := range gs {
		if g.Amount > g.Used+g.Held {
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
	if !p.Active() || f != "" && !slices.Contains(p.Features, f) {
		return ErrReservationDenied
	}
	parts := []Part{}
	if p.Mode != "unlimited" {
		left := c.Budget
		if left <= 0 || left > 1<<30 {
			return ErrReservationDenied
		}
		gs, e := Grants(db, t.OrganizationID, p)
		if e != nil {
			return e
		}
		// A quota denial may commit the task failure. Check before placing any holds.
		var available int64
		for _, g := range gs {
			available += max(0, g.Amount-g.Used-g.Held)
		}
		if c.OutputLimit > 0 {
			if c.OutputLimit >= left {
				return ErrReservationDenied
			}
			output := min(c.OutputLimit, available-(left-c.OutputLimit))
			if output < min(256, c.OutputLimit) {
				return ErrBudget
			}
			receipt.OutputLimit = output
			left = left - c.OutputLimit + output
		}
		if left > available {
			return ErrBudget
		}
		for _, g := range gs {
			n := min(left, g.Amount-g.Used-g.Held)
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
		},
	).Error
}
func Settle(db *gorm.DB, org uint64, id string, in, out int64) error {
	var u model.TokenUsage
	if _, _, e := Load(db, org, true); e != nil {
		return e
	}
	e := db.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("organization_id=? AND reservation=?", org, id).
		Take(&u).
		Error
	if errors.Is(e, gorm.ErrRecordNotFound) {
		return nil
	} // legacy in-flight calls
	if e != nil || u.Settled {
		return e
	}
	var parts []Part
	if e = json.Unmarshal([]byte(u.Allocation), &parts); e != nil {
		return e
	}
	left := in + out
	for i, p := range parts {
		n := min(left, p.Amount)
		if i == len(parts)-1 {
			n = left
		}
		if e = db.Model(&model.TokenGrant{}).Where("organization_id=? AND id=?", org, p.ID).Updates(map[string]any{"held": gorm.Expr("held-?", p.Amount), "used": gorm.Expr("used+?", n)}).Error; e != nil {
			return e
		}
		left -= n
	}
	return db.Model(&u).Updates(map[string]any{"input": in, "output": out, "settled": true}).Error
}
