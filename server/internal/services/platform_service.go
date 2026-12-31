package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/mail"
	"strings"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/renders"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"golang.org/x/crypto/bcrypt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var PlatformService = &platformService{}

type platformService struct{ accountScope }

func (s *platformService) WithDB(db *gorm.DB) *platformService {
	return &platformService{accountScope{database: db}}
}

func (s *platformService) Organizations(
	ctx context.Context,
	page dto.PageQuery,
	keyword, status string,
) ([]*model.Organization, int64, error) {
	q := s.query()
	query := q.Organization.WithContext(ctx)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		query = query.Where(
			q.Organization.WithContext(ctx).
				Where(q.Organization.Name.Like("%" + keyword + "%")).
				Or(q.Organization.Code.Like("%" + keyword + "%")),
		)
	}
	if status != "" {
		if status != "enabled" && status != "disabled" {
			return nil, 0, httpx.NewError(httpx.CodeInvalidParam, "组织状态错误")
		}
		query = query.Where(q.Organization.Enabled.Is(status == "enabled"))
	}
	return query.Order(q.Organization.ID.Desc()).FindByPage(page.Offset(), page.PageSize)
}

func (s *platformService) Organization(
	ctx context.Context,
	id uint64,
) (*model.Organization, error) {
	q := s.query()
	return q.Organization.WithContext(ctx).Where(q.Organization.ID.Eq(id)).First()
}
func (s *platformService) RenameOrganization(ctx context.Context, id uint64, name string) error {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 128 {
		return httpx.NewError(httpx.CodeInvalidParam, "组织名称不能为空且不能超过128字")
	}
	q := s.query()
	return sqls.Affected(
		q.Organization.WithContext(ctx).
			Where(q.Organization.ID.Eq(id)).
			UpdateSimple(q.Organization.Name.Value(name)),
	)
}

func (s *platformService) SetOrganizationEnabled(
	ctx context.Context,
	id uint64,
	enabled bool,
) error {
	return s.db().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		if err := sqls.Affected(q.Organization.Where(q.Organization.ID.Eq(id)).UpdateSimple(q.Organization.Enabled.Value(enabled))); err != nil {
			return err
		}
		if enabled {
			return nil
		}
		users, err := q.User.Where(q.User.OrganizationID.Eq(id)).
			Find()
		if err != nil {
			return err
		}
		ids := make([]string, 0, len(users))
		for _, user := range users {
			ids = append(ids, user.ID)
		}
		if len(ids) == 0 {
			return nil
		}
		_, err = q.LoginSession.Where(q.LoginSession.UserID.In(ids...), q.LoginSession.Entry.Eq(string(enums.UserTypeUser)), q.LoginSession.RevokedAt.IsNull()).
			UpdateSimple(q.LoginSession.RevokedAt.Value(time.Now()))
		return err
	})
}

func (s *platformService) OrganizationOptions(
	ctx context.Context,
) ([]dto.OrganizationOption, error) {
	o := s.query().Organization
	rows := []dto.OrganizationOption{}
	err := o.WithContext(ctx).Select(o.ID, o.Name, o.Code).Order(o.Name, o.ID).Scan(&rows)
	return rows, err
}

func (s *platformService) organizationUsers(ctx context.Context, orgID uint64) *userService {
	return UserService.WithDB(tenant.DB(s.db(), tenant.WithOrganization(ctx, orgID)))
}

func (s *platformService) Users(ctx context.Context, orgID uint64) ([]dto.UserResponse, error) {
	if _, err := s.Organization(ctx, orgID); err != nil {
		return nil, err
	}
	return s.organizationUsers(ctx, orgID).listAll()
}

func (s *platformService) ResetPassword(
	ctx context.Context,
	orgID uint64, userID string,
	password string,
) error {
	if err := validatePassword(password); err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "密码至少8位且包含字母与数字")
	}
	if _, err := s.Organization(ctx, orgID); err != nil {
		return err
	}
	return s.organizationUsers(ctx, orgID).resetPassword(userID, password)
}

