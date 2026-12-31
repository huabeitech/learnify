package services

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/tenant"
)

func TestInvitationJoin(t *testing.T) {
	ctx := context.Background()
	db := openAuthTestDB(t).WithContext(ctx)
	sqls.SetDB(db)
	cfg := config.Config{
		PublicWebURL:      "https://app.example.com",
		MailEncryptionKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
		SMTP: config.SMTPConfig{
			Host:     "localhost",
			Port:     465,
			Username: "test",
			Password: "test",
			From:     "school@example.com",
		},
	}
	config.SetCurrent(&cfg)
	t.Cleanup(func() { sqls.SetDB(nil); config.SetCurrent(nil) })
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	const password = "Hello2027"
	org, e := OrganizationService.Create(
		ctx,
		"school",
		"学校",
		dto.CreateUserRequest{Username: "teacher", Password: password},
	)
	must(e)
	scoped := tenant.DB(db, tenant.WithOrganization(ctx, org.ID))
	var owner model.User
	must(scoped.First(&owner).Error)
	s := NewScope(scoped, owner.ID)
	dept := model.Department{Name: "前端组"}
	must(s.Q.Department.Create(&dept))
	var code string
	service := invitationService{
		codes: registrationService{
			send: func(_ context.Context, _ string, value string) error { code = value; return nil },
		},
	}
	create := func(limit int) dto.Invitation {
		t.Helper()
		v, err := service.Create(
			s,
			dto.InvitationInput{DepartmentID: dept.ID, Note: "内部备注", Days: 7, MaxUses: limit},
		)
		must(err)
		return v
	}
	first, second := create(1), create(0)
	token := func(v dto.Invitation) string { return strings.TrimPrefix(v.Link, cfg.PublicWebURL+"/join/") }
	input := dto.InvitationJoin{
		Token:        token(first),
		Registration: dto.Registration{Name: " 林晓 ", Email: "Lin@example.com", Password: password},
	}
	info, e := service.Preview(ctx, input.Token)
	must(e)
	if info.Department != "前端组" || info.Organization != "学校" {
		t.Fatal(info)
	}
	// 错误次数上限按邮箱记录，达到上限后正确的验证码也应失效。
	blocked := input
	blocked.Email = "blocked@example.com"
	must(service.SendCode(ctx, blocked, "localhost"))
	blocked.Code = "000000"
	if code == blocked.Code {
		blocked.Code = "111111"
	}
	for range 5 {
		if _, err := service.Verify(ctx, blocked); err == nil {
			t.Fatal("错误验证码通过验证")
		}
	}
	blocked.Code = code
	if _, err := service.Verify(ctx, blocked); err == nil {
		t.Fatal("达到错误次数上限后验证码仍可使用")
	}

	must(service.SendCode(ctx, input, "localhost"))
	if service.SendCode(ctx, input, "localhost") == nil {
		t.Fatal("未限制重复发送")
	}
	input.Code = code
	other := input
	other.Token = token(second)
	if _, err := service.Verify(ctx, other); err == nil {
		t.Fatal("验证码跨邀请使用")
	}
	cfg.CloudRegistration = true
	if _, err := RegistrationService.Verify(ctx, input.Registration); err == nil {
		t.Fatal("邀请验证码可用于创建组织")
	}
	proof, e := service.Verify(ctx, input)
	must(e)
	if proof.Existing || proof.Ticket == "" {
		t.Fatal("没有生成凭据")
	}
	if _, err := service.Verify(ctx, input); err == nil {
		t.Fatal("验证码重复使用")
	}
	input.Ticket = proof.Ticket
	if _, err := RegistrationService.Complete(ctx, input.Registration, dto.RequestMeta{}); err == nil ||
		!strings.Contains(err.Error(), "验证已失效") {
		t.Fatalf("云端注册接受邀请凭据: %v", err)
	}
	cfg.CloudRegistration = false
	reject := func(in dto.InvitationJoin) {
		t.Helper()
		if _, err := service.Join(ctx, in, dto.RequestMeta{}); err == nil {
			t.Fatal("意外加入成功")
		}
	}
	for _, modify := range []func(*dto.InvitationJoin){
		func(v *dto.InvitationJoin) { v.Name = " " },
		func(v *dto.InvitationJoin) { v.Password = "weak" },
		func(v *dto.InvitationJoin) { v.Ticket = "" },
		func(v *dto.InvitationJoin) { v.Email = "" },
		func(v *dto.InvitationJoin) { v.Email = "other@example.com" },
		func(v *dto.InvitationJoin) { v.Token = other.Token },
	} {
		bad := input
		modify(&bad)
		reject(bad)
	}
	joined, e := service.Join(ctx, input, dto.RequestMeta{})
	must(e)
	u := joined.User
	if u.IsOrgAdmin || len(u.RoleIDs) != 0 || u.MustChangePassword || joined.AccessToken == "" ||
		u.DisplayName != "林晓" ||
		text(u.Email) != "lin@example.com" ||
		*u.DepartmentID != dept.ID ||
		*u.OrganizationID != org.ID {
		t.Fatal("组织、部门或身份有误")
	}
	if _, err := service.Preview(ctx, input.Token); err == nil {
		t.Fatal("邀请应已满员")
	}
	_, e = AuthService.Login(
		ctx,
		"lin@example.com",
		password,
		dto.RequestMeta{},
		enums.UserTypeUser,
	)
	must(e)
	page := dto.PageQuery{Page: 1, PageSize: 10}
	list, e := service.List(s, page, "前端", "full")
	must(e)
	if list.Total != 1 || list.Items[0].Joined != 1 {
		t.Fatal("人数或筛选有误")
	}
	members, e := service.Members(s, first.ID, page)
	must(e)
	if members.Total != 1 || members.Items[0].Email != "lin@example.com" {
		t.Fatal("未记录入组")
	}
	must(
		db.Model(&model.RegistrationChallenge{}).
			Where("email=?", "lin@example.com").
			Update("sent_at", time.Now().Add(-time.Hour)).
			Error,
	)
	must(service.SendCode(ctx, other, "localhost"))
	other.Code = code
	existing, e := service.Verify(ctx, other)
	must(e)
	if !existing.Existing || !existing.SameOrganization || existing.Ticket != "" {
		t.Fatal("允许重复注册")
	}
	must(service.Revoke(s, second.ID))
	if _, err := service.Preview(ctx, other.Token); err == nil {
		t.Fatal("撤销未生效")
	}
	third := create(0)
	must(
		db.Model(&model.Invitation{}).
			Where("id=?", third.ID).
			Update("expires_at", time.Now().Add(-time.Minute)).
			Error,
	)
	if _, err := service.Preview(ctx, token(third)); err == nil {
		t.Fatal("未检查有效期")
	}
	fourth := create(0)
	must(db.Delete(&dept).Error)
	if _, err := service.Preview(ctx, token(fourth)); err == nil {
		t.Fatal("部门删除后仍可加入")
	}
}
