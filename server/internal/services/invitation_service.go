package services

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	mailer "learnify/server/internal/mail"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"gorm.io/gen/field"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type invitationService struct{}

var InvitationService = &invitationService{}

const (
	maxInvitationUses = 99999
	maxInvitationNote = 32
)

func (*invitationService) Options(s *Scope) (dto.InvitationOptions, error) {
	id := tenant.ID(s.DB)
	service, _, err := entitlement.Load(s.DB, id, false)
	if err != nil {
		return dto.InvitationOptions{}, err
	}
	remaining := service.Members
	if remaining >= 0 {
		used, e := entitlement.EnabledMembers(s.DB, id)
		if e != nil {
			return dto.InvitationOptions{}, e
		}
		remaining = max(remaining-used, 0)
	}
	return dto.InvitationOptions{Remaining: remaining, MailReady: mailer.Validate() == nil}, nil
}

func invitationView(row *model.Invitation, creator string) dto.Invitation {
	v := dto.Invitation{
		ID: row.ID,
		InvitationInput: dto.InvitationInput{
			Note:         row.Note,
			Days:         row.Days,
			MaxUses:      row.MaxUses,
			DepartmentID: row.DepartmentID,
		},
		Joined:    row.Joined,
		CreatedAt: row.CreatedAt,
		CreatedBy: creator,
		ExpiresAt: row.ExpiresAt,
		RevokedAt: row.RevokedAt,
	}
	if row.RevokedAt == nil {
		v.Link = strings.TrimRight(config.Current().PublicWebURL, "/") + "/join/" + row.Token
	}
	return v
}

func (*invitationService) Create(s *Scope, in dto.InvitationInput) (dto.Invitation, error) {
	var out dto.Invitation
	in.Note = strings.TrimSpace(in.Note)
	if !slices.Contains([]int{0, 1, 7, 30}, in.Days) || in.MaxUses < 0 ||
		in.MaxUses > maxInvitationUses ||
		utf8.RuneCountInString(in.Note) > maxInvitationNote {
		return out, invalid("请检查邀请有效期、人数和备注")
	}
	if e := mailer.Validate(); e != nil {
		return out, e
	}
	err := govern(
		s.DB,
		s.User,
		constant.PermissionUserCreate,
		0,
		func(scope accountScope, actor dto.UserResponse) error {
			q := scope.query()
			if in.DepartmentID != 0 {
				d := q.Department
				if _, e := d.Where(d.ID.Eq(in.DepartmentID)).First(); e != nil {
					return e
				}
			}
			token, e := newToken()
			if e != nil {
				return e
			}
			row := &model.Invitation{
				OrganizationID: tenant.ID(s.DB),
				DepartmentID:   in.DepartmentID,
				Note:           in.Note,
				Days:           in.Days,
				MaxUses:        in.MaxUses,
				CreatedBy:      actor.ID,
				Token:          token,
				CreatedAt:      time.Now(),
			}
			if in.Days != 0 {
				row.ExpiresAt = ptr(row.CreatedAt.AddDate(0, 0, in.Days))
			}
			if e = q.Invitation.Create(row); e != nil {
				return e
			}
			out = invitationView(row, actor.DisplayName)
			return nil
		},
	)
	return out, err
}

func (*invitationService) Revoke(s *Scope, id uint64) error {
	return govern(
		s.DB,
		s.User,
		constant.PermissionUserCreate,
		id,
		func(scope accountScope, actor dto.UserResponse) error {
			a := scope.query().Invitation
			return sqls.Affected(
				a.Where(a.ID.Eq(id), a.RevokedAt.IsNull()).
					UpdateSimple(a.RevokedAt.Value(time.Now()), a.RevokedBy.Value(actor.ID)),
			)
		},
	)
}

