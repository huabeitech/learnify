package training

import (
	"strings"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/repositories"
)

func (*trainingService) CourseEnrollments(
	s *Scope,
	page dto.PageQuery,
	filter dto.CourseEnrollmentFilter,
) (dto.PageResult[dto.CourseEnrollmentRecord], error) {
	e, u, d, c := s.Q.CourseEnrollment, s.Q.User, s.Q.Department, s.Q.Course
	query := e.LeftJoin(u, u.ID.EqCol(e.UserID), u.OrganizationID.EqCol(e.OrganizationID)).
		LeftJoin(d, d.ID.EqCol(u.DepartmentID), d.OrganizationID.EqCol(e.OrganizationID)).
		LeftJoin(c, c.ID.EqCol(e.CourseID), c.OrganizationID.EqCol(e.OrganizationID))
	if filter.Learner != "" {
		query = query.Where(
			e.Where(repositories.SearchContains(u.DisplayName, filter.Learner)).
				Or(repositories.SearchContains(u.Username, filter.Learner)),
		)
	}
	if filter.Title != "" {
		query = query.Where(repositories.SearchContains(c.Title, filter.Title))
	}
	if filter.Department != "" {
		query = query.Where(repositories.SearchContains(d.Name, filter.Department))
	}
	if !filter.From.IsZero() {
		query = query.Where(e.CreatedAt.Gte(filter.From))
	}
	if !filter.Until.IsZero() {
		query = query.Where(e.CreatedAt.Lt(filter.Until))
	}
	conditions, err := s.progressConditions(filter.State)
	if err != nil {
		return dto.PageResult[dto.CourseEnrollmentRecord]{}, err
	}
	query = query.Where(conditions...)
	if !filter.CompletedFrom.IsZero() {
		query = query.Where(e.CompletedAt.Gte(filter.CompletedFrom))
	}
	if !filter.CompletedUntil.IsZero() {
		query = query.Where(e.CompletedAt.Lt(filter.CompletedUntil))
	}
	total, err := query.Count()
	result := dto.NewPageResult[dto.CourseEnrollmentRecord](nil, total)
	if err != nil || int64(page.Offset()) >= total {
		return result, err
	}
	var rows []struct {
		dto.CourseEnrollmentRecord
		Username string
	}
	chapter := s.Q.CourseChapter
	err = query.LeftJoin(chapter,
		chapter.ID.EqCol(e.LastOpenedChapterID),
		chapter.CourseID.EqCol(e.CourseID),
		chapter.OrganizationID.EqCol(e.OrganizationID),
		chapter.IsDraft.Is(false),
	).Select(
		e.ID, u.AvatarURL.As("avatar"), u.Username, u.DisplayName.As("name"),
		d.Name.As("department_name"), c.Title, e.CreatedAt.As("enrolled_at"),
		chapter.Title.As("last_opened_chapter_title"), e.LastOpenedAt,
	).
		Order(e.CreatedAt.Desc(), e.ID.Desc()).
		Offset(page.Offset()).Limit(page.PageSize).Scan(&rows)
	if err != nil {
		return result, err
	}
	var ids []uint64
	for _, r := range rows {
		if strings.TrimSpace(r.Name) == "" {
			r.Name = r.Username
		}
		result.Items = append(result.Items, r.CourseEnrollmentRecord)
		ids = append(ids, r.ID)
	}
	totals, err := s.progressTotals(ids)
	for i := range result.Items {
		r := &result.Items[i]
		r.LearningProgress = totals[r.ID]
	}
	return result, err
}
