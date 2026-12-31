package services

import (
	"strings"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"gorm.io/gen"
	"gorm.io/gorm/clause"
)

var PracticeService = &practiceService{}

type practiceService struct{}

func (*practiceService) practiceUsers(s *Scope) repositories.IUserDo {
	u := s.Q.User
	return u.Where(u.UserType.Eq("user"), u.Status.Eq(1))
}

func (*practiceService) audiencePeople(
	s *Scope,
	page dto.PageQuery,
	keyword string,
) ([]*model.User, int64, error) {
	u := s.Q.User
	query := PracticeService.practiceUsers(s)
	if keyword != "" {
		query = query.Where(
			u.Where(repositories.SearchContains(u.DisplayName, keyword)).
				Or(repositories.SearchContains(u.Username, keyword)),
		)
	}
	return query.Order(u.DisplayName, u.ID).FindByPage(page.Offset(), page.PageSize)
}

func (*practiceService) People(
	s *Scope,
	page dto.PageQuery,
	keyword string,
) (dto.PageResult[dto.PracticeAudiencePerson], error) {
	rows, total, err := PracticeService.audiencePeople(s, page, keyword)
	out := make([]dto.PracticeAudiencePerson, 0, len(rows))
	for _, r := range rows {
		name := r.DisplayName
		if name == "" {
			name = r.UsernameText()
		}
		out = append(out, dto.PracticeAudiencePerson{
			PracticePerson: dto.PracticePerson{ID: r.ID, Name: name},
			DepartmentID:   r.DepartmentID,
		})
	}
	return dto.NewPageResult(out, total), err
}

func (*practiceService) saveAudience(s *Scope, id uint64, in dto.Audience) error {
	a, u, d := s.Q.PracticeAudience, s.Q.User, s.Q.Department
	rows := []*model.PracticeAudience{}
	for _, uid := range in.Users {
		if _, err := PracticeService.practiceUsers(s).Where(u.ID.Eq(uid)).First(); err != nil {
			return invalid("请选择本组织的启用人员")
		}
		rows = append(
			rows,
			&model.PracticeAudience{
				PracticeID: id,
				TargetType: "user",
				UserID:     ptr(uid),
				CreatedBy:  s.User,
			},
		)
	}
	for _, did := range in.Departments {
		if _, err := d.Where(d.ID.Eq(did)).First(); err != nil {
			return err
		}
		rows = append(
			rows,
			&model.PracticeAudience{
				PracticeID:   id,
				TargetType:   "department",
				DepartmentID: ptr(did),
				CreatedBy:    s.User,
			},
		)
	}
	if in.All {
		rows = append(
			rows,
			&model.PracticeAudience{PracticeID: id, TargetType: "all", CreatedBy: s.User},
		)
	}
	if len(rows) == 0 {
		return nil
	}
	return a.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(rows, 100)
}

