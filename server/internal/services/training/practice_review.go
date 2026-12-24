package training

import (
	"cmp"
	"database/sql"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/tenant"
	content "learnify/shared/question/content"
)

type reviewEntry struct {
	dto.ReviewItem
	favoriteAt *time.Time
}

func (v reviewEntry) eligible(f dto.ReviewFilter) bool {
	return v.CanReview && (f.ItemID != 0 || f.Collection != "all" || !v.Mastered)
}

// 当前轮与重开归档在同一快照内合并。直接纳入升级前的作答，避免重复回填。
// 窗口按来源归并，保留当前轮是否提交及最近一次错误，移出仅重置计数。
func (s *Service) reviewIndex(
	f dto.ReviewFilter,
	out *dto.ReviewList,
) (map[string]*reviewEntry, error) {
	u, a := s.Q.User, s.Q.PracticeAudience
	user, err := s.practiceUsers().Where(u.ID.Eq(s.User)).First()
	if err != nil {
		return nil, err
	}
	var allowed []uint64
	if err = s.audienceFor(user).Pluck(a.PracticeID, &allowed); err != nil {
		return nil, err
	}
	org := tenant.ID(s.DB)
	var rows []struct {
		AllowStudy                                                   bool
		ProgressID                                                   *uint64
		ItemID, PracticeID                                           uint64
		QuestionID, Title                                            string
		DeadlineAt, FavoritedAt, MasteredAt, SubmittedAt, ArchivedAt *time.Time
		Submitted, Wrong                                             int
	}
	err = s.DB.Raw(`
WITH attempts AS (
    SELECT a.practice_item_id AS item_id, a.submitted_at, a.is_correct, 1 AS current_round, a.id AS answer_id
    FROM practice_progress g
    JOIN practice_answer a ON a.progress_id = g.id AND a.organization_id = g.organization_id
    WHERE g.organization_id = @org AND g.user_id = @learner
    UNION ALL
    SELECT practice_item_id, submitted_at, is_correct, 0, id
    FROM practice_review_answer WHERE organization_id = @org AND user_id = @learner
    UNION ALL
    SELECT favorite_item_id, NULL, NULL, 0, NULL
    FROM practice_review
    WHERE organization_id = @org AND user_id = @learner AND favorite_item_id IS NOT NULL
), ranked AS (
    SELECT i.id AS item_id, i.question_id, i.practice_id, p.title, p.allow_study,
           g.id AS progress_id, p.deadline_at, r.favorited_at, r.mastered_at, t.answer_id, t.current_round,
           MAX(t.current_round) OVER (PARTITION BY i.id) AS submitted,
           MAX(t.submitted_at) OVER (PARTITION BY i.id) AS last_activity,
           COUNT(*) FILTER (WHERE t.is_correct = false AND
               (r.removed_at IS NULL OR t.submitted_at > r.removed_at)) OVER (PARTITION BY i.id) AS wrong,
           ROW_NUMBER() OVER (PARTITION BY i.id ORDER BY t.is_correct ASC NULLS LAST,
               t.submitted_at DESC NULLS LAST) AS pos
    FROM attempts t
    JOIN practice_item i ON i.id = t.item_id AND i.organization_id = @org
    JOIN practice p ON p.id = i.practice_id AND p.organization_id = @org AND p.published_at IS NOT NULL
    LEFT JOIN practice_progress g ON g.practice_id = i.practice_id AND g.user_id = @learner AND g.organization_id = @org
    LEFT JOIN practice_review r ON r.question_id = i.question_id AND r.user_id = @learner AND r.organization_id = @org
)
SELECT ranked.*, a.submitted_at, h.submitted_at AS archived_at FROM ranked
LEFT JOIN practice_answer a ON current_round = 1 AND a.id = answer_id AND a.organization_id = @org
LEFT JOIN practice_review_answer h ON current_round = 0 AND h.id = answer_id AND h.organization_id = @org
WHERE pos = 1
ORDER BY submitted DESC, last_activity DESC NULLS LAST, item_id`,
		sql.Named("org", org), sql.Named("learner", s.User)).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	index := map[string]*reviewEntry{}
	sources := map[uint64]dto.ReviewSource{}
	now := time.Now()
	for _, row := range rows {
		if row.SubmittedAt == nil {
			row.SubmittedAt = row.ArchivedAt
		}
		submitted := row.Submitted != 0
		open := row.DeadlineAt == nil || now.Before(*row.DeadlineAt)
		if !submitted &&
			(!open || row.ProgressID == nil && !row.AllowStudy || !slices.Contains(allowed, row.PracticeID)) {
			continue
		}
		entry := index[row.QuestionID]
		if entry == nil {
			entry = &reviewEntry{favoriteAt: row.FavoritedAt}
			entry.ID = row.QuestionID
			entry.Favorite = row.FavoritedAt != nil
			index[row.QuestionID] = entry
		}
		src := dto.ReviewSource{PracticeID: row.PracticeID, Title: row.Title}
		if f.Collection == "favorites" && entry.Favorite ||
			f.Collection != "favorites" && row.Wrong > 0 {
			sources[row.PracticeID] = src
		}
		entry.Mistakes += row.Wrong
		if row.Wrong > 0 && (entry.LastWrong == nil || row.SubmittedAt.After(*entry.LastWrong)) {
			entry.LastWrong = row.SubmittedAt
			entry.Mastered = row.MasteredAt != nil && row.MasteredAt.After(*entry.LastWrong)
		}
		if f.PracticeID != 0 && f.PracticeID != row.PracticeID ||
			f.ItemID != 0 && f.ItemID != row.ItemID {
			continue
		}
		// 优先选择当前轮已提交且最近作答的来源。
		if entry.ItemID == 0 {
			entry.ItemID = row.ItemID
			entry.ReviewSource = src
			entry.Submitted = submitted
		}
	}
	for _, src := range sources {
		out.Sources = append(out.Sources, src)
	}
	slices.SortFunc(
		out.Sources,
		func(a, b dto.ReviewSource) int { return cmp.Compare(b.PracticeID, a.PracticeID) },
	)
	return index, nil
}

