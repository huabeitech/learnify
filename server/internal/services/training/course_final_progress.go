package training

import (
	"gorm.io/gen/field"
	"gorm.io/gorm/clause"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
)

// Aggregate exam attempts for the page, keeping grades from superseded papers out of current results.
func (s *Service) attachFinals(ids []uint64, totals map[uint64]dto.LearningProgress) error {
	e, c, x, a := s.Q.CourseEnrollment, s.Q.Course, s.Q.Exam, s.Q.ExamAttempt
	credited := a.As("credited")
	var rows []struct {
		EnrollmentID                                        uint64
		ExamID                                              string
		DurationSeconds, PassScore, TotalScore, MaxAttempts int
		PassedAttemptID                                     *string
		AttemptID                                           string
		AttemptNo                                           int
		Status                                              string
		Score                                               *int
		Passed                                              *bool
	}
	err := e.Join(c, c.ID.EqCol(e.CourseID), c.OrganizationID.EqCol(e.OrganizationID)).
		LeftJoin(credited, credited.ID.EqCol(e.PassedAttemptID), credited.OrganizationID.EqCol(e.OrganizationID)).
		Join(x, c.FinalExamID.IsNotNull(), x.OrganizationID.EqCol(c.OrganizationID), x.CourseID.EqCol(c.ID),
			field.Or(x.ID.EqCol(credited.ExamID), field.And(e.PassedAttemptID.IsNull(), x.ID.EqCol(c.FinalExamID))),
		).
		LeftJoin(a, a.ExamID.EqCol(x.ID), a.UserID.EqCol(e.UserID), a.OrganizationID.EqCol(e.OrganizationID)).
		Where(e.ID.In(ids...)).
		Select(e.ID.As("enrollment_id"), e.PassedAttemptID, x.ID.As("exam_id"), x.DurationSeconds, x.PassScore, x.TotalScore, x.MaxAttempts, a.ID.As("attempt_id"), a.AttemptNo, a.Status, a.Score, a.Passed).
		Order(a.AttemptNo.Desc()).Scan(&rows)
	if err != nil {
		return err
	}
	for _, r := range rows {
		item := totals[r.EnrollmentID]
		if (item.CompletedAt != nil && r.PassedAttemptID == nil) ||
			(r.PassedAttemptID != nil && *r.PassedAttemptID != r.AttemptID) {
			continue
		}
		f := item.FinalExam
		if f == nil {
			f = &dto.FinalExam{
				ID:              r.ExamID,
				DurationSeconds: r.DurationSeconds,
				PassScore:       r.PassScore,
				TotalScore:      r.TotalScore,
				MaxAttempts:     r.MaxAttempts,
				Attempts:        r.AttemptNo,
			}
			switch {
			case r.Status == string(enums.ExamAttemptStatusInProgress):
				f.State = "in_progress"
				f.ActiveID = r.AttemptID
			case r.AttemptID != "" && r.Passed == nil:
				f.State = "grading"
			case item.CompletedChapterCount != item.ChapterCount:
				f.State = "locked"
			case r.Passed != nil && *r.Passed:
				f.State = "passed"
			case r.AttemptNo == 0:
				f.State = "pending"
			case r.MaxAttempts > 0 && r.AttemptNo >= r.MaxAttempts:
				f.State = "exhausted"
			default:
				f.State = "failed"
			}
			item.FinalExam = f
			totals[r.EnrollmentID] = item
		}
		if r.Score != nil && (f.Score == nil || *r.Score > *f.Score) {
			f.Score = r.Score
		}
	}
	return nil
}

func lockedFinal(x *model.Exam) *dto.FinalExam {
	return &dto.FinalExam{
		ID:              x.ID,
		State:           "locked",
		DurationSeconds: *x.DurationSeconds,
		PassScore:       *x.PassScore,
		TotalScore:      *x.TotalScore,
		MaxAttempts:     x.MaxAttempts,
	}
}

// Only the first start creates a participant. The course lock serializes
// publication with admission. The participant lock serializes duplicate starts.
func (s *Service) admitFinal(exam *model.Exam) error {
	c, e, p := s.Q.Course, s.Q.CourseEnrollment, s.Q.ExamParticipant
	if _, err := c.Clauses(clause.Locking{Strength: "SHARE"}).Where(c.ID.Eq(*exam.CourseID), c.FinalExamID.Eq(exam.ID), c.Status.Eq(model.CourseStatusListed)).First(); err != nil {
		return err
	}
	row, err := e.Where(e.CourseID.Eq(*exam.CourseID), e.UserID.Eq(s.User)).First()
	if err != nil {
		return err
	}
	if row.ChaptersCompletedAt == nil {
		return conflict("请先学完全部章节")
	}
	if row.CompletedAt != nil {
		return conflict("课程已完成，无需再次考核")
	}
	n, err := p.Where(p.ExamID.Eq(exam.ID), p.UserID.Eq(s.User)).Count()
	if err != nil || n > 0 {
		return err
	}
	u, d := s.Q.User, s.Q.Department
	user, err := u.Where(u.ID.Eq(s.User)).First()
	if err != nil {
		return err
	}
	member := model.ExamParticipant{
		ExamID:           exam.ID,
		UserID:           s.User,
		DisplayName:      examUserName(user),
		DepartmentID:     user.DepartmentID,
		MatchedAudiences: "[]",
	}
	if user.DepartmentID != nil {
		dept, err := d.Where(d.ID.Eq(*user.DepartmentID)).First()
		if err != nil && !missing(err) {
			return err
		}
		if dept != nil {
			member.DepartmentName = &dept.Name
		}
	}
	return p.Clauses(clause.OnConflict{DoNothing: true}).Create(&member)
}

// Called in the same transaction as automatic, manual and AI scoring.
// The learner gets credit for the submission time, not the grader's turnaround.
func (s *Service) creditFinal(exam *model.Exam, attempt *model.ExamAttempt) error {
	if err := s.recordCourseCredit(exam, attempt); err != nil {
		return err
	}
	return s.gradedAward(exam, attempt)
}
func (s *Service) recordCourseCredit(exam *model.Exam, attempt *model.ExamAttempt) error {
	if exam.CourseID == nil || attempt.Passed == nil || !*attempt.Passed ||
		attempt.SubmittedAt == nil {
		return nil
	}
	c, e := s.Q.Course, s.Q.CourseEnrollment
	row, err := e.Clauses(lock).
		Where(e.CourseID.Eq(*exam.CourseID), e.UserID.Eq(attempt.UserID)).
		First()
	if err != nil {
		return err
	}
	if row.CompletedAt != nil {
		return nil
	}
	n, err := c.Where(c.ID.Eq(*exam.CourseID), c.FinalExamID.Eq(exam.ID)).Count()
	if err != nil || n == 0 {
		return err
	}
	updates := []field.AssignExpr{e.PassedAttemptID.Value(attempt.ID)}
	if row.ChaptersCompletedAt != nil {
		at := *attempt.SubmittedAt
		if row.ChaptersCompletedAt.After(at) {
			at = *row.ChaptersCompletedAt
		}
		updates = append(updates, e.CompletedAt.Value(at))
	}
	_, err = e.Where(e.ID.Eq(row.ID)).UpdateSimple(updates...)
	return err
}