func (*practiceService) Save(s *Scope, id uint64, in dto.PracticeInput) (uint64, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return 0, invalid("请填写练习名称")
	}
	if in.Publish &&
		(len(in.QuestionIDs) == 0 || (!in.Audience.All && len(in.Audience.Users)+len(in.Audience.Departments) == 0)) {
		return 0, invalid("发布前请选择题目和参与范围")
	}
	questionIDs := make([]string, 0, len(in.QuestionIDs))
	for _, raw := range in.QuestionIDs {
		id, err := httpx.ParseUUID(raw)
		if err != nil {
			return 0, err
		}
		questionIDs = append(questionIDs, id)
	}
	err := s.Tx(func(tx *Scope) error {
		p, it, a, q := tx.Q.Practice, tx.Q.PracticeItem, tx.Q.PracticeAudience, tx.Q.Question
		now := time.Now()

		row := &model.Practice{
			Title:       title,
			Description: in.Description,
			CreatedBy:   s.User,
			DeadlineAt:  in.DeadlineAt,
		}
		if in.AllowStudy != nil {
			row.AllowStudy = *in.AllowStudy
		}
		if in.Publish {
			row.PublishedAt = &now
		}
		if id == 0 {
			if err := p.Create(row); err != nil {
				return err
			}
			id = row.ID
		} else {
			old, err := p.Clauses(lock).Where(p.ID.Eq(id)).First()
			if err != nil {
				return err
			}
			if in.AllowStudy == nil {
				row.AllowStudy = old.AllowStudy
			}
			if old.PublishedAt != nil {
				row.PublishedAt = old.PublishedAt
				if len(in.QuestionIDs) == 0 || (!in.Audience.All && len(in.Audience.Users)+len(in.Audience.Departments) == 0) {
					return invalid("请选择题目和参与范围")
				}
			}
			if in.UpdatedAt == nil || !old.UpdatedAt.Equal(*in.UpdatedAt) {
				return conflict("练习已更新，请重新打开")
			}
			if _, err = p.Where(p.ID.Eq(id)).Select(p.Title, p.Description, p.AllowStudy, p.DeadlineAt, p.PublishedAt, p.UpdatedAt).Updates(row); err != nil {
				return err
			}

			if _, err = a.Where(a.PracticeID.Eq(id)).Delete(); err != nil {
				return err
			}
		}
		row.ID = id
		if row.PublishedAt != nil && in.DeadlineAt != nil &&
			!in.DeadlineAt.After(*row.PublishedAt) {
			return invalid("截止时间须晚于发布时间")
		}
		existing, err := it.Where(it.PracticeID.Eq(id)).Find()
		if err != nil {
			return err
		}
		g, ans := tx.Q.PracticeProgress, tx.Q.PracticeAnswer
		progresses, err := g.Where(g.PracticeID.Eq(id)).Find()
		if err != nil {
			return err
		}
		for _, progress := range progresses {
			if progress.CompletedAt != nil && progress.FirstCompletedAt == nil {
				if err := PracticeService.rememberFirstPracticeCompletion(tx, row, progress, *progress.CompletedAt); err != nil {
					return err
				}
			}
		}
		byQuestion := map[string]*model.PracticeItem{}
		for _, item := range existing {
			byQuestion[item.QuestionID] = item
			// Free positive positions before reordering to preserve the unique index.
			if _, err := it.Where(it.ID.Eq(item.ID)).UpdateSimple(it.Position.Value(-item.Position)); err != nil {
				return err
			}
		}
		if len(questionIDs) > 0 {
			questions, err := q.Clauses(clause.Locking{Strength: "SHARE"}).
				Select(q.ID).
				Where(q.ID.In(questionIDs...)).
				Order(q.ID).
				Find()
			if err != nil {
				return err
			}
			if len(questions) != len(questionIDs) {
				return invalid("题目无效或重复")
			}
			items := make([]*model.PracticeItem, 0, len(questionIDs))
			for n, qid := range questionIDs {
				if item := byQuestion[qid]; item != nil {
					if _, err := it.Where(it.ID.Eq(item.ID)).UpdateSimple(it.Position.Value(n + 1)); err != nil {
						return err
					}
				} else {
					items = append(items, &model.PracticeItem{PracticeID: id, QuestionID: qid, Position: n + 1})
				}
			}
			if len(items) > 0 {
				if err := it.CreateInBatches(items, 100); err != nil {
					return err
				}
			}
		}
		if _, err := it.Where(it.PracticeID.Eq(id), it.Position.Lt(0)).Delete(); err != nil {
			return err
		}
		for _, progress := range progresses {
			done, err := ans.Where(ans.ProgressID.Eq(progress.ID), ans.AttemptNo.Eq(1), gen.Exists(it.Where(it.ID.EqCol(ans.PracticeItemID)))).
				Count()
			if err != nil {
				return err
			}
			if done < int64(len(questionIDs)) {
				if _, err := g.Where(g.ID.Eq(progress.ID)).UpdateSimple(g.CompletedAt.Null()); err != nil {
					return err
				}
			} else if progress.CompletedAt == nil {
				if err := PracticeService.completePracticeRound(tx, row, progress, now); err != nil {
					return err
				}
			}
		}
		return PracticeService.saveAudience(tx, id, in.Audience)
	})
	return id, err
}

func (*practiceService) Invite(s *Scope, id uint64, in dto.Audience) error {
	return s.Tx(func(tx *Scope) error {
		p := tx.Q.Practice
		row, err := p.Clauses(lock).Where(p.ID.Eq(id), p.PublishedAt.IsNotNull()).First()
		if err != nil {
			return err
		}
		if expired(row) {
			return conflict("练习已截止")
		}
		return PracticeService.saveAudience(tx, id, in)
	})
}

func expired(
	p *model.Practice,
) bool {
	return p.DeadlineAt != nil && !time.Now().Before(*p.DeadlineAt)
}

func (*practiceService) audienceFor(s *Scope, u *model.User) repositories.IPracticeAudienceDo {
	a := s.Q.PracticeAudience
	match := a.Where(a.TargetType.Eq("all")).Or(a.UserID.Eq(u.ID))
	if u.DepartmentID != nil {
		match = match.Or(a.DepartmentID.Eq(*u.DepartmentID))
	}
	return a.Where(match)
}

