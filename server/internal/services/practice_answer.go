package services

import (
	"slices"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	qkind "learnify/shared/question/enums"

	"gorm.io/gen"
	"gorm.io/gorm/clause"
)

func (*practiceService) Detail(
	s *Scope,
	id uint64,
	learner bool,
) (dto.PracticeDetail, error) {
	if learner {
		return PracticeService.learnerPracticeDetail(s, id, false)
	}
	return PracticeService.practiceDetail(s, id, false, false)
}

func (*practiceService) Study(s *Scope, id uint64) (dto.PracticeDetail, error) {
	return PracticeService.learnerPracticeDetail(s, id, true)
}

func (*practiceService) learnerPracticeDetail(
	s *Scope,
	id uint64,
	study bool,
) (dto.PracticeDetail, error) {
	var detail dto.PracticeDetail
	err := s.Tx(func(tx *Scope) error {
		p, g := tx.Q.Practice, tx.Q.PracticeProgress
		// Read the round number, answers and history under the same locks used
		// by restart and submission, in the same order.
		if _, err := p.Clauses(clause.Locking{Strength: "SHARE"}).Where(p.ID.Eq(id), p.PublishedAt.IsNotNull()).First(); err != nil {
			return err
		}
		if _, err := g.Clauses(clause.Locking{Strength: "SHARE"}).
			Where(g.PracticeID.Eq(id), g.UserID.Eq(tx.User)).First(); err != nil && !missing(err) {
			return err
		}
		var err error
		detail, err = PracticeService.practiceDetail(tx, id, true, study)
		return err
	})
	return detail, err
}

func (*practiceService) practiceDetail(
	s *Scope,
	id uint64,
	learner, study bool,
) (dto.PracticeDetail, error) {
	p, a, it, q := s.Q.Practice, s.Q.PracticeAudience, s.Q.PracticeItem, s.Q.Question
	detail := dto.PracticeDetail{Items: []dto.PracticeQuestion{}}
	var row *model.Practice
	var progress *model.PracticeProgress
	var eligible bool
	var err error
	if learner {
		row, progress, eligible, err = PracticeService.practiceAccess(s, id)
	} else {
		row, err = p.Where(p.ID.Eq(id)).First()
	}
	if err != nil {
		return detail, err
	}
	detail.PracticeSummary, err = PracticeService.summarizePractice(s, row, progress, eligible)
	if err != nil {
		return detail, err
	}
	if study && (!detail.AllowStudy || !detail.CanAnswer) {
		return detail, httpx.NewError(httpx.CodeForbidden, "当前练习无法进入背题模式")
	}
	if !learner {
		scope := dto.Audience{Users: []string{}, Departments: []uint64{}}
		rules, err := a.Where(a.PracticeID.Eq(id)).Find()
		if err != nil {
			return detail, err
		}
		for _, r := range rules {
			switch r.TargetType {
			case "user":
				scope.Users = append(scope.Users, *r.UserID)
			case "department":
				scope.Departments = append(scope.Departments, *r.DepartmentID)
			case "all":
				scope.All = true
			}
		}
		detail.Audience = &scope
	} else if progress == nil && !study {
		return detail, nil
	}
	if progress != nil {
		detail.Round = progress.Round
	}
	first, latest := map[uint64]*dto.PracticeResult{}, map[uint64]*dto.PracticeResult{}
	if progress != nil {
		ans := s.Q.PracticeAnswer
		answers, err := ans.Where(ans.ProgressID.Eq(progress.ID)).Order(ans.AttemptNo).Find()
		if err != nil {
			return detail, err
		}
		for _, r := range answers {
			result := &dto.PracticeResult{
				AttemptNo: r.AttemptNo,
				Answer:    r.Answer,
				Correct:   r.IsCorrect,
			}
			if r.AttemptNo == 1 {
				first[r.PracticeItemID] = result
			}
			latest[r.PracticeItemID] = result
		}
	}
	items, err := it.Where(it.PracticeID.Eq(id)).Order(it.Position).Find()
	if err != nil {
		return detail, err
	}
	visible := make([]*model.PracticeItem, 0, len(items))
	ids := make([]string, 0, len(items))
	for _, item := range items {
		if !learner || detail.CanAnswer || first[item.ID] != nil {
			visible = append(visible, item)
			ids = append(ids, item.QuestionID)
		}
	}
	if len(ids) == 0 {
		return detail, nil
	}
	rows, err := q.Where(q.ID.In(ids...)).Find()
	if err != nil {
		return detail, err
	}
	questions, err := QuestionService.renderQuestions(s, rows)
	if err != nil {
		return detail, err
	}
	favorites := map[string]bool{}
	if learner {
		r := s.Q.QuestionFavorite
		saved, err := r.Select(r.QuestionID).
			Where(r.UserID.Eq(s.User), r.QuestionID.In(ids...)).
			Find()
		if err != nil {
			return detail, err
		}
		for _, v := range saved {
			favorites[v.QuestionID] = true
		}
	}
	byID := make(map[string]dto.Question, len(rows))
	for _, question := range questions {
		byID[question.ID] = question
	}
	for _, item := range visible {
		question, ok := byID[item.QuestionID]
		if !ok {
			return detail, conflict("题目已变更，请重新打开练习")
		}
		submitted := first[item.ID] != nil
		if learner {
			question.GradingNotes = ""
		}
		if learner && !study && !submitted {
			question.AnswerKey = dto.AnswerKey{}
			question.Explanation = ""
		}
		detail.Items = append(
			detail.Items,
			dto.PracticeQuestion{
				ItemID:   item.ID,
				Favorite: favorites[item.QuestionID],
				Question: question,
				First:    first[item.ID],
				Latest:   latest[item.ID],
			},
		)
	}
	return detail, nil
}

