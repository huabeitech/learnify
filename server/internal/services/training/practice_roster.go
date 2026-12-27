package training

import (
	"time"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/tenant"
)

// Correlated eligibility and first-attempt aggregates keep historical participants
// visible after a transfer without materializing a per-user invitation table.
func (*trainingService) PracticeRoster(
	s *Scope,
	id uint64,
	page dto.PageQuery,
) (dto.PracticeRoster, error) {
	var out dto.PracticeRoster
	p := s.Q.Practice
	if _, err := p.Where(p.ID.Eq(id)).First(); err != nil {
		return out, err
	}
	if err := s.practiceCounts(id, &out); err != nil {
		return out, err
	}
	org := tenant.ID(s.DB)
	var membersPage []struct {
		dto.PracticeMember
		FirstCompletedAt *time.Time
	}
	err := s.DB.Raw(practiceMembers+`SELECT m.id,m.name,m.eligible,m.started_at,m.completed_at,m.first_completed_at,
 CASE WHEN m.first_completed_at IS NOT NULL THEN m.first_completed_count - m.first_completed_essay_count
 ELSE (SELECT count(*) FROM practice_answer a WHERE a.progress_id=m.progress_id AND a.attempt_no=1 AND a.is_correct IS NOT NULL
 AND EXISTS (SELECT 1 FROM practice_item i WHERE i.id=a.practice_item_id AND i.organization_id=a.organization_id)) END AS objective_count,
 CASE WHEN m.first_completed_at IS NOT NULL THEN m.first_completed_count ELSE (SELECT count(*) FROM practice_answer a WHERE a.progress_id=m.progress_id AND a.attempt_no=1 AND EXISTS (SELECT 1 FROM practice_item i WHERE i.id=a.practice_item_id AND i.organization_id=a.organization_id)) END AS answered,
 CASE WHEN m.first_completed_at IS NOT NULL THEN m.first_completed_correct ELSE (SELECT count(*) FROM practice_answer a WHERE a.progress_id=m.progress_id AND a.attempt_no=1 AND EXISTS (SELECT 1 FROM practice_item i WHERE i.id=a.practice_item_id AND i.organization_id=a.organization_id) AND a.is_correct) END AS correct
 FROM members m WHERE eligible OR progress_id IS NOT NULL ORDER BY name,id LIMIT ? OFFSET ?`, id, id, org, page.PageSize, page.Offset()).
		Scan(&membersPage).
		Error
	if err != nil {
		return out, err
	}
	out.Items = make([]dto.PracticeMember, 0, len(membersPage))
	for _, record := range membersPage {
		member := record.PracticeMember
		if record.FirstCompletedAt != nil {
			member.CompletedAt = record.FirstCompletedAt
		}
		out.Items = append(out.Items, member)
	}
	return out, nil
}

const practiceMembers = ` WITH members AS (
 SELECT u.id,coalesce(nullif(u.display_name,''),u.username) AS name,g.id AS progress_id,
 g.started_at,g.completed_at,
 g.first_completed_at,g.first_completed_count,g.first_completed_correct,g.first_completed_essay_count,
 (u.status=1 AND EXISTS(SELECT 1 FROM practice_audience a WHERE a.organization_id=u.organization_id AND a.practice_id=? AND
 (a.target_type='all' OR a.user_id=u.id OR a.department_id=u.department_id))) AS eligible
 FROM "user" u LEFT JOIN practice_progress g ON g.practice_id=? AND g.user_id=u.id AND g.organization_id=u.organization_id
 WHERE u.organization_id=? AND u.user_type='user') `

func (s *Scope) practiceCounts(id uint64, out *dto.PracticeRoster) error {
	org := tenant.ID(s.DB)
	return s.DB.Raw(practiceMembers+`SELECT count(*) AS total, count(*) FILTER (WHERE eligible) AS eligible,
 count(*) FILTER (WHERE eligible AND started_at IS NULL) AS not_started,
 count(*) FILTER (WHERE eligible AND started_at IS NOT NULL AND first_completed_at IS NULL AND completed_at IS NULL) AS in_progress,
 count(*) FILTER (WHERE eligible AND (first_completed_at IS NOT NULL OR completed_at IS NOT NULL)) AS completed FROM members WHERE eligible OR progress_id IS NOT NULL`, id, id, org).
		Row().
		Scan(&out.Total, &out.Eligible, &out.NotStarted, &out.InProgress, &out.Completed)
}