func (*practiceService) summarizePractice(
	s *Scope,
	p *model.Practice,
	progress *model.PracticeProgress,
	eligible bool,
) (dto.PracticeSummary, error) {
	it, answer := s.Q.PracticeItem, s.Q.PracticeAnswer
	out := practiceSummary(p)
	out.CanAnswer = eligible && !expired(p)
	var err error
	out.Count, err = it.Where(it.PracticeID.Eq(p.ID)).Count()
	if err != nil || progress == nil {
		return out, err
	}
	out.Started = true
	out.Completed = progress.CompletedAt != nil
	attempts := answer.Where(
		answer.ProgressID.Eq(progress.ID),
		answer.AttemptNo.Eq(1),
		gen.Exists(it.Where(it.ID.EqCol(answer.PracticeItemID))),
	)
	out.Answered, err = attempts.Count()
	if err != nil {
		return out, err
	}
	out.Correct, err = attempts.Where(answer.IsCorrect.Is(true)).Count()
	return out, err
}

func (*practiceService) practiceAccess(
	s *Scope,
	id uint64,
) (*model.Practice, *model.PracticeProgress, bool, error) {
	p, g, u, a := s.Q.Practice, s.Q.PracticeProgress, s.Q.User, s.Q.PracticeAudience
	user, err := PracticeService.practiceUsers(s).Where(u.ID.Eq(s.User)).First()
	if err != nil {
		return nil, nil, false, err
	}
	row, err := p.Where(p.ID.Eq(id), p.PublishedAt.IsNotNull()).First()
	if err != nil {
		return nil, nil, false, err
	}
	count, err := PracticeService.audienceFor(s, user).Where(a.PracticeID.Eq(id)).Count()
	if err != nil {
		return nil, nil, false, err
	}
	progress, err := g.Where(g.PracticeID.Eq(id), g.UserID.Eq(s.User)).First()
	if missing(err) && count > 0 {
		progress = nil
		err = nil
	}
	return row, progress, count > 0, err
}

func (*practiceService) List(
	s *Scope,
	page dto.PageQuery,
	learner bool,
) (dto.PageResult[dto.PracticeSummary], error) {
	return PracticeService.practiceList(s, page, learner, "")
}

func (*practiceService) LearnerList(
	s *Scope,
	page dto.PageQuery,
	group dto.LearnerTaskGroup,
) (dto.PageResult[dto.PracticeSummary], error) {
	return PracticeService.practiceList(s, page, true, group)
}

