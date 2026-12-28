package services

import (
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"

	"gorm.io/gen/field"
	"gorm.io/gorm/clause"
)

// 在原练习或独立复习的提交事务内调用。仅首次答错才建行，答对不改变掌握状态。
func (*questionService) recordMistake(
	s *Scope,
	practiceID uint64,
	questionID string,
	answer *dto.Answer,
	correct bool,
	at time.Time,
	submissionID *string,
) error {
	m := s.Q.QuestionMistake
	if !correct {
		first := model.QuestionMistake{
			UserID:           s.User,
			QuestionID:       questionID,
			PracticeID:       practiceID,
			WrongCount:       1,
			LastWrongAt:      at,
			LastAnswer:       answer,
			LastAnsweredAt:   at,
			LastSubmissionID: submissionID,
		}
		if err := m.Clauses(clause.OnConflict{DoNothing: true}).Create(&first); err != nil {
			return err
		}
		if first.ID != 0 {
			return nil
		}
	}
	row := m.Where(m.UserID.Eq(s.User), m.QuestionID.Eq(questionID))
	updates := []field.AssignExpr{
		m.LastAnswer.Value(answer),
		m.LastCorrect.Value(correct),
		m.LastAnsweredAt.Value(at),
	}
	if submissionID != nil {
		previous, err := m.Clauses(lock).
			Where(m.UserID.Eq(s.User), m.QuestionID.Eq(questionID)).
			First()
		if missing(err) && correct {
			return nil
		}
		if err != nil {
			return err
		}
		if previous.LastSubmissionID != nil && *previous.LastSubmissionID == *submissionID {
			if !previous.LastAnswer.Equal(answer) {
				return conflict("本题已提交，请刷新查看结果")
			}
			return nil
		}
		updates = append(updates, m.LastSubmissionID.Value(*submissionID))
	} else {
		updates = append(updates, m.LastSubmissionID.Null())
	}
	if !correct {
		updates = append(
			updates,
			m.WrongCount.Add(1),
			m.LastWrongAt.Value(at),
			m.PracticeID.Value(practiceID),
			m.MasteredAt.Null(),
		)
	}
	_, err := row.UpdateSimple(updates...)
	return err
}
