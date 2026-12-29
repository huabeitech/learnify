package entitlement

import (
	"errors"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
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
	must(
		db.AutoMigrate(
			&model.OrganizationEntitlement{},
			&model.TokenUsage{},
			&model.CreditGrant{},
			&model.AIModelRate{},
			&model.CreditEntry{},
		),
	)
	p := Default()
	must(db.Create(&model.AIModelRate{Model: "*", InputRate: 100, OutputRate: 100}).Error)
	p.Mode = "once"
	p.CreditUnits = 100
	must(
		db.Create(
			&model.OrganizationEntitlement{OrganizationID: 1, Version: 1, Policy: JSON(p)},
		).Error,
	)
	expires := time.Now().UTC().Add(time.Hour)
	must(
		db.Create(
			&model.CreditGrant{OrganizationID: 1, Key: "gift:1", Amount: 20, End: &expires},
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
				agentapi.Reserve{Model: "demo", Budget: n, OutputLimit: n / 2},
				&agentapi.Receipt{},
			)
		})
	}
	if !errors.Is(Settle(db, 1, "missing", 1, 1), gorm.ErrRecordNotFound) {
		t.Fatal("settled an unknown reservation")
	}
	must(reserve("a", 70))
	// Commit the denial as the task runtime does. It must leave all 50 credit units free.
	must(db.Transaction(func(tx *gorm.DB) error {
		err := Reserve(
			tx,
			&task,
			"b",
			agentapi.Reserve{Model: "demo", Budget: 51, OutputLimit: 25},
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
	gs, e := SyncGrants(db, 1, p)
	must(e)
	if len(gs.Active) != 2 || gs.Active[0].Used != 20 || gs.Active[1].Used != 10 ||
		gs.Active[1].Held != 50 {
		t.Fatalf("incorrect balance: %+v", gs)
	}
	if Available(gs.Active[0]) != 0 || Available(gs.Active[1]) != 40 {
		t.Fatal("held credits became available")
	}
	must(reserve("d", 40))
	if !errors.Is(reserve("e", 2), ErrBudget) {
		t.Fatal("exceeded quota")
	}
	if !errors.Is(reserve("missing-output", 1), ErrReservationDenied) {
		t.Fatal("missing output budget accepted")
	}
	var usage model.TokenUsage
	must(db.Where("reservation=?", "d").Take(&usage).Error)
	var invalid *httpx.CodeError
	if err := Reconcile(db, 1, usage.ID, 0, 0); !errors.As(err, &invalid) ||
		invalid.Code != httpx.CodeInvalidParam {
		t.Fatal("premature reconciliation", err)
	}
	must(db.Model(&usage).Update("created_at", time.Now().Add(-2*time.Hour)).Error)
	must(db.Transaction(func(tx *gorm.DB) error { return Reconcile(tx, 1, usage.ID, 100, 20) }))
	must(Settle(db, 1, "d", 100, 20))
	must(db.First(&usage, usage.ID).Error)
	if !usage.Settled || usage.CreditUnits != 40 {
		t.Fatal(usage)
	}
	gs, e = SyncGrants(db, 1, p)
	must(e)
	if gs.Active[1].Held != 50 || gs.Active[1].Used != 50 || Available(gs.Active[1]) != 0 {
		t.Fatal(gs)
	}
}

func TestCreditRatesLedgerAndExpiry(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(err)
	conn, err := db.DB()
	must(err)
	defer conn.Close()
	must(
		db.AutoMigrate(
			&model.OrganizationEntitlement{},
			&model.TokenUsage{},
			&model.CreditGrant{},
			&model.CreditEntry{},
			&model.AIModelRate{},
			&model.Plan{},
			&model.EntitlementChange{},
		),
	)
	free := Policy{
		Code:        "free",
		Edition:     "free",
		Enabled:     true,
		Members:     10,
		Mode:        "once",
		CreditUnits: 100 * Unit,
		Features:    Features,
	}
	must(db.Create(&model.Plan{Code: "free", Policy: JSON(free)}).Error)
	pro := Policy{
		Code:        "pro-100",
		Edition:     "pro",
		Enabled:     true,
		Members:     100,
		Months:      12,
		Mode:        "monthly",
		CreditUnits: 1000 * Unit,
		Features:    Features,
	}
	p := pro.Service(2, Today())
	must(
		db.Create(
			&model.OrganizationEntitlement{OrganizationID: 1, Version: 1, Policy: JSON(p)},
		).Error,
	)
	must(db.Create(&model.AIModelRate{Model: "*", InputRate: 20, OutputRate: 50}).Error)
	must(db.Create(&model.AIModelRate{Model: "demo", InputRate: 100, OutputRate: 400}).Error)
	k := agentapi.ProjectSkill("courseware")
	task := model.AITask{ID: 1, OrganizationID: 1, Kind: k.Kind, Version: k.Version}
	must(
		Reserve(
			db,
			&task,
			"first",
			agentapi.Reserve{Model: "demo", Budget: 30000, OutputLimit: 10000},
			&agentapi.Receipt{},
		),
	)
	must(db.Model(&model.AIModelRate{}).Where("model=?", "demo").Update("output_rate", 900).Error)
	for range 2 {
		must(Settle(db, 1, "first", 20000, 5000))
	}
	var entries []model.CreditEntry
	must(db.Order("id").Find(&entries).Error)
	if len(entries) != 2 || entries[0].Type != enums.CreditEntryTypePlan ||
		entries[1].Type != enums.CreditEntryTypeUsage ||
		entries[1].Delta != -4*Unit ||
		entries[1].Balance != 996*Unit {
		t.Fatal(entries)
	}
	must(
		Reserve(
			db,
			&task,
			"fallback",
			agentapi.Reserve{Model: "other", Budget: 500, OutputLimit: 300},
			&agentapi.Receipt{},
		),
	)
	must(Settle(db, 1, "fallback", 1, 1))
	var usage model.TokenUsage
	must(db.Where("reservation=?", "fallback").Take(&usage).Error)
	if usage.CreditUnits != 1 || usage.OutputRate != 50 {
		t.Fatal(usage)
	}
	expire := func(days int) {
		p.End = Date(Today()).AddDate(0, 0, -days).Format(time.DateOnly)
		must(
			db.Model(&model.OrganizationEntitlement{}).
				Where("organization_id=1").
				Update("policy", JSON(p)).
				Error,
		)
	}
	expire(7)
	current, _, err := Load(db, 1, false)
	must(err)
	if !current.Active() || current.Edition != "pro" {
		t.Fatal(current)
	}
	expire(8)
	for range 2 {
		current, v, e := Load(db, 1, false)
		must(e)
		if current.Edition != "free" || v != 2 || current.End != "" {
			t.Fatal(current, v)
		}
	}
	var last model.CreditEntry
	must(db.Last(&last).Error)
	if last.Balance != 100*Unit {
		t.Fatal(last)
	}
	must(db.Transaction(func(tx *gorm.DB) error {
		return Adjust(tx, 1, free.Service(1, Today()), -Unit, "", "admin", "扣减", nil)
	}))
	err = db.Transaction(func(tx *gorm.DB) error {
		return Adjust(tx, 1, free.Service(1, Today()), -100*Unit, "", "admin", "超过余额", nil)
	})
	if err == nil {
		t.Fatal("overdraft")
	}
	var after model.CreditEntry
	must(db.Last(&after).Error)
	if after.Balance != 99*Unit || after.Type != enums.CreditEntryTypeAdjustment {
		t.Fatal(after)
	}

	// 增购批次过期后仅保留在途预占，结算差额不能重新变为可用积分。
	current = free.Service(1, Today())
	end := time.Now().Add(time.Hour)
	must(Adjust(db, 1, current, 3*Unit, "paid:order", "system", "备注", &end))
	var purchase model.CreditEntry
	must(db.Last(&purchase).Error)
	if purchase.Type != enums.CreditEntryTypePurchase {
		t.Fatal(purchase)
	}
	must(
		Reserve(
			db,
			&task,
			"expires",
			agentapi.Reserve{Model: "other", Budget: 70000, OutputLimit: 20000},
			&agentapi.Receipt{},
		),
	)
	must(
		db.Model(&model.CreditGrant{}).
			Where("id=?", purchase.GrantID).
			Update("end", time.Now().Add(-time.Minute)).
			Error,
	)
	grants, err := SyncGrants(db, 1, current)
	must(err)
	if grants.Held != 2*Unit || len(grants.Active) != 1 || Available(grants.Active[0]) != 99*Unit {
		t.Fatal(grants)
	}
	must(Settle(db, 1, "expires", 50000, 0))
	grants, err = SyncGrants(db, 1, current)
	must(err)
	var expiry model.CreditEntry
	must(db.Last(&expiry).Error)
	if grants.Held != 0 || expiry.Type != enums.CreditEntryTypeExpiry || expiry.Balance != 99*Unit {
		t.Fatal(grants, expiry)
	}
	current.CreditUnits += Unit
	_, err = SyncGrants(db, 1, current)
	must(err)
	var adjustment model.CreditEntry
	must(db.Last(&adjustment).Error)
	if adjustment.Type != enums.CreditEntryTypeAdjustment || adjustment.Delta != Unit {
		t.Fatal(adjustment)
	}
}