func (*practiceService) Start(s *Scope, id uint64) error {
	return s.Tx(func(tx *Scope) error {
		p := tx.Q.Practice
		if _, err := p.Clauses(clause.Locking{Strength: "SHARE"}).Where(p.ID.Eq(id)).First(); err != nil {
			return err
		}
		row, _, eligible, err := PracticeService.practiceAccess(tx, id)
		if err != nil {
			return err
		}
		if !eligible || expired(row) {
			return conflict("练习已停止作答")
		}
		return tx.Q.PracticeProgress.Clauses(clause.OnConflict{DoNothing: true}).
			Create(&model.PracticeProgress{PracticeID: id, UserID: s.User, StartedAt: time.Now()})
	})
}

func (*practiceService) Submit(s *Scope, id uint64, in dto.PracticeSubmission) error {
	return s.Tx(func(tx *Scope) error {
		p := tx.Q.Practice
		if _, err := p.Clauses(clause.Locking{Strength: "SHARE"}).Where(p.ID.Eq(id)).First(); err != nil {
			return err
		}
		row, progress, eligible, err := PracticeService.practiceAccess(tx, id)
		if err != nil {
			return err
		}
		if progress == nil {
			return conflict("请先开始练习")
		}
		g, it, a, q, o := tx.Q.PracticeProgress, tx.Q.PracticeItem, tx.Q.PracticeAnswer, tx.Q.Question, tx.Q.QuestionOption
		progress, err = g.Clauses(lock).Where(g.ID.Eq(progress.ID)).First()
		if err != nil {
			return err
		}
		// Clients predating round support may only submit to the original round.
		if in.Round != progress.Round && !(in.Round == 0 && progress.Round == 1) {
			return conflict("练习轮次已更新，请重新打开练习")
		}
		item, err := it.Where(it.PracticeID.Eq(id), it.ID.Eq(in.ItemID)).First()
		if err != nil {
			return err
		}
		attempts := a.Where(a.ProgressID.Eq(progress.ID), a.PracticeItemID.Eq(item.ID))
		previous, err := attempts.Order(a.AttemptNo.Desc()).First()
		if err != nil && !missing(err) {
			return err
		}
		if in.AttemptNo < 1 {
			return invalid("提交次数无效")
		}
		if !answered(in.Answer) {
			return invalid("请填写答案后提交")
		}
		slices.Sort(in.Answer.OptionIDs)
		if previous != nil && in.AttemptNo <= previous.AttemptNo {
			recorded, err := attempts.Where(a.AttemptNo.Eq(in.AttemptNo)).First()
			if err != nil {
				return err
			}
			if !recorded.Answer.Equal(in.Answer) {
				return conflict("本题已提交，请刷新查看结果")
			}
			return nil
		}
		if !eligible || expired(row) {
			return conflict("练习已停止作答")
		}
		if previous == nil && in.AttemptNo != 1 {
			return conflict("请刷新作答进度")
		}
		if previous != nil {
			if progress.CompletedAt == nil || in.AttemptNo != previous.AttemptNo+1 {
				return conflict("完成整场练习后可重练错题")
			}
			first, err := attempts.Where(a.AttemptNo.Eq(1)).First()
			if err != nil {
				return err
			}
			if first.IsCorrect == nil || *first.IsCorrect {
				return invalid("仅可重练首次答错的题目")
			}
		}
		question, err := q.Clauses(clause.Locking{Strength: "SHARE"}).
			Where(q.ID.Eq(item.QuestionID)).
			First()
		if err != nil {
			return err
		}
		var options []dto.Choice
		if question.Kind != qkind.QuestionKindEssay &&
			question.Kind != qkind.QuestionKindFillBlank {
			rows, err := o.Select(o.ID).Where(o.QuestionID.Eq(item.QuestionID)).Find()
			if err != nil {
				return err
			}
			for _, row := range rows {
				options = append(options, dto.Choice{ID: row.ID})
			}
		}
		if err := validateAnswer(question.Kind, question.AnswerKey, options, in.Answer); err != nil {
			return err
		}
		var correct *bool
		if hasObjectiveKey(question.Kind, question.AnswerKey) {
			correct = ptr(objectivelyCorrect(question.Kind, question.AnswerKey, in.Answer))
		}
		now := time.Now()
		if err := a.Create(&model.PracticeAnswer{
			ProgressID: progress.ID, PracticeItemID: item.ID, AttemptNo: in.AttemptNo,
			Answer: in.Answer, IsCorrect: correct, SubmittedAt: now,
		}); err != nil {
			return err
		}
		if correct != nil {
			if err := QuestionService.recordMistake(tx, id, item.QuestionID, in.Answer, *correct, now, nil); err != nil {
				return err
			}
		}
		if in.AttemptNo == 1 {
			count, err := it.Where(it.PracticeID.Eq(id)).Count()
			if err != nil {
				return err
			}
			done, err := a.Where(a.ProgressID.Eq(progress.ID), a.AttemptNo.Eq(1), gen.Exists(it.Where(it.ID.EqCol(a.PracticeItemID)))).
				Count()
			if err != nil {
				return err
			}
			if count == done {
				return PracticeService.completePracticeRound(tx, row, progress, now)
			}
		}
		return nil
	})
}

