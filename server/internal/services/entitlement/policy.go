package entitlement

import (
	"encoding/json"
	"errors"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/httpx"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Policy struct {
	Name     string   `json:"name"`
	Code     string   `json:"code"`
	Enabled  bool     `json:"enabled"`
	Members  int64    `json:"members"`
	Storage  int64    `json:"storageMB"`
	Features []string `json:"features"`
	Mode     string   `json:"mode"`
	Tokens   int64    `json:"tokens"`
}
type Service struct {
	Policy
	PlanID   uint64  `json:"planId"`
	Snapshot *Policy `json:"snapshot,omitempty"`
	Trial    bool    `json:"trial"`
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
	return Service{
		Policy: Policy{
			Name:     "自定义",
			Enabled:  true,
			Members:  -1,
			Storage:  -1,
			Features: Features,
			Mode:     "unlimited",
		},
		Start:  "1970-01-01",
		Anchor: "1970-01-01",
	}
}
func JSON(v any) string      { b, _ := json.Marshal(v); return string(b) }
func Invalid(s string) error { return httpx.NewError(httpx.CodeInvalidParam, s) }
func (p Policy) Validate() error {
	if strings.TrimSpace(p.Name) == "" || p.Members == 0 || p.Members < -1 || p.Storage < -1 ||
		p.Storage > 1<<40 ||
		p.Tokens < 0 ||
		p.Tokens > 1e15 ||
		!slices.Contains([]string{"once", "monthly", "unlimited"}, p.Mode) {
		return Invalid("请检查套餐名称、成员、空间及 Token 配置")
	}
	for _, f := range p.Features {
		if !slices.Contains(Features, f) {
			return Invalid("未知增值功能")
		}
	}
	return nil
}

var zone = time.FixedZone("CST", 8*3600)

func Today() string            { return time.Now().In(zone).Format(time.DateOnly) }
func Date(v string) time.Time  { t, _ := time.ParseInLocation(time.DateOnly, v, zone); return t }
func (p Service) Active() bool { d := Today(); return p.Start <= d && (p.End == "" || p.End >= d) }
func Load(db *gorm.DB, id uint64, lock bool) (Service, int64, error) {
	var row model.OrganizationEntitlement
	if lock {
		db = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := db.Where("organization_id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if db.Dialector.Name() == "postgres" {
			return Service{}, 0, gorm.ErrRecordNotFound
		}
		return Default(), 0, nil
	}
	if err != nil {
		return Service{}, 0, err
	}
	var p Service
	err = json.Unmarshal([]byte(row.Policy), &p)
	return p, row.Version, err
}
func Check(db *gorm.DB, id uint64, f string) error {
	p, _, e := Load(db, id, false)
	if e != nil {
		return e
	}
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
		Name:     "试用版",
		Code:     "trial",
		Enabled:  true,
		Members:  10,
		Storage:  1024,
		Features: Features,
		Mode:     "once",
		Tokens:   1000000,
	}
	if e := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.Plan{Code: "trial", Policy: JSON(trial), Version: 1}).Error; e != nil {
		return e
	}
	if e := db.Exec("INSERT INTO organization_entitlement(organization_id,policy,version,updated_at) SELECT id,?::jsonb,1,now() FROM organization ON CONFLICT DO NOTHING", JSON(Default())).Error; e != nil {
		return e
	}
	// Serialize admission across all writers, including imported members and generated files.
	return db.Exec(`
 CREATE OR REPLACE FUNCTION learnify_check_capacity() RETURNS trigger LANGUAGE plpgsql AS $$
 DECLARE p jsonb; cap bigint; used bigint;
 BEGIN
 SELECT policy INTO p FROM organization_entitlement WHERE organization_id=NEW.organization_id FOR UPDATE;
 IF TG_TABLE_NAME='user' THEN
 IF NEW.user_type='admin' THEN RETURN NEW; END IF;
 cap:=(p->>'members')::bigint;
 IF cap>=0 THEN
 SELECT count(*) INTO used FROM "user" WHERE organization_id=NEW.organization_id AND user_type='user';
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
 CREATE OR REPLACE TRIGGER learnify_members BEFORE INSERT ON "user" FOR EACH ROW EXECUTE FUNCTION learnify_check_capacity();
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
func Provision(tx *gorm.DB, id, plan uint64) error {
	p := Default()
	if plan != 0 {
		base, e := Template(tx, plan)
		if e != nil {
			return e
		}
		p = Service{
			Policy:   base,
			PlanID:   plan,
			Snapshot: &base,
			Start:    Today(),
			Anchor:   Today(),
			Trial:    base.Code == "trial",
		}
		if p.Trial {
			p.End = Date(p.Start).AddDate(0, 0, 13).Format(time.DateOnly)
		}
	}
	return tx.Create(
		&model.OrganizationEntitlement{OrganizationID: id, Policy: JSON(p), Version: 1},
	).Error
}
