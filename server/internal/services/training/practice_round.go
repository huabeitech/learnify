package training

import (
	"time"

	"gorm.io/gen"
	"gorm.io/gorm/clause"

	"learnify/server/internal/model"
)

func (s *Service) RestartPractice(id uint64, expectedRound int) error {
	if expectedRound < 1 {
		return invalid("练习轮次无效")
	}
	return s.Tx(func(tx *Service) error {
		p, g := tx.Q.Practice, tx.Q.PracticeProgress
		if _, err := p.Clauses(clause.Locking{Strength: "SHARE"}).Where(p.ID.Eq(id)).First(); err != nil {
			return err
		}
		row, progress, eligible, err := tx.practiceAccess(id)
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
			if err := tx.rememberFirstPracticeCompletion(row, progress, *progress.CompletedAt); err != nil {
				return err
			}
		}
		answer := tx.Q.PracticeAnswer
		// 原练习只保留当前轮，清空前将旧轮次转存到个人复习记录。
		previous, err := answer.Where(answer.ProgressID.Eq(progress.ID)).Find()
		if err != nil {
			return err
		}
		history := make([]*model.PracticeReviewAnswer, 0, len(previous))
		for _, a := range previous {
			history = append(
				history,
				&model.PracticeReviewAnswer{
					UserID:         tx.User,
					PracticeItemID: a.PracticeItemID,
					Answer:         a.Answer,
					IsCorrect:      a.IsCorrect,
					SubmittedAt:    a.SubmittedAt,
				},
			)
		}
		if len(history) > 0 {
			if err := tx.Q.PracticeReviewAnswer.CreateInBatches(history, 100); err != nil {
				return err
			}
		}
		if _, err := answer.Where(answer.ProgressID.Eq(progress.ID)).Delete(); err != nil {
			return err
		}
		_, err = g.Where(g.ID.Eq(progress.ID)).UpdateSimple(
			g.Round.Value(progress.Round+1), g.CompletedAt.Null(),
		)
		return err
	})
}

func (s *Service) completePracticeRound(
	practice *model.Practice,
	progress *model.PracticeProgress,
	now time.Time,
) error {
	if err := s.rememberFirstPracticeCompletion(practice, progress, now); err != nil {
		return err
	}
	g := s.Q.PracticeProgress
	_, err := g.Where(g.ID.Eq(progress.ID)).UpdateSimple(g.CompletedAt.Value(now))
	return err
}

func (s *Service) rememberFirstPracticeCompletion(
	practice *model.Practice,
	progress *model.PracticeProgress,
	at time.Time,
) error {
	if progress.FirstCompletedAt != nil {
		return nil
	}
	summary, err := s.summarizePractice(practice, progress, true)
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
