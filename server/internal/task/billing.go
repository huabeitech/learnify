package task

import (
	"context"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"

	"gorm.io/gorm"
)

// 访问时也会即时核对，定时任务覆盖无访问的组织。
func RefreshBilling(ctx context.Context, db *gorm.DB) error {
	db = db.WithContext(ctx)
	var ids []uint64
	err := db.Model(&model.OrganizationEntitlement{}).Where(`
 (policy->>'end' <> '' AND policy->>'end' < ? AND policy->>'edition' IN ('trial','pro'))
 OR EXISTS (SELECT 1 FROM credit_grant g WHERE g.organization_id=organization_entitlement.organization_id AND g.posted>0 AND g."end"<=now())
 OR (policy->>'mode'='monthly' AND policy->>'start'<=? AND NOT EXISTS
 (SELECT 1 FROM credit_grant g WHERE g.organization_id=organization_entitlement.organization_id AND g.key LIKE 'month:%' AND g."end">now()))`, entitlement.Today(), entitlement.Today()).Pluck("organization_id", &ids).Error
	if err != nil {
		return err
	}
	for _, id := range ids {
		err = db.Transaction(func(tx *gorm.DB) error {
			p, _, e := entitlement.Load(tx, id, true)
			if e != nil {
				return e
			}
			_, e = entitlement.SyncGrants(tx, id, p)
			return e
		})
		if err != nil {
			return err
		}
	}
	return nil
}