func (*practiceService) practiceList(
	s *Scope,
	page dto.PageQuery,
	learner bool,
	group dto.LearnerTaskGroup,
) (dto.PageResult[dto.PracticeSummary], error) {
	p, g, a, u := s.Q.Practice, s.Q.PracticeProgress, s.Q.PracticeAudience, s.Q.User
	now := time.Now()
	query := p.Where()
	var empty dto.PageResult[dto.PracticeSummary]
	var user *model.User
	var err error
	if learner {
		user, err = PracticeService.practiceUsers(s).Where(u.ID.Eq(s.User)).First()
		if err != nil {
			return empty, err
		}
		scope := PracticeService.audienceFor(s, user).Where(a.PracticeID.EqCol(p.ID))
		history := g.Where(g.PracticeID.EqCol(p.ID), g.UserID.Eq(s.User))
		query = query.Where(
			p.PublishedAt.IsNotNull(),
			p.Where(gen.Exists(scope)).Or(gen.Exists(history)),
		)
		active := p.Where(gen.Exists(scope),
			gen.Exists(history.Where(g.CompletedAt.IsNull())),
			p.Where(p.DeadlineAt.IsNull()).Or(p.DeadlineAt.Gt(now)))
		switch group {
		case homePracticeGroup:
			// Include eligible practices that have no progress row yet.
			completed := g.Where(
				g.PracticeID.EqCol(p.ID),
				g.UserID.Eq(s.User),
				g.CompletedAt.IsNotNull(),
			)
			query = query.Where(
				gen.Exists(scope),
				p.Not(gen.Exists(completed)),
				p.Where(p.DeadlineAt.IsNull()).Or(p.DeadlineAt.Gt(now)),
			).Order(p.DeadlineAt.IsNull(), p.DeadlineAt, p.ID)
		case dto.LearnerTaskActive:
			query = query.Where(active).Order(p.DeadlineAt.Asc())
		case dto.LearnerTaskOther:
			query = query.Not(active)
		}
	}
	rows, total, err := query.Order(p.ID.Desc()).FindByPage(page.Offset(), page.PageSize)
	if err != nil {
		return empty, err
	}
	out := make([]dto.PracticeSummary, 0, len(rows))
	if len(rows) == 0 {
		return dto.NewPageResult(out, total), nil
	}
	ids := make([]uint64, 0, len(rows))
	byID := map[uint64]*dto.PracticeSummary{}
	for _, row := range rows {
		ids = append(ids, row.ID)
		out = append(out, practiceSummary(row))
		byID[row.ID] = &out[len(out)-1]
	}
	it := s.Q.PracticeItem
	var counts []struct {
		PracticeID uint64
		Count      int64
	}
	if err := it.Where(it.PracticeID.In(ids...)).Select(it.PracticeID, it.ID.Count().As("count")).Group(it.PracticeID).Scan(&counts); err != nil {
		return empty, err
	}
	for _, r := range counts {
		byID[r.PracticeID].Count = r.Count
	}
	if learner {
		rules, err := PracticeService.audienceFor(s, user).
			Where(a.PracticeID.In(ids...)).
			Select(a.PracticeID).
			Distinct(a.PracticeID).
			Find()
		if err != nil {
			return empty, err
		}
		for _, rule := range rules {
			summary := byID[rule.PracticeID]
			summary.CanAnswer = summary.DeadlineAt == nil || summary.DeadlineAt.After(now)
		}
		progress, err := g.Where(g.UserID.Eq(s.User), g.PracticeID.In(ids...)).Find()
		if err != nil {
			return empty, err
		}
		progressIDs := make([]uint64, 0, len(progress))
		sessions := map[uint64]*dto.PracticeSummary{}
		for _, r := range progress {
			summary := byID[r.PracticeID]
			summary.Started = true
			summary.Completed = r.CompletedAt != nil
			sessions[r.ID] = summary
			progressIDs = append(progressIDs, r.ID)
		}
		if len(progressIDs) > 0 {
			ans := s.Q.PracticeAnswer
			var totals []struct {
				ProgressID uint64
				IsCorrect  *bool
				Count      int64
			}
			if err := ans.Where(ans.ProgressID.In(progressIDs...), ans.AttemptNo.Eq(1), gen.Exists(it.Where(it.ID.EqCol(ans.PracticeItemID)))).Select(ans.ProgressID, ans.IsCorrect, ans.ID.Count().As("count")).Group(ans.ProgressID, ans.IsCorrect).Scan(&totals); err != nil {
				return empty, err
			}
			for _, t := range totals {
				summary := sessions[t.ProgressID]
				summary.Answered += t.Count
				if t.IsCorrect != nil && *t.IsCorrect {
					summary.Correct = t.Count
				}
			}
		}
	}
	return dto.NewPageResult(out, total), nil
}

func practiceSummary(p *model.Practice) dto.PracticeSummary {
	return dto.PracticeSummary{
		ID:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		AllowStudy:  p.AllowStudy,
		DeadlineAt:  p.DeadlineAt,
		PublishedAt: p.PublishedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

// Correlated eligibility and first-attempt aggregates keep historical participants
// visible after a transfer without materializing a per-user invitation table.
func (*practiceService) Roster(
	s *Scope,
	id uint64,
	page dto.PageQuery,
) (dto.PracticeRoster, error) {
	var out dto.PracticeRoster
	p := s.Q.Practice
	if _, err := p.Where(p.ID.Eq(id)).First(); err != nil {
		return out, err
	}
	if err := PracticeService.practiceCounts(s, id, &out); err != nil {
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

func (*practiceService) practiceCounts(s *Scope, id uint64, out *dto.PracticeRoster) error {
	org := tenant.ID(s.DB)
	return s.DB.Raw(practiceMembers+`SELECT count(*) AS total, count(*) FILTER (WHERE eligible) AS eligible,
 count(*) FILTER (WHERE eligible AND started_at IS NULL) AS not_started,
 count(*) FILTER (WHERE eligible AND started_at IS NOT NULL AND first_completed_at IS NULL AND completed_at IS NULL) AS in_progress,
 count(*) FILTER (WHERE eligible AND (first_completed_at IS NOT NULL OR completed_at IS NOT NULL)) AS completed FROM members WHERE eligible OR progress_id IS NOT NULL`, id, id, org).
		Row().
		Scan(&out.Total, &out.Eligible, &out.NotStarted, &out.InProgress, &out.Completed)
}