func (*invitationService) List(
	s *Scope,
	page dto.PageQuery,
	keyword, status string,
) (dto.PageResult[dto.Invitation], error) {
	var out dto.PageResult[dto.Invitation]
	a, d, u := s.Q.Invitation, s.Q.Department, s.Q.User
	query := a.Order(a.ID.Desc())
	if keyword = strings.ToLower(strings.TrimSpace(keyword)); keyword != "" {
		departments := d.Where(repositories.SearchContains(d.Name.Lower(), keyword)).Select(d.ID)
		query = query.Where(
			field.Or(
				repositories.SearchContains(a.Note.Lower(), keyword),
				a.Columns(a.DepartmentID).In(departments),
			),
		)
	}
	now := time.Now()
	validDept := field.Or(a.DepartmentID.Eq(0), a.Columns(a.DepartmentID).In(d.Select(d.ID)))
	live := field.Or(a.ExpiresAt.IsNull(), a.ExpiresAt.Gt(now))
	switch status {
	case "":
	case "revoked":
		query = query.Where(a.RevokedAt.IsNotNull())
	case "invalid":
		query = query.Where(
			a.RevokedAt.IsNull(),
			a.DepartmentID.Neq(0),
			a.Columns(a.DepartmentID).NotIn(d.Select(d.ID)),
		)
	case "expired":
		query = query.Where(a.RevokedAt.IsNull(), validDept, a.ExpiresAt.Lte(now))
	case "full":
		query = query.Where(
			a.RevokedAt.IsNull(),
			validDept,
			live,
			a.MaxUses.Gt(0),
			a.Joined.GteCol(a.MaxUses),
		)
	case "active":
		query = query.Where(
			a.RevokedAt.IsNull(),
			validDept,
			live,
			field.Or(a.MaxUses.Eq(0), a.Joined.LtCol(a.MaxUses)),
		)
	default:
		return out, invalid("邀请状态无效")
	}
	rows, total, e := query.FindByPage(page.Offset(), page.PageSize)
	if e != nil || len(rows) == 0 {
		return dto.NewPageResult([]dto.Invitation{}, total), e
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.CreatedBy)
	}
	creators, e := u.Select(u.ID, u.DisplayName).Where(u.ID.In(ids...)).Find()
	if e != nil {
		return out, e
	}
	names := map[string]string{}
	for _, c := range creators {
		names[c.ID] = c.DisplayName
	}
	items := make([]dto.Invitation, 0, len(rows))
	for _, row := range rows {
		items = append(items, invitationView(row, names[row.CreatedBy]))
	}
	return dto.NewPageResult(items, total), nil
}

func (*invitationService) Members(
	s *Scope,
	id uint64,
	page dto.PageQuery,
) (dto.PageResult[dto.InvitationMember], error) {
	a, u := s.Q.Invitation, s.Q.User
	if _, e := a.Where(a.ID.Eq(id)).First(); e != nil {
		return dto.PageResult[dto.InvitationMember]{}, e
	}
	rows, total, e := u.Where(u.InvitationID.Eq(id)).
		Order(u.CreatedAt.Desc(), u.ID).
		FindByPage(page.Offset(), page.PageSize)
	items := make([]dto.InvitationMember, 0, len(rows))
	for _, m := range rows {
		items = append(
			items,
			dto.InvitationMember{Name: m.DisplayName, Email: text(m.Email), JoinedAt: m.CreatedAt},
		)
	}
	return dto.NewPageResult(items, total), e
}

