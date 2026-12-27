package training

import (
	"context"
	"encoding/json"
	"time"

	"learnify/server/internal/logging"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"gorm.io/gen"
	"gorm.io/gorm"
)

// The generic task sweeper also closes expired jobs which no worker claimed.
func CleanupQuestionStudios(ctx context.Context, db *gorm.DB) error {
	ctx = logging.PrivateSQL(ctx)
	q := repositories.Use(db.WithContext(ctx))
	g, t := q.QuestionGeneration, q.AITask
	if _, e := g.Where(g.ActiveTaskID.IsNotNull(), gen.Exists(t.Where(t.ID.EqCol(g.ActiveTaskID), t.OrganizationID.EqCol(g.OrganizationID), t.Status.Eq("cancelled")))).UpdateSimple(g.Status.Value("failed"), g.ActiveTaskID.Null()); e != nil {
		return e
	}
	rows, e := g.Where(g.ExpiresAt.Lte(time.Now()), g.CleanedAt.IsNull(), g.ActiveTaskID.IsNull()).
		Select(g.ID, g.OrganizationID).
		Limit(100).
		Find()
	if e != nil {
		return e
	}
	for _, r := range rows {
		s := NewScope(tenant.DB(db, tenant.WithOrganization(ctx, r.OrganizationID)), "")
		if e = s.Tx(func(tx *Scope) error {
			a, b, c := tx.Q.QuestionGeneration, tx.Q.QuestionGenerationTurn, tx.Q.QuestionGenerationItem
			row, err := a.Clauses(lock).Where(a.ID.Eq(r.ID), a.ExpiresAt.Lte(time.Now()), a.CleanedAt.IsNull(), a.ActiveTaskID.IsNull()).First()
			if missing(err) {
				return nil
			}
			if err != nil {
				return err
			}
			var sources []studioSource
			if err = json.Unmarshal([]byte(row.Sources), &sources); err != nil {
				return err
			}
			if err = tx.discardSources(sources); err != nil {
				return err
			}
			if _, err = b.Where(b.GenerationID.Eq(row.ID)).Delete(); err != nil {
				return err
			}
			if _, err = c.Where(c.GenerationID.Eq(row.ID), c.QuestionID.IsNull()).Delete(); err != nil {
				return err
			}
			if _, err = c.Where(c.GenerationID.Eq(row.ID)).UpdateSimple(c.Content.Value("{}")); err != nil {
				return err
			}
			if row.PublishedAt == nil {
				row.Status = "expired"
			}
			_, err = a.Where(a.ID.Eq(row.ID)).UpdateSimple(a.Sources.Value("[]"), a.CleanedAt.Value(time.Now()), a.Status.Value(row.Status))
			return err
		}); e != nil {
			return e
		}
	}
	return nil
}