func (*practiceService) Restart(s *Scope, id uint64, expectedRound int) error {
	if expectedRound < 1 {
		return invalid("练习轮次无效")
	}
	return s.Tx(func(tx *Scope) error {
		p, g := tx.Q.Practice, tx.Q.PracticeProgress
		if _, err := p.Clauses(clause.Locking{Strength: "SHARE"}).Where(p.ID.Eq(id)).First(); err != nil {
			return err
		}
		row, progress, eligible, err := PracticeService.practiceAccess(tx, id)
		if err != nil {
			return err
		}
		if !eligible || expired(row) {
			return conflict("练习已停止作答")
		}
		if progress == nil {
			return conflict("请先开始练习")
		}
		progress, err = g.Clauses(lock).Where(g.ID.Eq(progress.ID)).First()
		if err != nil {
			return err
		}
		if progress.Round == expectedRound+1 {
			return nil // The same request may be retried after a lost response.
		}
		if progress.Round != expectedRound {
			return conflict("练习轮次已更新，请重新打开练习")
		}

		if progress.CompletedAt != nil {
			if err := PracticeService.rememberFirstPracticeCompletion(tx, row, progress, *progress.CompletedAt); err != nil {
				return err
			}
		}
		answer := tx.Q.PracticeAnswer
		answered, err := answer.Where(answer.ProgressID.Eq(progress.ID), answer.AttemptNo.Eq(1)).
			Count()
		if err != nil {
			return err
		}
		if _, err := answer.Where(answer.ProgressID.Eq(progress.ID)).Delete(); err != nil {
			return err
		}
		_, err = g.Where(g.ID.Eq(progress.ID)).UpdateSimple(
			g.ArchivedAnswered.Add(answered), g.Round.Value(progress.Round+1), g.CompletedAt.Null(),
		)
		return err
	})
}

func (*practiceService) completePracticeRound(
	s *Scope,
	practice *model.Practice,
	progress *model.PracticeProgress,
	now time.Time,
) error {
	if err := PracticeService.rememberFirstPracticeCompletion(s, practice, progress, now); err != nil {
		return err
	}
	g := s.Q.PracticeProgress
	_, err := g.Where(g.ID.Eq(progress.ID)).UpdateSimple(g.CompletedAt.Value(now))
	return err
}

func (*practiceService) rememberFirstPracticeCompletion(
	s *Scope,
	practice *model.Practice,
	progress *model.PracticeProgress,
	at time.Time,
) error {
	if progress.FirstCompletedAt != nil {
		return nil
	}
	summary, err := PracticeService.summarizePractice(s, practice, progress, true)
	if err != nil {
		return err
	}
	a, it := s.Q.PracticeAnswer, s.Q.PracticeItem
	ungradedCount, err := a.Where(a.ProgressID.Eq(progress.ID), a.AttemptNo.Eq(1), a.IsCorrect.IsNull(), gen.Exists(it.Where(it.ID.EqCol(a.PracticeItemID)))).
		Count()
	if err != nil {
		return err
	}
	// The existing counter covers all first responses without a correctness verdict.
	g := s.Q.PracticeProgress
	_, err = g.Where(g.ID.Eq(progress.ID), g.FirstCompletedAt.IsNull()).UpdateSimple(
		g.FirstCompletedAt.Value(at),
		g.FirstCompletedCount.Value(summary.Answered),
		g.FirstCompletedEssayCount.Value(ungradedCount),
		g.FirstCompletedCorrect.Value(summary.Correct),
	)
	return err
}