func (s *Service) reviewEntries(f dto.ReviewFilter, out *dto.ReviewList) ([]reviewEntry, error) {
	index, err := s.reviewIndex(f, out)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(index))
	q := s.Q.Question
	entries := []reviewEntry{}
	for id, v := range index {
		if v.ItemID == 0 || f.Collection == "favorites" && !v.Favorite ||
			f.Collection != "favorites" && v.Mistakes == 0 {
			continue
		}
		ids = append(ids, id)
	}
	// 不再可见的收藏只返回清理所需的来源编号，不返回题干、练习或答案。
	if f.Collection == "favorites" && f.PracticeID == 0 && f.ItemID == 0 && f.Keyword == "" {
		r := s.Q.PracticeReview
		saved, err := r.Where(r.UserID.Eq(s.User), r.FavoriteItemID.IsNotNull(), r.FavoritedAt.IsNotNull()).
			Find()
		if err != nil {
			return nil, err
		}
		for _, v := range saved {
			if index[v.QuestionID] == nil {
				entries = append(
					entries,
					reviewEntry{
						favoriteAt: v.FavoritedAt,
						ReviewItem: dto.ReviewItem{
							ItemID:      *v.FavoriteItemID,
							Favorite:    true,
							Unavailable: true,
						},
					},
				)
			}
		}
	}
	keyword := strings.ToLower(strings.TrimSpace(f.Keyword))
	for chunk := range slices.Chunk(ids, 500) {
		questions, err := q.Select(q.ID, q.Kind, q.Stem, q.AnswerKey).
			Where(q.ID.In(chunk...)).
			Find()
		if err != nil {
			return nil, err
		}
		for _, question := range questions {
			v := index[question.ID]
			stem := content.Document(question.Stem)
			if keyword != "" && !strings.Contains(strings.ToLower(stem.Text()), keyword) {
				continue
			}
			v.Stem = stem
			v.Kind = question.Kind
			v.CanReview = v.Submitted && hasObjectiveKey(question.Kind, question.AnswerKey)
			if v.Mastered {
				out.Mastered++
			} else {
				out.Pending++
			}
			if f.Collection == "pending" && v.Mastered ||
				f.Collection == "mastered" && !v.Mastered {
				continue
			}
			if v.eligible(f) {
				out.Available++
			}
			entries = append(entries, *v)
		}
	}
	slices.SortFunc(entries, func(a, b reviewEntry) int {
		x, y := a.LastWrong, b.LastWrong
		if f.Collection == "favorites" {
			x, y = a.favoriteAt, b.favoriteAt
		}
		if n := y.Compare(*x); n != 0 {
			return n
		}
		return cmp.Compare(a.ItemID, b.ItemID)
	})
	return entries, nil
}

