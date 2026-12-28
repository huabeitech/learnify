package services

import (
	"database/sql"
	"strings"
	"time"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/repositories"

	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm"
)

func (*practiceService) Records(
	s *Scope,
	page dto.PageQuery,
	keyword string,
	status dto.PracticeRecordStatus,
) (dto.PageResult[dto.PracticeRecord], error) {
	var result dto.PageResult[dto.PracticeRecord]
	// A restart updates the round and clears answers together. Read the page and its
	// aggregates from one snapshot so a concurrent restart cannot mix two rounds.
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var err error
		result, err = PracticeService.practiceRecords(
			NewScope(tx, s.User),
			page,
			strings.TrimSpace(keyword),
			status,
		)
		return err
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return result, err
}

func (*practiceService) practiceRecords(
	s *Scope,
	page dto.PageQuery,
	keyword string,
	status dto.PracticeRecordStatus,
) (dto.PageResult[dto.PracticeRecord], error) {
	var empty dto.PageResult[dto.PracticeRecord]
	p, g, a, u := s.Q.Practice, s.Q.PracticeProgress, s.Q.PracticeAudience, s.Q.User
	ans, it := s.Q.PracticeAnswer, s.Q.PracticeItem

	user, err := PracticeService.practiceUsers(s).Where(u.ID.Eq(s.User)).First()
	if err != nil {
		return empty, err
	}
	eligible := gen.Exists(PracticeService.audienceFor(s, user).Where(a.PracticeID.EqCol(p.ID)))
	now := time.Now()
	query := g.Join(p, p.ID.EqCol(g.PracticeID), p.OrganizationID.EqCol(g.OrganizationID)).
		Where(g.UserID.Eq(s.User), p.PublishedAt.IsNotNull())
	if keyword != "" {
		query = query.Where(repositories.SearchContains(p.Title, keyword))
	}
	switch status {
	case dto.PracticeRecordCompleted:
		query = query.Where(g.CompletedAt.IsNotNull())
	case dto.PracticeRecordActive:
		query = query.Where(g.CompletedAt.IsNull(), eligible,
			g.Where(p.DeadlineAt.IsNull()).Or(p.DeadlineAt.Gt(now)))
	case dto.PracticeRecordStopped:
		query = query.Where(g.CompletedAt.IsNull(),
			g.Where(p.DeadlineAt.Lte(now)).Or(g.Not(eligible)))
	}
	total, err := query.Count()
	if err != nil {
		return empty, err
	}
	records := make([]dto.PracticeRecord, 0)
	if total == 0 || int64(page.Offset()) >= total {
		return dto.NewPageResult(records, total), nil
	}

	// Answers are stored only for the current round. Use COALESCE for a stable
	// placement when the learner has started or restarted but hasn't submitted.
	latest := ans.Where(ans.ProgressID.EqCol(g.ID), ans.OrganizationID.EqCol(g.OrganizationID)).
		Select(ans.ID).Order(ans.SubmittedAt.Desc(), ans.ID.Desc()).Limit(1)
	activity := field.NewUnsafeFieldRaw(
		"COALESCE(?, ?)",
		ans.SubmittedAt.RawExpr(),
		g.StartedAt.RawExpr(),
	)

	var rows []struct {
		ID             uint64
		Title          string
		DeadlineAt     *time.Time
		StartedAt      time.Time
		ProgressID     uint64
		Round          int
		CompletedAt    *time.Time
		LastAnsweredAt *time.Time
	}
	err = query.LeftJoin(ans, g.Columns(ans.ID).In(latest)).
		Select(p.ID, p.Title, p.DeadlineAt, g.StartedAt, g.ID.As("progress_id"), g.Round, g.CompletedAt,
			ans.SubmittedAt.As("last_answered_at")).
		Order(activity.Desc(), p.ID.Desc()).Offset(page.Offset()).Limit(page.PageSize).Scan(&rows)
	if err != nil {
		return empty, err
	}

	ids, progressIDs := make([]uint64, 0, len(rows)), make([]uint64, 0, len(rows))
	indexByID, indexByProgress := make(map[uint64]int, len(rows)), make(map[uint64]int, len(rows))
	records = make([]dto.PracticeRecord, len(rows))
	for i, row := range rows {
		ids = append(ids, row.ID)
		progressIDs = append(progressIDs, row.ProgressID)
		indexByID[row.ID], indexByProgress[row.ProgressID] = i, i
		records[i] = dto.PracticeRecord{
			ID: row.ID, Title: row.Title, Round: row.Round, StartedAt: row.StartedAt, LastAnsweredAt: row.LastAnsweredAt,
			Completed: row.CompletedAt != nil, Expired: row.DeadlineAt != nil && !row.DeadlineAt.After(now),
		}
	}
	rules, err := PracticeService.audienceFor(s, user).
		Where(a.PracticeID.In(ids...)).
		Distinct(a.PracticeID).
		Find()
	if err != nil {
		return empty, err
	}
	for _, rule := range rules {
		record := &records[indexByID[rule.PracticeID]]
		record.CanAnswer = !record.Expired
	}

	var counts []struct {
		PracticeID uint64
		Count      int64
	}
	err = it.Where(it.PracticeID.In(ids...)).Select(it.PracticeID, it.ID.Count().As("count")).
		Group(it.PracticeID).Scan(&counts)
	if err != nil {
		return empty, err
	}
	for _, count := range counts {
		records[indexByID[count.PracticeID]].Count = count.Count
	}

	var attempts []struct {
		ProgressID uint64
		IsCorrect  *bool
		Count      int64
	}
	err = ans.Where(ans.ProgressID.In(progressIDs...), ans.AttemptNo.Eq(1),
		gen.Exists(it.Where(it.ID.EqCol(ans.PracticeItemID)))).
		Select(ans.ProgressID, ans.IsCorrect, ans.ID.Count().As("count")).
		Group(ans.ProgressID, ans.IsCorrect).Scan(&attempts)
	if err != nil {
		return empty, err
	}
	for _, attempt := range attempts {
		record := &records[indexByProgress[attempt.ProgressID]]
		record.Answered += attempt.Count
		if attempt.IsCorrect == nil {
			continue
		}
		record.Graded += attempt.Count
		if *attempt.IsCorrect {
			record.Correct = attempt.Count
		}
	}
	return dto.NewPageResult(records, total), nil
}
