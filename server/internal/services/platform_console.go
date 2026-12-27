package services

import (
	"context"
	"encoding/json"
	"learnify/server/internal/services/entitlement"
	"strings"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *platformService) Record(
	actor dto.UserResponse,
	org uint64,
	action, target, ip string,
	success bool,
) error {
	return repositories.Use(sqls.DB()).PlatformOperationLog.Create(&model.PlatformOperationLog{
		OperatorID: actor.ID, OperatorName: actor.DisplayName, OrganizationID: org, Action: action, Target: target, ClientIP: ip, Success: success})
}

func (s *platformService) Logs(
	ctx context.Context,
	page dto.PageQuery,
	org uint64,
	keyword string,
) (dto.PageResult[*model.PlatformOperationLog], error) {
	l := repositories.Use(sqls.DB()).PlatformOperationLog
	query := l.WithContext(ctx)
	if org != 0 {
		query = query.Where(l.OrganizationID.Eq(org))
	}
	if keyword != "" {
		query = query.Where(l.OperatorName.Like("%" + keyword + "%"))
	}
	rows, total, err := query.Order(l.ID.Desc()).FindByPage(page.Offset(), page.PageSize)
	return dto.NewPageResult(rows, total), err
}

func (s *platformService) Overview(ctx context.Context) (map[string]int64, error) {
	q := repositories.Use(sqls.DB())
	counts := map[string]func() (int64, error){
		"organizations": q.Organization.WithContext(ctx).Count,
		"enabled": q.Organization.WithContext(ctx).
			Where(q.Organization.Enabled.Is(true)).
			Count,
		"users": q.User.WithContext(ctx).
			Where(q.User.UserType.Eq(string(enums.UserTypeUser))).
			Count,
		"courses": q.Course.WithContext(ctx).Count,
		"exams":   q.Exam.WithContext(ctx).Where(q.Exam.CourseID.IsNull()).Count,
	}
	result := map[string]int64{}
	for k, count := range counts {
		n, err := count()
		if err != nil {
			return nil, err
		}
		result[k] = n
	}
	return result, nil
}

// Enrich only the current page, in a fixed number of queries.
func (s *platformService) OrganizationStats(
	ctx context.Context,
	items []dto.PlatformOrganizationResponse,
) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]uint64, 0, len(items))
	byID := map[uint64]*dto.PlatformOrganizationResponse{}
	for i := range items {
		id := items[i].ID
		ids = append(ids, id)
		byID[id] = &items[i]
	}
	q := repositories.Use(sqls.DB())
	ent := q.OrganizationEntitlement
	rows, err := ent.WithContext(ctx).Where(ent.OrganizationID.In(ids...)).Find()
	if err != nil {
		return err
	}
	for _, row := range rows {
		var p entitlement.Service
		if err := json.Unmarshal([]byte(row.Policy), &p); err != nil {
			return err
		}
		item := byID[row.OrganizationID]
		item.PlanName = p.Name
		item.MemberLimit = p.Members
		item.ServiceEnd = p.End
		switch {
		case p.Start > entitlement.Today():
			item.ServiceStatus = "未生效"
		case !p.Active():
			item.ServiceStatus = "已到期"
		case p.Trial:
			item.ServiceStatus = "试用中"
		default:
			item.ServiceStatus = "服务中"
		}
	}
	u, c, e, r, ur := q.User, q.Course, q.Exam, q.Role, q.UserRole
	type count struct {
		OrganizationID uint64
		Total          int64
	}
	var users, courses, exams []count
	if err := u.WithContext(ctx).Select(u.OrganizationID, u.ID.Count().As("total")).Where(u.OrganizationID.In(ids...), u.UserType.Eq(string(enums.UserTypeUser))).Group(u.OrganizationID).Scan(&users); err != nil {
		return err
	}
	if err := c.WithContext(ctx).Select(c.OrganizationID, c.ID.Count().As("total")).Where(c.OrganizationID.In(ids...)).Group(c.OrganizationID).Scan(&courses); err != nil {
		return err
	}
	if err := e.WithContext(ctx).Select(e.OrganizationID, e.ID.Count().As("total")).Where(e.OrganizationID.In(ids...), e.CourseID.IsNull()).Group(e.OrganizationID).Scan(&exams); err != nil {
		return err
	}
	for _, v := range users {
		byID[v.OrganizationID].Users = v.Total
	}
	for _, v := range courses {
		byID[v.OrganizationID].Courses = v.Total
	}
	for _, v := range exams {
		byID[v.OrganizationID].Exams = v.Total
	}
	admins, err := u.WithContext(ctx).
		Select(u.OrganizationID, u.DisplayName).
		Join(ur, ur.UserID.EqCol(u.ID), ur.OrganizationID.EqCol(u.OrganizationID)).
		Join(r, r.ID.EqCol(ur.RoleID), r.OrganizationID.EqCol(ur.OrganizationID)).
		Where(u.OrganizationID.In(ids...), r.RoleType.Eq(string(enums.RoleTypeOrgAdmin))).
		Order(u.ID).
		Find()
	if err != nil {
		return err
	}
	for _, a := range admins {
		org := byID[a.TenantID()]
		org.Admins = append(org.Admins, a.DisplayName)
	}
	return nil
}

