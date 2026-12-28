package entitlement

import (
	"errors"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/sqls"
	"learnify/shared/agentapi"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestPeriodClampsWithoutDrift(t *testing.T) {
	p := Service{Policy: Policy{Mode: "monthly"}, Anchor: "2028-01-31"}
	for _, pair := range [][2]string{{"2028-02-28", "2028-02-29"}, {"2028-02-29", "2028-03-31"}, {"2028-04-01", "2028-04-30"}} {
		_, end := Period(p, Date(pair[0]))
		if end == nil || !end.Equal(Date(pair[1])) {
			t.Fatalf("%s ends %v", pair[0], end)
		}
	}
	p.Mode = "once"
	a, _ := Period(p, Date("2028-02-01"))
	b, _ := Period(p, Date("2028-04-30"))
	if a != b {
		t.Fatal("trial replenished")
	}
}

func TestQuotaSettlement(t *testing.T) {
	db, e := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(e)
	conn, e := db.DB()
	must(e)
	defer conn.Close()
	must(db.AutoMigrate(&model.OrganizationEntitlement{}, &model.TokenUsage{}, &model.TokenGrant{}))
	p := Default()
	p.Mode = "once"
	p.Tokens = 100
	must(
		db.Create(
			&model.OrganizationEntitlement{OrganizationID: 1, Version: 1, Policy: JSON(p)},
		).Error,
	)
	expires := time.Now().UTC().Add(time.Hour)
	must(
		db.Create(
			&model.TokenGrant{OrganizationID: 1, Key: "gift:1", Amount: 20, End: &expires},
		).Error,
	)
	k := agentapi.ProjectSkill("courseware")
	task := model.AITask{ID: 1, OrganizationID: 1, Kind: k.Kind, Version: k.Version}
	reserve := func(id string, n int64) error {
		return db.Transaction(func(tx *gorm.DB) error {
			return Reserve(
				tx,
				&task,
				id,
				agentapi.Reserve{Model: "demo", Budget: n},
				&agentapi.Receipt{},
			)
		})
	}
	must(reserve("a", 70))
	// Commit the denial as the task runtime does. It must leave all 50 tokens free.
	must(db.Transaction(func(tx *gorm.DB) error {
		err := Reserve(
			tx,
			&task,
			"b",
			agentapi.Reserve{Model: "demo", Budget: 51},
			&agentapi.Receipt{},
		)
		if !errors.Is(err, ErrBudget) {
			t.Fatal("overbooked", err)
		}
		return nil
	}))
	must(reserve("c", 50))
	for range 2 {
		must(db.Transaction(func(tx *gorm.DB) error { return Settle(tx, 1, "a", 20, 10) }))
	}
	gs, e := Grants(db, 1, p)
	must(e)
	if len(gs) != 2 || gs[0].Used != 20 || gs[1].Used != 10 || gs[1].Held != 50 {
		t.Fatalf("incorrect balance: %+v", gs)
	}
	must(reserve("d", 40))
	if !errors.Is(reserve("e", 1), ErrBudget) {
		t.Fatal("exceeded quota")
	}
	if !errors.Is(reserve("legacy", 0), ErrReservationDenied) {
		t.Fatal("legacy worker bypassed quota")
	}
}
