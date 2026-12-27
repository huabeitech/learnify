package training

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
)

// Split a credited heartbeat at local midnight, in the same transaction as chapter progress.
func (s *Scope) addDailyStudy(now time.Time, seconds int64) error {
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	today := min(seconds, int64(now.Sub(midnight)/time.Second))
	rows := []*model.DailyStudy{}
	if today < seconds {
		rows = append(
			rows,
			&model.DailyStudy{
				UserID:  s.User,
				Day:     midnight.AddDate(0, 0, -1).Format(time.DateOnly),
				Seconds: seconds - today,
			},
		)
	}
	if today > 0 {
		rows = append(
			rows,
			&model.DailyStudy{UserID: s.User, Day: now.Format(time.DateOnly), Seconds: today},
		)
	}
	// Gen does not support arithmetic assignments in ON CONFLICT.
	return s.DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "organization_id"}, {Name: "user_id"}, {Name: "day"}},
		DoUpdates: clause.Assignments(
			map[string]any{"seconds": gorm.Expr("daily_study.seconds + excluded.seconds")},
		),
	}).Create(&rows).Error
}

func (*trainingService) LearningOverview(s *Scope) (dto.LearningOverview, error) {
	var out dto.LearningOverview
	now := time.Now()
	e, p := s.Q.CourseEnrollment, s.Q.CourseChapterProgress
	var err error
	out.CompletedCourses, err = e.Where(e.UserID.Eq(s.User), e.CompletedAt.IsNotNull()).Count()
	if err != nil {
		return out, err
	}
	var totals struct{ Seconds *int64 }
	err = p.Join(e, e.ID.EqCol(p.EnrollmentID), e.OrganizationID.EqCol(p.OrganizationID)).
		Where(e.UserID.Eq(s.User)).Select(p.StudySeconds.Sum().As("seconds")).Scan(&totals)
	if err != nil {
		return out, err
	}
	if totals.Seconds != nil {
		out.StudySeconds = *totals.Seconds
	}

	// Read archived and current counts in one statement so a restart cannot double count.
	g, a := s.Q.PracticeProgress, s.Q.PracticeAnswer
	var rounds []struct{ ArchivedAnswered, CurrentCount int64 }
	err = g.LeftJoin(a, a.ProgressID.EqCol(g.ID), a.OrganizationID.EqCol(g.OrganizationID), a.AttemptNo.Eq(1)).
		Where(g.UserID.Eq(s.User)).
		Select(g.ArchivedAnswered, a.ID.Count().As("current_count")).
		Group(g.ID, g.ArchivedAnswered).
		Scan(&rounds)
	if err != nil {
		return out, err
	}
	for _, r := range rounds {
		out.Answered += r.ArchivedAnswered + r.CurrentCount
	}

	i := s.Q.CertificateIssue
	out.ValidCertificates, err = i.Where(i.UserID.Eq(s.User), i.CreatedAt.Lte(now), i.RevokedAt.IsNull(), i.Review.Is(false),
		i.Where(i.ExpiresAt.IsNull()).Or(i.ExpiresAt.Gt(now))).
		Count()
	if err != nil {
		return out, err
	}

	d := s.Q.DailyStudy
	start := now.AddDate(0, 0, -29)
	rows, err := d.Where(d.UserID.Eq(s.User), d.Day.Between(start.Format(time.DateOnly), now.Format(time.DateOnly))).
		Order(d.Day).
		Find()
	if err != nil {
		return out, err
	}
	for n := 0; n < 30; n++ {
		day := dto.StudyDay{Day: start.AddDate(0, 0, n).Format(time.DateOnly)}
		if len(rows) > 0 && rows[0].Day == day.Day {
			day.Seconds = rows[0].Seconds
			rows = rows[1:]
		}
		out.Days = append(out.Days, day)
	}
	return out, nil
}
