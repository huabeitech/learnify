package services

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/certificate"
	"learnify/server/internal/pkg/dto"
)

type CertificateRuleInput struct {
	CertificateID uint64   `json:"certificateId"`
	Enabled       bool     `json:"enabled"`
	Sources       []string `json:"sources"`
}
type RuleFilter struct{ Keyword, Kind, Status, Certificate, Source string }
type CertificateRuleView struct {
	ID                 uint64    `json:"id"`
	CertificateID      uint64    `json:"certificateId"`
	CertificateName    string    `json:"certificateName"`
	CertificateEnabled bool      `json:"certificateEnabled"`
	Source             string    `json:"source"`
	Title              string    `json:"title"`
	Condition          string    `json:"condition"`
	Enabled            bool      `json:"enabled"`
	EffectiveAt        time.Time `json:"effectiveAt"`
}

func (*certificateService) Rules(
	s *Scope,
	page dto.PageQuery,
	f RuleFilter,
) (dto.PageResult[CertificateRuleView], error) {
	out := dto.NewPageResult([]CertificateRuleView{}, 0)
	r, c := s.Q.CertificateRule, s.Q.Certificate
	q := r.Where()
	if f.Certificate != "" {
		id, err := strconv.ParseUint(f.Certificate, 10, 64)
		if err != nil || id == 0 {
			return out, invalid("证书无效")
		}
		q = q.Where(r.CertificateID.Eq(id))
	}
	if f.Source != "" {
		q = q.Where(r.Source.Eq(f.Source))
	}
	switch f.Kind {
	case "":
	case "course", "exam":
		q = q.Where(r.Source.Like(f.Kind + ":%"))
	default:
		return out, invalid("来源类型无效")
	}
	switch f.Status {
	case "":
	case "enabled", "disabled":
		q = q.Where(r.Enabled.Is(f.Status == "enabled"))
	default:
		return out, invalid("规则状态无效")
	}
	options, err := CertificateService.Options(s, false)
	if err != nil {
		return out, err
	}
	sources := map[string]Option{}
	var matches []string
	for _, o := range options.Sources {
		sources[o.ID] = o
		if strings.Contains(strings.ToLower(o.Name), strings.ToLower(f.Keyword)) {
			matches = append(matches, o.ID)
		}
	}
	if f.Keyword != "" {
		if len(matches) == 0 {
			return out, nil
		}
		q = q.Where(r.Source.In(matches...))
	}
	out.Total, err = q.Count()
	if err != nil || out.Total == 0 {
		return out, err
	}
	rows, err := q.Order(r.ID.Desc()).Offset(page.Offset()).Limit(page.PageSize).Find()
	if err != nil || len(rows) == 0 {
		return out, err
	}
	var ids []uint64
	for _, row := range rows {
		ids = append(ids, row.CertificateID)
	}
	defs, err := c.Select(c.ID, c.Name, c.Enabled).Where(c.ID.In(ids...)).Find()
	if err != nil {
		return out, err
	}
	names := map[uint64]*model.Certificate{}
	for _, def := range defs {
		names[def.ID] = def
	}
	for _, v := range rows {
		o := sources[v.Source]
		_, title, _ := strings.Cut(o.Name, " · ")
		if title == "" {
			title = "来源已不可用"
		}
		def := names[v.CertificateID]
		if def == nil {
			continue
		}
		out.Items = append(
			out.Items,
			CertificateRuleView{
				ID:                 v.ID,
				Source:             v.Source,
				Title:              title,
				Condition:          o.Condition,
				CertificateID:      def.ID,
				CertificateName:    def.Name,
				CertificateEnabled: def.Enabled,
				Enabled:            v.Enabled,
				EffectiveAt:        v.EffectiveAt,
			},
		)
	}
	return out, nil
}

// Sources are immutable after creation. A batch creates independent rules atomically.
func (*certificateService) SaveRules(
	s *Scope,
	id uint64,
	in CertificateRuleInput,
) ([]uint64, error) {
	if in.CertificateID == 0 || len(in.Sources) == 0 || len(in.Sources) > 100 ||
		id != 0 && len(in.Sources) != 1 {
		return nil, invalid("请选择证书和发放来源，单批最多 100 项")
	}
	var ids []uint64
	err := s.Tx(func(tx *Scope) error {
		if err := lockOrganizationTreeWrites(tx); err != nil {
			return err
		}
		r, c := tx.Q.CertificateRule, tx.Q.Certificate
		def, err := c.Clauses(lock).Where(c.ID.Eq(in.CertificateID)).First()
		if err != nil {
			return err
		}
		var design certificate.Design
		if err = json.Unmarshal([]byte(def.Design), &design); err != nil {
			return err
		}
		now := time.Now()
		for _, source := range in.Sources {
			if id == 0 {
				if !def.Enabled {
					return conflict("请先启用证书")
				}
				if err = CertificateService.validateSource(tx, source, design.Text()); err != nil {
					return err
				}
				n, err := r.Where(r.Source.Eq(source)).Count()
				if err != nil {
					return err
				}
				if n != 0 {
					return conflict("来源已有规则，请编辑现有规则")
				}
				row := model.CertificateRule{
					CertificateID: def.ID,
					Source:        source,
					Enabled:       in.Enabled,
					CreatedBy:     tx.User,
					UpdatedBy:     tx.User,
					EffectiveAt:   now,
				}
				if err = r.Create(&row); err != nil {
					return err
				}
				ids = append(ids, row.ID)
				continue
			}
			old, err := r.Clauses(lock).Where(r.ID.Eq(id)).First()
			if err != nil {
				return err
			}
			if old.Source != source {
				return invalid("不能更改已有规则的来源")
			}
			start := old.EffectiveAt
			if old.CertificateID != def.ID || !old.Enabled && in.Enabled {
				if !def.Enabled {
					return conflict("请先启用证书")
				}
				if err = CertificateService.validateSource(tx, source, design.Text()); err != nil {
					return err
				}
				start = now
			}
			if _, err = r.Where(r.ID.Eq(id)).UpdateSimple(r.CertificateID.Value(def.ID), r.Enabled.Value(in.Enabled), r.EffectiveAt.Value(start), r.UpdatedBy.Value(tx.User)); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}
func (*certificateService) DeleteRule(s *Scope, id uint64) error {
	r := s.Q.CertificateRule
	res, err := r.Where(r.ID.Eq(id)).Delete()
	if err == nil && res.RowsAffected == 0 {
		return conflict("规则不存在或已删除")
	}
	return err
}
