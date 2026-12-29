package entitlement

import (
	"encoding/json"
	"fmt"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Policy struct {
	Name        string            `json:"name"`
	Code        string            `json:"code"`
	Enabled     bool              `json:"enabled"`
	Members     int64             `json:"members"`
	Storage     int64             `json:"storageMB"`
	Features    []string          `json:"features"`
	Mode        enums.CreditMode  `json:"mode"`
	CreditUnits int64             `json:"creditUnits"`
	Edition     enums.PlanEdition `json:"edition"`
	Price       int64             `json:"price"`  // 周期价格（元）
	Months      int               `json:"months"` // 0 为长期，试用固定 14 天
}
type Service struct {
	Policy
	PlanID   uint64  `json:"planId"`
	Snapshot *Policy `json:"snapshot,omitempty"`
	Start    string  `json:"start"`
	End      string  `json:"end"`
	Anchor   string  `json:"anchor"`
}

const (
	QuestionGeneration = "ai_question_generation"
	Courseware         = "ai_courseware"
	PaperImport        = "ai_paper_import"
	Grading            = "ai_grading"
	Scorm              = "scorm"
)

var Features = []string{QuestionGeneration, Courseware, PaperImport, Grading, Scorm}

func Default() Service {
	today := Today()
	return Service{
		Policy: Policy{
			Name:     "自定义",
			Edition:  enums.PlanEditionCustom,
			Enabled:  true,
			Members:  -1,
			Storage:  -1,
			Features: Features,
			Mode:     enums.CreditModeUnlimited,
		},
		Start:  today,
		Anchor: today,
	}
}
func JSON(v any) string      { b, _ := json.Marshal(v); return string(b) }
func Invalid(s string) error { return httpx.NewError(httpx.CodeInvalidParam, s) }
func (p Policy) Validate() error {
	if strings.TrimSpace(p.Name) == "" || p.Members == 0 || p.Members > 1e9 || p.Members < -1 ||
		p.Storage < -1 ||
		p.Storage > 1<<40 ||
		p.Price < 0 ||
		p.Price > 1e9 ||
		p.Months < 0 ||
		p.Months > 120 ||
		!p.Edition.Valid() ||
		(p.Edition == enums.PlanEditionFree && (p.Members < 1 || p.Mode != enums.CreditModeOnce || p.Months != 0 || p.Price != 0)) ||
		(p.Edition == enums.PlanEditionPro && (p.Mode != enums.CreditModeMonthly || p.Months == 0 || p.Members < 1)) ||
		(p.Edition == enums.PlanEditionTrial && (p.Mode != enums.CreditModeOnce || p.Months != 0 || p.Price != 0)) ||
		p.CreditUnits < 0 ||
		p.CreditUnits > 1e15 ||
		!p.Mode.Valid() {
		return Invalid("请检查套餐规格、学员名额和积分配置，专业版须按月发放并设置期限，免费版须长期有效且一次性发放")
	}
	for _, f := range p.Features {
		if !slices.Contains(Features, f) {
			return Invalid("未知增值功能")
		}
	}
	return nil
}

var zone = time.FixedZone("CST", 8*3600)

func Today() string           { return time.Now().In(zone).Format(time.DateOnly) }
func Date(v string) time.Time { t, _ := time.ParseInLocation(time.DateOnly, v, zone); return t }
func (p Service) GraceEnd() string {
	if p.End != "" && p.Edition == enums.PlanEditionPro {
		return Date(p.End).AddDate(0, 0, 7).Format(time.DateOnly)
	}
	return p.End
}
func (p Service) Active() bool {
	d := Today()
	return p.Start <= d && (p.End == "" || p.GraceEnd() >= d)
}
func Load(db *gorm.DB, id uint64, lock bool) (Service, int64, error) {
	var row model.OrganizationEntitlement
	query := db
	if lock {
		query = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := query.Where("organization_id = ?", id).Take(&row).Error
	if err != nil {
		return Service{}, 0, err
	}
	var p Service
	err = json.Unmarshal([]byte(row.Policy), &p)
	if err != nil || p.End == "" || p.GraceEnd() >= Today() ||
		(p.Edition != enums.PlanEditionTrial && p.Edition != enums.PlanEditionPro) {
		return p, row.Version, err
	}
	// 首次访问与定时任务共用行锁，避免与续费竞争。
	if !lock {
		var version int64
		err = db.Transaction(func(tx *gorm.DB) error {
			var e error
			p, version, e = Load(tx, id, true)
			return e
		})
		return p, version, err
	}
	var plan model.Plan
	if err = db.Where("code = ?", "free").Take(&plan).Error; err != nil {
		return p, 0, err
	}
	var free Policy
	if err = json.Unmarshal([]byte(plan.Policy), &free); err != nil {
		return p, 0, err
	}
	next := free.Service(plan.ID, Today())
	if err = SaveService(db, id, row.Version, p, next, "system", "到期转免费版", 0); err != nil {
		return p, 0, err
	}
	_, err = SyncGrants(db, id, next)
	return next, row.Version + 1, err
}

// EnabledMembers 与账单共用同一统计口径，组织管理员也计入启用人数。
func EnabledMembers(db *gorm.DB, id uint64) (int64, error) {
	u := repositories.Use(db).User
	return u.Where(u.OrganizationID.Eq(id), u.UserType.Eq(string(enums.UserTypeUser)), u.Status.Eq(int16(constant.UserStatusEnabled))).
		Count()
}

func CheckLearning(db *gorm.DB, id uint64) error {
	p, _, err := Load(db, id, false)
	if err != nil {
		return err
	}
	if err = p.check(""); err != nil || p.Members < 0 {
		return err
	}
	members, err := EnabledMembers(db, id)
	if err != nil {
		return err
	}
	if members > p.Members {
		return httpx.NewError(httpx.CodeForbidden, "组织启用人数已超出套餐名额，全员暂停学习，请联系组织管理员调整名额")
	}
	return nil
}

func Check(db *gorm.DB, id uint64, f string) error {
	p, _, e := Load(db, id, false)
	if e != nil {
		return e
	}
	return p.check(f)
}

func (p Service) check(f string) error {
	if !p.Active() {
		return httpx.NewError(httpx.CodeForbidden, "组织服务未生效或已到期，请联系管理员")
	}
	if f != "" && !slices.Contains(p.Features, f) {
		return httpx.NewError(httpx.CodeForbidden, "组织未开通此增值功能")
	}
	return nil
}
func Init(db *gorm.DB) error {
	trial := Policy{
		Name:        "专业版试用",
		Code:        "trial",
		Edition:     enums.PlanEditionTrial,
		Enabled:     true,
		Members:     10,
		Storage:     1024,
		Features:    Features,
		Mode:        enums.CreditModeOnce,
		CreditUnits: 100 * Unit,
	}
	free := trial
	free.Name, free.Code, free.Edition, free.Features = "免费版", "free", enums.PlanEditionFree, []string{
		QuestionGeneration,
		Courseware,
		PaperImport,
		Grading,
	}
	plans := []Policy{trial, free}
	for _, t := range []struct{ members, gb, credits, price int64 }{{100, 50, 1000, 1999}, {300, 100, 2000, 3999}, {500, 200, 3000, 5999}, {1000, 500, 5000, 9999}} {
		plans = append(
			plans,
			Policy{
				Name:        fmt.Sprintf("专业版 %d 人", t.members),
				Code:        fmt.Sprintf("pro-%d", t.members),
				Edition:     enums.PlanEditionPro,
				Months:      12,
				Price:       t.price,
				Enabled:     true,
				Members:     t.members,
				Storage:     t.gb * 1024,
				Features:    Features,
				Mode:        enums.CreditModeMonthly,
				CreditUnits: t.credits * Unit,
			},
		)
	}
	plans = append(
		plans,
		Policy{
			Name:     "私有化部署版",
			Code:     "private",
			Edition:  enums.PlanEditionPrivate,
			Members:  -1,
			Storage:  -1,
			Enabled:  true,
			Features: Features,
			Mode:     enums.CreditModeUnlimited,
		},
	)
	for _, p := range plans {
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.Plan{Code: p.Code, Policy: JSON(p), Version: 1}).Error; err != nil {
			return err
		}
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.AIModelRate{Model: "*", InputRate: 100, OutputRate: 100}).Error; err != nil {
		return err
	}
	// Serialize admission across all writers, including imported members and generated files.
	return db.Exec(`
 CREATE OR REPLACE FUNCTION learnify_check_capacity() RETURNS trigger LANGUAGE plpgsql AS $$
 DECLARE p jsonb; cap bigint; used bigint;
 BEGIN
 SELECT policy INTO p FROM organization_entitlement WHERE organization_id=NEW.organization_id FOR UPDATE;
 IF TG_TABLE_NAME='user' THEN
 IF NEW.user_type<>'user' OR NEW.status<>1 THEN RETURN NEW; END IF;
 IF TG_OP='UPDATE' AND OLD.status=1 AND OLD.user_type='user' AND OLD.organization_id=NEW.organization_id THEN RETURN NEW; END IF;
 cap:=(p->>'members')::bigint;
 IF cap>=0 THEN
 SELECT count(*) INTO used FROM "user" WHERE organization_id=NEW.organization_id AND user_type='user' AND status=1;
 IF used>=cap THEN RAISE EXCEPTION 'organization_member_limit'; END IF;
 END IF;
 ELSE
 cap:=(p->>'storageMB')::bigint*1048576;
 IF cap>=0 THEN
 SELECT coalesce(sum(size),0) INTO used FROM attachment WHERE organization_id=NEW.organization_id;
 IF used+NEW.size>cap THEN RAISE EXCEPTION 'organization_storage_limit'; END IF;
 END IF;
 END IF;
 RETURN NEW;
 END $$;
 CREATE OR REPLACE TRIGGER learnify_members BEFORE INSERT OR UPDATE OF status,user_type,organization_id ON "user" FOR EACH ROW EXECUTE FUNCTION learnify_check_capacity();
 CREATE OR REPLACE TRIGGER learnify_storage BEFORE INSERT ON attachment FOR EACH ROW EXECUTE FUNCTION learnify_check_capacity();
 `).Error
}
func Template(tx *gorm.DB, id uint64) (Policy, error) {
	var row model.Plan
	if err := tx.First(&row, id).Error; err != nil {
		return Policy{}, err
	}
	var p Policy
	if e := json.Unmarshal([]byte(row.Policy), &p); e != nil {
		return p, e
	}
	if !p.Enabled {
		return p, Invalid("套餐已停用")
	}
	return p, nil
}
func FromPlan(tx *gorm.DB, plan uint64, start string) (Service, error) {
	base, err := Template(tx, plan)
	if err != nil {
		return Service{}, err
	}
	return base.Service(plan, start), nil
}
func (base Policy) Service(plan uint64, start string) Service {
	p := Service{
		Policy:   base,
		PlanID:   plan,
		Snapshot: &base,
		Start:    start,
		Anchor:   start,
	}
	if p.Edition == enums.PlanEditionTrial {
		p.End = Date(start).AddDate(0, 0, 13).Format(time.DateOnly)
	} else if base.Months > 0 {
		p.End = boundary(Date(start), base.Months).AddDate(0, 0, -1).Format(time.DateOnly)
	}
	return p
}
func Provision(tx *gorm.DB, id, plan uint64) error {
	p := Default()
	if plan != 0 {
		var err error
		p, err = FromPlan(tx, plan, Today())
		if err != nil {
			return err
		}
	}
	if err := tx.Create(&model.OrganizationEntitlement{OrganizationID: id, Policy: JSON(p), Version: 1}).Error; err != nil {
		return err
	}
	if p.Mode == enums.CreditModeUnlimited {
		return nil
	}
	_, err := SyncGrants(tx, id, p)
	return err
}

func SaveService(
	tx *gorm.DB,
	id uint64,
	version int64,
	before, after Service,
	actor, reason string,
	gift int64,
) error {
	if err := tx.Model(&model.OrganizationEntitlement{}).Where("organization_id=?", id).Updates(map[string]any{"policy": JSON(after), "version": version + 1}).Error; err != nil {
		return err
	}
	return tx.Create(
		&model.EntitlementChange{
			OrganizationID: id,
			Actor:          actor,
			Detail: JSON(
				map[string]any{"before": before, "after": after, "reason": reason, "gift": gift},
			),
		},
	).Error
}