// 公开入口仅凭随机令牌定位邀请，组织和部门一律取自邀请，不接受客户端指定。
func resolveInvitation(
	db *gorm.DB,
	token string,
	joining bool,
) (*model.Invitation, dto.InvitationPreview, error) {
	var out dto.InvitationPreview
	a := repositories.Use(db).Invitation
	query := a.Where(a.Token.Eq(token))
	if joining {
		query = query.Clauses(lock)
	}
	row, e := query.First()
	if missing(e) || token == "" {
		return nil, out, httpx.NewError(httpx.CodeNotFound, "邀请链接无效，请联系管理员")
	}
	if e != nil {
		return nil, out, e
	}
	if row.RevokedAt != nil {
		return nil, out, conflict("邀请已撤销，请联系管理员重新邀请")
	}
	if row.ExpiresAt != nil && !time.Now().Before(*row.ExpiresAt) {
		return nil, out, conflict("邀请已过期，请联系管理员重新邀请")
	}
	if row.MaxUses > 0 && row.Joined >= row.MaxUses {
		return nil, out, conflict("本次邀请人数已满，请联系管理员")
	}
	q := repositories.Use(db)
	o := q.Organization
	orgQuery := o.Where(o.ID.Eq(row.OrganizationID), o.Enabled.Is(true))
	if joining {
		orgQuery = orgQuery.Clauses(clause.Locking{Strength: "SHARE"})
	}
	org, e := orgQuery.First()
	if missing(e) {
		return nil, out, conflict("组织已停用，请联系管理员")
	}
	if e != nil {
		return nil, out, e
	}
	out.OrganizationID = org.ID
	out.Organization = org.Name
	// 与部门树变更共享组织行锁，部门失效时禁止回退到无部门。
	for id := row.DepartmentID; id != 0; {
		d := q.Department
		dept, err := d.Where(d.ID.Eq(id), d.OrganizationID.Eq(org.ID)).First()
		if missing(err) {
			return nil, out, conflict("邀请部门已失效，请联系管理员重新邀请")
		}
		if err != nil {
			return nil, out, err
		}
		if out.Department != "" {
			out.Department = " / " + out.Department
		}
		out.Department = dept.Name + out.Department
		id = dept.ParentID
	}
	plan, _, e := entitlement.Load(db, org.ID, joining)
	if e != nil {
		return nil, out, e
	}
	if !plan.Active() {
		return nil, out, conflict("组织服务未生效或已到期，请联系管理员")
	}
	// 提交时由 createUser 在同一事务内锁定套餐并校验名额。
	if !joining && plan.Members >= 0 {
		used, e := entitlement.EnabledMembers(db, org.ID)
		if e != nil {
			return nil, out, e
		}
		if used >= plan.Members {
			return nil, out, conflict("当前组织暂无可用学员名额，请联系管理员")
		}
	}
	return row, out, nil
}

func (*invitationService) Preview(
	ctx context.Context,
	token string,
) (dto.InvitationPreview, error) {
	_, out, e := resolveInvitation(sqls.DB().WithContext(ctx), token, false)
	return out, e
}

func (*invitationService) SendCode(ctx context.Context, in dto.InvitationJoin, ip string) error {
	row, _, e := resolveInvitation(sqls.DB().WithContext(ctx), in.Token, false)
	if e != nil {
		return e
	}
	target, err := onboardingTarget(in.Email, row.ID)
	if err != nil {
		return err
	}
	return EmailVerificationService.Send(sqls.DB().WithContext(ctx), target, ip)
}

func (*invitationService) Verify(
	ctx context.Context,
	in dto.InvitationJoin,
) (dto.RegistrationProof, error) {
	row, _, e := resolveInvitation(sqls.DB().WithContext(ctx), in.Token, false)
	if e != nil {
		return dto.RegistrationProof{}, e
	}
	return verifyOnboarding(ctx, in.Registration, row.ID, row.OrganizationID)
}

func (*invitationService) Join(
	ctx context.Context,
	in dto.InvitationJoin,
	meta dto.RequestMeta,
) (dto.LoginResponse, error) {
	var out dto.LoginResponse
	in.Name = strings.TrimSpace(in.Name)
	if e := validateProfileFields(in.Name, strings.TrimSpace(in.Email), ""); e != nil {
		return out, e
	}
	err := sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 同一邀请与撤销互斥，不同邀请由组织权益行串行扣减最后一个名额。
		row, _, e := resolveInvitation(tx, in.Token, true)
		if e != nil {
			return e
		}
		target, e := onboardingTarget(in.Email, row.ID)
		if e != nil {
			return e
		}
		if e = consumeOnboarding(tx, target, in.Ticket); e != nil {
			return e
		}
		scoped := tenant.WithOrganization(ctx, row.OrganizationID)
		db := tenant.DB(tx, scoped)
		user, e := UserService.WithDB(db).createUser(dto.CreateUserRequest{
			Username:     registrationUsername(),
			DisplayName:  in.Name,
			Email:        target.email,
			Password:     in.Password,
			DepartmentID: &row.DepartmentID,
		}, &row.ID)
		if e != nil {
			return e
		}
		a := repositories.Use(db).Invitation
		if e = sqls.Affected(a.Where(a.ID.Eq(row.ID)).UpdateSimple(a.Joined.Add(1))); e != nil {
			return e
		}
		out, e = AuthService.withDB(db).
			issueSession(scoped, user, meta, enums.UserTypeUser, "password", nil)
		return e
	})
	return out, UserService.userWriteError(err, "", "", httpx.CodeConflict)
}