func (s *platformService) ListUsers(
	ctx context.Context,
	input dto.PlatformUserQuery,
) (dto.PageResult[dto.PlatformUserResponse], error) {
	q := s.query()
	query := q.User.WithContext(ctx)
	if input.UserID != "" {
		query = query.Where(q.User.ID.Eq(input.UserID))
	}
	if input.OrganizationID != 0 {
		if _, err := s.Organization(ctx, input.OrganizationID); err != nil {
			return dto.PageResult[dto.PlatformUserResponse]{}, err
		}
		query = query.Where(q.User.OrganizationID.Eq(input.OrganizationID))
	}
	if input.UserType != "" {
		query = query.Where(q.User.UserType.Eq(string(input.UserType)))
	}
	if input.Status != 0 {
		query = query.Where(q.User.Status.Eq(int16(input.Status)))
	}
	if keyword := strings.TrimSpace(input.Keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		query = query.Where(q.User.WithContext(ctx).Where(q.User.Username.Like(pattern)).
			Or(q.User.DisplayName.Like(pattern)).
			Or(q.User.Email.Like(pattern)).Or(q.User.Phone.Like(pattern)))
	}
	values, total, err := query.Order(q.User.ID.Desc()).FindByPage(input.Offset(), input.PageSize)
	if err != nil {
		return dto.PageResult[dto.PlatformUserResponse]{}, err
	}
	ids := make([]uint64, 0, len(values))
	for _, value := range values {
		if value.OrganizationID != nil {
			ids = append(ids, *value.OrganizationID)
		}
	}
	names := map[uint64]string{}
	if len(ids) > 0 {
		o := q.Organization
		orgs, err := o.WithContext(ctx).Select(o.ID, o.Name).Where(o.ID.In(ids...)).Find()
		if err != nil {
			return dto.PageResult[dto.PlatformUserResponse]{}, err
		}
		for _, org := range orgs {
			names[org.ID] = org.Name
		}
	}
	return renders.PlatformUsers(values, names, total), nil
}