func (s *Service) Reviews(f dto.ReviewFilter, session bool) (dto.ReviewList, error) {
	out := dto.ReviewList{Sources: []dto.ReviewSource{}}
	err := s.DB.Transaction(func(db *gorm.DB) error {
		tx := New(db, s.User)
		entries, err := tx.reviewEntries(f, &out)
		if err != nil {
			return err
		}
		out.Total = int64(len(entries))
		out.Items = []dto.ReviewItem{}
		if !session {
			start := min(len(entries), f.Offset())
			for _, v := range entries[start:min(start+f.PageSize, len(entries))] {
				out.Items = append(out.Items, v.ReviewItem)
			}
			return nil
		}
		var ids []string
		for _, v := range entries {
			if v.eligible(f) {
				ids = append(ids, v.ID)
				out.Items = append(out.Items, v.ReviewItem)
			}
		}
		offset := 0
		for chunk := range slices.Chunk(ids, 500) {
			q := tx.Q.Question
			rows, err := q.Where(q.ID.In(chunk...)).Find()
			if err != nil {
				return err
			}
			questions, err := tx.renderQuestions(rows)
			if err != nil {
				return err
			}
			byID := map[string]dto.Question{}
			for _, v := range questions {
				v.GradingNotes = ""
				byID[v.ID] = v
			}
			for j, id := range chunk {
				out.Items[offset+j].Question = byID[id]
			}
			offset += len(chunk)
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return out, err
}

// 与重开、题目调整使用相同锁顺序。已截止或移出范围后仅允许回看本人本轮已提交的题。
func (s *Service) reviewQuestion(itemID uint64) (dto.ReviewItem, error) {
	var v dto.ReviewItem
	it, p, g, a, q := s.Q.PracticeItem, s.Q.Practice, s.Q.PracticeProgress, s.Q.PracticeAnswer, s.Q.Question
	item, err := it.Where(it.ID.Eq(itemID)).First()
	if err != nil {
		return v, err
	}
	share := clause.Locking{Strength: "SHARE"}
	if _, err = p.Clauses(share).Where(p.ID.Eq(item.PracticeID)).First(); err != nil {
		return v, err
	}
	if _, err = it.Where(it.ID.Eq(itemID)).First(); err != nil {
		return v, err
	}
	practice, progress, eligible, err := s.practiceAccess(item.PracticeID)
	if err != nil {
		return v, err
	}
	if progress != nil {
		if _, err = g.Clauses(share).Where(g.ID.Eq(progress.ID)).First(); err != nil {
			return v, err
		}
		n, err := a.Where(a.PracticeItemID.Eq(itemID), a.ProgressID.Eq(progress.ID)).Count()
		if err != nil {
			return v, err
		}
		v.Submitted = n > 0
	}
	if !v.Submitted && (!eligible || expired(practice) || progress == nil && !practice.AllowStudy) {
		return v, gorm.ErrRecordNotFound
	}
	question, err := q.Clauses(share).Where(q.ID.Eq(item.QuestionID)).First()
	if err != nil {
		return v, err
	}
	rendered, err := s.renderQuestions([]*model.Question{question})
	if err != nil {
		return v, err
	}
	v.Question = rendered[0]
	v.GradingNotes = ""
	v.ItemID = itemID
	v.PracticeID = practice.ID
	v.Title = practice.Title
	if !v.Submitted {
		v.AnswerKey = dto.AnswerKey{}
		v.Explanation = ""
	}
	v.CanReview = v.Submitted && hasObjectiveKey(v.Kind, v.AnswerKey)
	return v, nil
}

func (s *Service) ReviewDetail(itemID uint64) (dto.ReviewDetail, error) {
	var detail dto.ReviewDetail
	err := s.Tx(func(tx *Service) error {
		v, err := tx.reviewQuestion(itemID)
		if err != nil {
			return err
		}
		detail.ReviewItem = v
		if !v.Submitted {
			return nil
		}
		a, g, it, h := tx.Q.PracticeAnswer, tx.Q.PracticeProgress, tx.Q.PracticeItem, tx.Q.PracticeReviewAnswer
		// 仅从当前仍有解析权限的来源汇总最近作答。
		visible := a.Join(g, g.ID.EqCol(a.ProgressID)).Join(it, it.ID.EqCol(a.PracticeItemID)).
			Join(tx.Q.Practice, tx.Q.Practice.ID.EqCol(it.PracticeID)).
			Where(g.UserID.Eq(tx.User), it.QuestionID.Eq(v.ID), tx.Q.Practice.PublishedAt.IsNotNull())
		current, err := visible.Order(a.SubmittedAt.Desc(), a.ID.Desc()).Limit(3).Find()
		if err != nil {
			return err
		}
		past, err := h.Where(h.UserID.Eq(tx.User), h.Columns(h.PracticeItemID).In(visible.Select(a.PracticeItemID))).
			Order(h.SubmittedAt.Desc(), h.ID.Desc()).
			Limit(3).
			Find()
		if err != nil {
			return err
		}
		for _, x := range current {
			detail.History = append(
				detail.History,
				dto.ReviewAttempt{
					Answer:      x.Answer,
					Correct:     x.IsCorrect,
					SubmittedAt: x.SubmittedAt,
				},
			)
		}
		for _, x := range past {
			detail.History = append(
				detail.History,
				dto.ReviewAttempt{
					Answer:      x.Answer,
					Correct:     x.IsCorrect,
					SubmittedAt: x.SubmittedAt,
					Review:      x.SubmissionID != nil,
				},
			)
		}
		slices.SortFunc(
			detail.History,
			func(a, b dto.ReviewAttempt) int { return b.SubmittedAt.Compare(a.SubmittedAt) },
		)
		detail.History = detail.History[:min(3, len(detail.History))]
		return nil
	})
	return detail, err
}

func (s *Service) UpdateReview(itemID uint64, action string) error {
	return s.Tx(func(tx *Service) error {
		r := tx.Q.PracticeReview
		if action == "unfavorite" {
			result, err := r.Where(r.UserID.Eq(tx.User), r.FavoriteItemID.Eq(itemID)).
				UpdateSimple(r.FavoriteItemID.Null(), r.FavoritedAt.Null())
			if err != nil || result.RowsAffected > 0 {
				return err
			}
		}
		v, err := tx.reviewQuestion(itemID)
		if err != nil {
			return err
		}
		state := model.PracticeReview{UserID: tx.User, QuestionID: v.ID}
		if err = r.Clauses(clause.OnConflict{DoNothing: true}).Create(&state); err != nil {
			return err
		}
		row := r.Where(r.UserID.Eq(tx.User), r.QuestionID.Eq(v.ID))
		now := time.Now()
		switch action {
		case "favorite":
			_, err = row.Where(r.FavoritedAt.IsNull()).
				UpdateSimple(r.FavoriteItemID.Value(itemID), r.FavoritedAt.Value(now))
		case "unfavorite":
			_, err = row.UpdateSimple(r.FavoriteItemID.Null(), r.FavoritedAt.Null())
		case "master":
			_, err = row.UpdateSimple(r.MasteredAt.Value(now))
		case "restore":
			_, err = row.UpdateSimple(r.MasteredAt.Null())
		case "remove":
			_, err = row.UpdateSimple(r.RemovedAt.Value(now), r.MasteredAt.Null())
		default:
			return invalid("复习操作无效")
		}
		return err
	})
}

func (s *Service) SubmitReview(in dto.ReviewSubmission) (bool, error) {
	var correct bool
	if !answered(in.Answer) {
		return false, invalid("请填写答案后提交")
	}
	slices.Sort(in.Answer.OptionIDs)
	err := s.Tx(func(tx *Service) error {
		v, err := tx.reviewQuestion(in.ItemID)
		if err != nil {
			return err
		}
		if !v.CanReview || !in.UpdatedAt.Equal(v.UpdatedAt) {
			return conflict("题目已变更或无法复习，请返回列表刷新")
		}
		if err = validateAnswer(v.Kind, v.AnswerKey, v.Options, in.Answer); err != nil {
			return err
		}
		correct = objectivelyCorrect(v.Kind, v.AnswerKey, in.Answer)
		h := tx.Q.PracticeReviewAnswer
		row := model.PracticeReviewAnswer{
			UserID:         tx.User,
			PracticeItemID: in.ItemID,
			SubmissionID:   &in.SubmissionID,
			Answer:         in.Answer,
			IsCorrect:      &correct,
			SubmittedAt:    time.Now(),
		}
		if err = h.Clauses(clause.OnConflict{DoNothing: true}).Create(&row); err != nil {
			return err
		}
		if row.ID != 0 {
			return nil
		}
		existing, err := h.Where(h.UserID.Eq(tx.User), h.SubmissionID.Eq(in.SubmissionID)).First()
		if err != nil {
			return err
		}
		if existing.PracticeItemID != in.ItemID || !existing.Answer.Equal(in.Answer) {
			return conflict("本题已提交，请刷新查看结果")
		}
		correct = *existing.IsCorrect
		return nil
	})
	return correct, err
}