func (s *platformService) SetStatus(
	ctx context.Context,
	org uint64,
	actor, id string,
	status constant.UserStatus,
) error {
	return sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		if _, err := q.Organization.Clauses(clause.Locking{Strength: "UPDATE"}).Where(q.Organization.ID.Eq(org)).First(); err != nil {
			return err
		}
		if _, err := q.User.Where(q.User.ID.Eq(id), q.User.OrganizationID.Eq(org), q.User.UserType.Eq(string(enums.UserTypeUser))).First(); err != nil {
			return err
		}
		return UserService.WithDB(tx).
			WithContext(tenant.WithOrganization(ctx, org)).
			setUserStatus(actor, id, status)
	})
}

func (s *platformService) Member(
	ctx context.Context,
	org uint64,
	id string,
) (dto.UserResponse, error) {
	scoped := UserService.WithContext(tenant.WithOrganization(ctx, org))
	u := scoped.query().User
	user, err := u.Where(u.ID.Eq(id), u.OrganizationID.Eq(org), u.UserType.Eq(string(enums.UserTypeUser))).
		First()
	if err != nil {
		return dto.UserResponse{}, err
	}
	detail, err := scoped.userDetail(*user, false)
	if err == nil && user.DepartmentID != nil {
		d := scoped.query().Department
		dept, e := d.Where(d.ID.Eq(*user.DepartmentID)).First()
		if e != nil {
			return detail, e
		}
		detail.DepartmentName = dept.Name
	}
	return detail, err
}

func (s *platformService) Profile(id, name, phone string) error {
	name, phone = strings.TrimSpace(name), strings.TrimSpace(phone)
	if name == "" || len([]rune(name)) > 64 || len([]rune(phone)) > 32 {
		return httpx.NewError(httpx.CodeInvalidParam, "请检查姓名与手机号长度")
	}
	u := repositories.Use(sqls.DB()).User
	return affected(
		u.Where(u.ID.Eq(id), u.UserType.Eq(string(enums.UserTypeAdmin))).
			UpdateSimple(u.DisplayName.Value(name), u.Phone.Value(phone)),
	)
}

func (s *platformService) OrganizationOptions(
	ctx context.Context,
) ([]dto.OrganizationOption, error) {
	o := repositories.Use(sqls.DB()).Organization
	rows := []dto.OrganizationOption{}
	err := o.WithContext(ctx).Select(o.ID, o.Name, o.Code).Order(o.Name, o.ID).Scan(&rows)
	return rows, err
}

func (s *platformService) EditMember(
	ctx context.Context,
	org uint64,
	id string,
	input dto.UpdateProfileRequest,
) error {
	scoped := UserService.WithContext(tenant.WithOrganization(ctx, org))
	u := scoped.query().User
	if _, err := u.Select(u.ID).Where(u.ID.Eq(id), u.OrganizationID.Eq(org), u.UserType.Eq(string(enums.UserTypeUser))).First(); err != nil {
		return err
	}
	return scoped.UpdateProfile(id, input)
}
