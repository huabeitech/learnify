package services

import (
	"cmp"
	"database/sql"
	"slices"
	"strings"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	content "learnify/shared/question/content"

	"gorm.io/gen"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type reviewEntry struct {
	dto.ReviewItem
	favoriteAt, submittedAt *time.Time
}

func (v reviewEntry) eligible(f dto.ReviewFilter) bool {
	return v.CanReview && (f.ItemID != 0 || f.Collection != "all" || !v.Mastered)
}

// 收藏和错题按题库题目去重。练习记录只用于核对题目和解析的可见范围。
func (*practiceService) reviewIndex(
	s *Scope,
	f dto.ReviewFilter,
	out *dto.ReviewList,
) (map[string]*reviewEntry, error) {
	u, p, it, g, a := s.Q.User, s.Q.Practice, s.Q.PracticeItem, s.Q.PracticeProgress, s.Q.PracticeAnswer
	fav, m := s.Q.QuestionFavorite, s.Q.QuestionMistake
	user, err := PracticeService.practiceUsers(s).Where(u.ID.Eq(s.User)).First()
	if err != nil {
		return nil, err
	}
	audience := s.Q.PracticeAudience
	invited := gen.Exists(
		PracticeService.audienceFor(s, user).Where(audience.PracticeID.EqCol(p.ID)),
	)
	source := m.PracticeID
	if f.Collection == "favorites" {
		source = fav.PracticeID
	}
	// 已截止或移出范围后，只能查看本人本轮已提交的题目。
	visible := it.Where(a.ID.IsNotNull()).Or(
		it.Where(source.EqCol(p.ID), invited).
			Where(it.Where(p.DeadlineAt.IsNull()).Or(p.DeadlineAt.Gt(time.Now()))).
			Where(it.Where(g.ID.IsNotNull()).Or(p.AllowStudy.Is(true))))
	var rows []struct {
		ItemID, PracticeID                               uint64
		Title, QuestionID                                string
		SubmittedAt, FavoriteAt, LastWrongAt, MasteredAt *time.Time
		WrongCount                                       int
	}
	err = it.Join(p, p.ID.EqCol(it.PracticeID), p.OrganizationID.EqCol(it.OrganizationID)).
		LeftJoin(fav, fav.UserID.Eq(s.User), fav.OrganizationID.EqCol(it.OrganizationID), fav.QuestionID.EqCol(it.QuestionID)).
		LeftJoin(m, m.UserID.Eq(s.User), m.OrganizationID.EqCol(it.OrganizationID), m.QuestionID.EqCol(it.QuestionID)).
		LeftJoin(g, g.PracticeID.EqCol(it.PracticeID), g.UserID.Eq(s.User), g.OrganizationID.EqCol(it.OrganizationID)).
		LeftJoin(a, a.ProgressID.EqCol(g.ID), a.PracticeItemID.EqCol(it.ID), a.AttemptNo.Eq(1), a.OrganizationID.EqCol(it.OrganizationID)).
		Where(p.PublishedAt.IsNotNull(), source.IsNotNull(), visible).
		Select(it.ID.As("item_id"), it.PracticeID, p.Title, it.QuestionID, a.SubmittedAt, fav.CreatedAt.As("favorite_at"), m.LastWrongAt, m.WrongCount, m.MasteredAt).
		Order(it.ID).Scan(&rows)
	if err != nil {
		return nil, err
	}
	index := map[string]*reviewEntry{}
	sources := map[uint64]dto.ReviewSource{}
	for _, row := range rows {
		src := dto.ReviewSource{PracticeID: row.PracticeID, Title: row.Title}
		sources[row.PracticeID] = src
		if f.PracticeID != 0 && f.PracticeID != row.PracticeID ||
			f.ItemID != 0 && f.ItemID != row.ItemID {
			continue
		}
		if prev := index[row.QuestionID]; prev != nil &&
			(row.SubmittedAt == nil || prev.submittedAt != nil && !row.SubmittedAt.After(*prev.submittedAt)) {
			continue
		}
		index[row.QuestionID] = &reviewEntry{
			favoriteAt: row.FavoriteAt, submittedAt: row.SubmittedAt,
			ReviewItem: dto.ReviewItem{
				ReviewSource: src,
				ItemID:       row.ItemID,
				Favorite:     row.FavoriteAt != nil,
				Mastered:     row.MasteredAt != nil,
				Mistakes:     row.WrongCount,
				LastWrong:    row.LastWrongAt,
				Submitted:    row.SubmittedAt != nil,
			},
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

func (*practiceService) reviewEntries(
	s *Scope,
	f dto.ReviewFilter,
	out *dto.ReviewList,
) ([]reviewEntry, error) {
	index, err := PracticeService.reviewIndex(s, f, out)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(index))
	q := s.Q.Question
	entries := []reviewEntry{}
	for id := range index {
		ids = append(ids, id)
	}
	// 不再可见的收藏只返回清理所需的收藏编号，不返回题干、练习或答案。
	if f.Collection == "favorites" && f.PracticeID == 0 && f.ItemID == 0 && f.Keyword == "" {
		r := s.Q.QuestionFavorite
		saved, err := r.Where(r.UserID.Eq(s.User)).
			Find()
		if err != nil {
			return nil, err
		}
		for _, v := range saved {
			if index[v.QuestionID] == nil {
				entries = append(
					entries,
					reviewEntry{
						favoriteAt: &v.CreatedAt,
						ReviewItem: dto.ReviewItem{
							ItemID:      v.ID,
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
			v.ID = question.ID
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

func (*practiceService) Reviews(
	s *Scope,
	f dto.ReviewFilter,
	session bool,
) (dto.ReviewList, error) {
	out := dto.ReviewList{Sources: []dto.ReviewSource{}}
	err := s.DB.Transaction(func(db *gorm.DB) error {
		tx := NewScope(db, s.User)
		entries, err := PracticeService.reviewEntries(tx, f, &out)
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
			questions, err := QuestionService.renderQuestions(tx, rows)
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
func (*practiceService) reviewQuestion(s *Scope, itemID uint64) (dto.ReviewItem, error) {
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
	practice, progress, eligible, err := PracticeService.practiceAccess(s, item.PracticeID)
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
	rendered, err := QuestionService.renderQuestions(s, []*model.Question{question})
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

func (*practiceService) ReviewDetail(s *Scope, itemID uint64) (dto.ReviewDetail, error) {
	var detail dto.ReviewDetail
	err := s.Tx(func(tx *Scope) error {
		v, err := PracticeService.reviewQuestion(tx, itemID)
		if err != nil {
			return err
		}
		detail.ReviewItem = v
		fav := tx.Q.QuestionFavorite
		count, err := fav.Where(fav.UserID.Eq(tx.User), fav.QuestionID.Eq(v.ID)).Count()
		if err != nil {
			return err
		}
		detail.Favorite = count > 0
		if !v.Submitted {
			return nil
		}
		m := tx.Q.QuestionMistake
		mistake, err := m.Where(m.UserID.Eq(tx.User), m.QuestionID.Eq(v.ID)).First()
		if err == nil {
			detail.Mistakes = mistake.WrongCount
			detail.LastWrong = &mistake.LastWrongAt
			detail.Mastered = mistake.MasteredAt != nil
			detail.Latest = &dto.ReviewAttempt{
				Answer:      mistake.LastAnswer,
				Correct:     &mistake.LastCorrect,
				SubmittedAt: mistake.LastAnsweredAt,
				Review:      mistake.LastSubmissionID != nil,
			}
			return nil
		}
		if !missing(err) {
			return err
		}
		// 从未答错或已移出的收藏题，回看原练习最近一次提交。
		a, g := tx.Q.PracticeAnswer, tx.Q.PracticeProgress
		latest, err := a.Join(g, g.ID.EqCol(a.ProgressID), g.OrganizationID.EqCol(a.OrganizationID)).
			Where(g.UserID.Eq(tx.User), a.PracticeItemID.Eq(itemID)).
			Order(a.AttemptNo.Desc()).
			First()
		if err != nil {
			return err
		}
		detail.Latest = &dto.ReviewAttempt{
			Answer:      latest.Answer,
			Correct:     latest.IsCorrect,
			SubmittedAt: latest.SubmittedAt,
		}
		return nil
	})
	return detail, err
}

func (*practiceService) UpdateReview(s *Scope, itemID uint64, action string) error {
	return s.Tx(func(tx *Scope) error {
		fav, m := tx.Q.QuestionFavorite, tx.Q.QuestionMistake
		if action == "discard-favorite" {
			_, err := fav.Where(fav.UserID.Eq(tx.User), fav.ID.Eq(itemID)).Delete()
			return err
		}
		v, err := PracticeService.reviewQuestion(tx, itemID)
		if err != nil {
			return err
		}
		row := m.Where(m.UserID.Eq(tx.User), m.QuestionID.Eq(v.ID))
		switch action {
		case "favorite":
			favorite := model.QuestionFavorite{
				UserID:     tx.User,
				QuestionID: v.ID,
				PracticeID: v.PracticeID,
			}
			return fav.Clauses(clause.OnConflict{DoNothing: true}).Create(&favorite)
		case "unfavorite":
			_, err = fav.Where(fav.UserID.Eq(tx.User), fav.QuestionID.Eq(v.ID)).Delete()
		case "master":
			_, err = row.UpdateSimple(m.MasteredAt.Value(time.Now()))
		case "restore":
			_, err = row.UpdateSimple(m.MasteredAt.Null())
		case "remove":
			_, err = row.Delete()
		default:
			return invalid("复习操作无效")
		}
		return err
	})
}

func (*practiceService) SubmitReview(s *Scope, in dto.ReviewSubmission) (bool, error) {
	var correct bool
	if !answered(in.Answer) {
		return false, invalid("请填写答案后提交")
	}
	slices.Sort(in.Answer.OptionIDs)
	err := s.Tx(func(tx *Scope) error {
		v, err := PracticeService.reviewQuestion(tx, in.ItemID)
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
		return QuestionService.recordMistake(tx,
			v.PracticeID,
			v.ID,
			in.Answer,
			correct,
			time.Now(),
			&in.SubmissionID,
		)
	})
	return correct, err
}