func (s *platformService) SetStatus(
	ctx context.Context,
	org uint64,
	actor, id string,
	status constant.UserStatus,
) error {
	return s.db().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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
	scoped := s.organizationUsers(ctx, org)
	u := scoped.query().User
	user, err := u.Where(u.ID.Eq(id), u.OrganizationID.Eq(org), u.UserType.Eq(string(enums.UserTypeUser))).
		First()
	if err != nil {
		return dto.UserResponse{}, err
	}
	detail, err := userDetail(scoped.db(), *user, false)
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

func (s *platformService) EditMember(
	ctx context.Context,
	org uint64,
	id string,
	input dto.AdminUpdateUserRequest,
) error {
	scoped := s.organizationUsers(ctx, org)
	username := normalizeUsername(input.Username)
	err := scoped.db().Transaction(func(tx *gorm.DB) error {
		svc := scoped.WithDB(tx)
		u := svc.query().User
		user, err := u.Clauses(lock).
			Where(u.ID.Eq(id), u.OrganizationID.Eq(org), u.UserType.Eq(string(enums.UserTypeUser))).
			First()
		if err != nil {
			return err
		}
		if username != user.UsernameText() {
			if err := svc.checkUsername(id, username); err != nil {
				return err
			}
			if err := sqls.Affected(u.Where(u.ID.Eq(id)).UpdateSimple(u.Username.Value(username))); err != nil {
				return err
			}
		}
		_, err = svc.updateUser(
			id,
			dto.UpdateUserRequest{
				DisplayName: input.DisplayName,
				Phone:       input.Phone,
				Email:       input.Email,
			},
		)
		return err
	})
	return scoped.userWriteError(err, id, username, httpx.CodeInvalidParam)
}

// EnsurePlatformAdmin provisions once; existing accounts and passwords are never overwritten.
func (s *platformService) EnsurePlatformAdmin(ctx context.Context) error {
	input := config.Current().Auth.InitialAdmin
	username := normalizeUsername(input.Username)
	email := strings.TrimSpace(input.Email)
	q := s.query()
	// 初始管理员可以改名，不能再根据配置中的旧用户名重复初始化。
	count, err := q.User.WithContext(ctx).
		Where(q.User.UserType.Eq(string(enums.UserTypeAdmin))).
		Count()
	if err != nil || count > 0 {
		return err
	}
	if username == "" && input.Password == "" && email == "" {
		return errors.New(
			"configure auth.initialAdmin username, email and password to create the first platform administrator",
		)
	}
	if username == "" || input.Password == "" {
		return errors.New(
			"platform administrator username and password must be configured together",
		)
	}
	if !usernamePattern.MatchString(username) {
		return invalid(usernameFormatError)
	}
	existing, err := q.User.WithContext(ctx).Where(q.User.Username.Eq(username)).First()
	if err == nil {
		if existing.UserType != enums.UserTypeAdmin {
			return errors.New("platform administrator username is already a tenant user")
		}
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return errors.New(
			"a valid auth.initialAdmin.email is required for platform administrator login",
		)
	}
	_, err = s.createAdministrator(ctx, username, username, email, "", input.Password)
	return err
}

func (s *platformService) createAdministrator(
	ctx context.Context,
	username, name, email, phone, password string,
) (string, error) {
	if err := validatePassword(password); err != nil {
		return "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	now := time.Now()
	user := &model.User{
		Username: &username, DisplayName: name, Email: &email, Phone: phone,
		UserType: enums.UserTypeAdmin, Status: constant.UserStatusEnabled,
		PasswordHash: string(hash), PasswordChangedAt: &now,
	}
	err = s.query().User.WithContext(ctx).Create(user)
	return user.ID, err
}

func (s *platformService) SaveAdministrator(
	ctx context.Context,
	id string,
	in dto.CreateUserRequest,
) (string, error) {
	name, email, phone := strings.TrimSpace(
		in.DisplayName,
	), strings.TrimSpace(
		in.Email,
	), strings.TrimSpace(
		in.Phone,
	)
	if email == "" {
		return id, httpx.NewError(httpx.CodeInvalidParam, "请填写登录邮箱")
	}
	if err := validateProfileFields(name, email, phone); err != nil {
		return id, err
	}
	svc := UserService.WithDB(s.db().WithContext(ctx))
	username := normalizeUsername(in.Username)
	if err := svc.checkUsername(id, username); err != nil {
		return id, err
	}
	if id != "" {
		u := svc.query().User
		err := sqls.Affected(u.WithContext(ctx).
			Where(u.ID.Eq(id), u.UserType.Eq(string(enums.UserTypeAdmin))).
			UpdateSimple(u.Username.Value(username), u.DisplayName.Value(name), u.Email.Value(email), u.Phone.Value(phone)),
		)
		return id, svc.userWriteError(err, id, username, httpx.CodeInvalidParam)
	}
	id, err := s.createAdministrator(ctx, username, name, email, phone, in.Password)
	return id, svc.userWriteError(err, "", username, httpx.CodeInvalidParam)
}

func (s *platformService) ResetAdministratorPassword(
	ctx context.Context,
	actor, id, password string,
) error {
	if actor == id {
		return httpx.NewError(httpx.CodeInvalidParam, "请在个人资料中修改自己的密码")
	}
	if err := validatePassword(password); err != nil {
		return err
	}
	u := s.query().User
	if _, err := u.WithContext(ctx).Where(u.ID.Eq(id), u.UserType.Eq(string(enums.UserTypeAdmin))).First(); err != nil {
		return err
	}
	return UserService.WithDB(s.db().WithContext(ctx)).updatePassword(id, password, false)
}

func (s *platformService) SetAdministratorStatus(
	ctx context.Context,
	actor, id string,
	status constant.UserStatus,
) error {
	if status != constant.UserStatusEnabled && status != constant.UserStatusDisabled {
		return httpx.NewError(httpx.CodeInvalidParam, "管理员状态无效")
	}
	if actor == id {
		return httpx.NewError(httpx.CodeInvalidParam, "不能停用当前管理员")
	}
	return s.db().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		u := q.User
		// 按固定顺序锁定操作者与目标，防止两名管理员并发互相停用。
		rows, err := u.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(u.UserType.Eq(string(enums.UserTypeAdmin)), u.ID.In(actor, id)).
			Order(u.ID).
			Find()
		if err != nil {
			return err
		}
		if len(rows) != 2 {
			return gorm.ErrRecordNotFound
		}
		for _, row := range rows {
			if row.ID == actor && row.Status != constant.UserStatusEnabled {
				return httpx.NewError(httpx.CodeForbidden, "当前管理员已停用")
			}
		}
		if err := sqls.Affected(u.Where(u.ID.Eq(id)).UpdateSimple(u.Status.Value(int16(status)))); err != nil {
			return err
		}
		if status == constant.UserStatusDisabled {
			l := q.LoginSession
			_, err = l.Where(l.UserID.Eq(id), l.RevokedAt.IsNull()).Update(l.RevokedAt, time.Now())
		}
		return err
	})
}

func (s *platformService) Profile(id, name, phone string) error {
	name, phone = strings.TrimSpace(name), strings.TrimSpace(phone)
	if name == "" || len([]rune(name)) > 64 || len([]rune(phone)) > 32 {
		return httpx.NewError(httpx.CodeInvalidParam, "请检查姓名与手机号长度")
	}
	u := s.query().User
	return sqls.Affected(
		u.Where(u.ID.Eq(id), u.UserType.Eq(string(enums.UserTypeAdmin))).
			UpdateSimple(u.DisplayName.Value(name), u.Phone.Value(phone)),
	)
}

func (s *platformService) Overview(ctx context.Context) (dto.PlatformOverview, error) {
	q := s.query()
	var out dto.PlatformOverview
	var err error
	out.Organizations, err = q.Organization.WithContext(ctx).Count()
	if err != nil {
		return out, err
	}
	out.Enabled, err = q.Organization.WithContext(ctx).
		Where(q.Organization.Enabled.Is(true)).
		Count()
	if err != nil {
		return out, err
	}
	out.Users, err = q.User.WithContext(ctx).
		Where(q.User.UserType.Eq(string(enums.UserTypeUser))).
		Count()
	if err != nil {
		return out, err
	}
	out.Courses, err = q.Course.WithContext(ctx).Count()
	if err != nil {
		return out, err
	}
	out.Exams, err = q.Exam.WithContext(ctx).Where(q.Exam.CourseID.IsNull()).Count()
	return out, err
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
	q := s.query()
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
		case p.End != "" && p.End < entitlement.Today():
			item.ServiceStatus = "宽限期"
		case p.Edition == enums.PlanEditionTrial:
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
	if err := u.WithContext(ctx).Select(u.OrganizationID, u.ID.Count().As("total")).Where(u.OrganizationID.In(ids...), u.UserType.Eq(string(enums.UserTypeUser)), u.Status.Eq(int16(constant.UserStatusEnabled))).Group(u.OrganizationID).Scan(&users); err != nil {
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

func (s *platformService) Record(
	actor dto.UserResponse,
	org uint64,
	action, target, ip string,
	success bool,
) error {
	return s.query().PlatformOperationLog.Create(&model.PlatformOperationLog{
		OperatorID: actor.ID, OperatorName: actor.DisplayName, OrganizationID: org, Action: action, Target: target, ClientIP: ip, Success: success})
}

func (s *platformService) Logs(
	ctx context.Context,
	page dto.PageQuery,
	org uint64,
	keyword string,
) (dto.PageResult[dto.PlatformOperationLog], error) {
	l := s.query().PlatformOperationLog
	query := l.WithContext(ctx)
	if org != 0 {
		query = query.Where(l.OrganizationID.Eq(org))
	}
	if keyword != "" {
		query = query.Where(l.OperatorName.Like("%" + keyword + "%"))
	}
	total, err := query.Count()
	if err != nil {
		return dto.PageResult[dto.PlatformOperationLog]{}, err
	}
	var rows []dto.PlatformOperationLog
	err = query.Order(l.ID.Desc()).Offset(page.Offset()).Limit(page.PageSize).Scan(&rows)
	return dto.NewPageResult(rows, total), err
}
