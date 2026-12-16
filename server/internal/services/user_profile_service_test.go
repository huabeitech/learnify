package services

import (
	"context"
	"testing"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/tenant"
)

func TestProfileGlobalUsernameAndAtomicUpdate(t *testing.T) {
	db := openAuthTestDB(t)
	tenant.Register(db)
	user := createAuthTestUser(t, db, "original", constant.UserStatusEnabled)
	global := db.WithContext(tenant.WithOrganization(context.Background(), 0))
	if err := global.Create(&model.User{Username: "platform-taken", UserType: enums.UserTypeAdmin, DisplayName: "Platform", PasswordHash: "hash", Status: constant.UserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := global.Create(&model.Organization{ID: 2, Code: "other", Name: "Other", Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}
	id := uint64(2)
	if err := global.Create(&model.User{Username: "other-taken", OrganizationID: &id, UserType: enums.UserTypeUser, DisplayName: "Other", PasswordHash: "hash", Status: constant.UserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	service := &userService{database: db}
	for _, name := range []string{"platform-taken", "other-taken"} {
		available, err := service.UsernameAvailable(user.ID, name)
		if err != nil || available {
			t.Fatalf("global availability %s: %v %v", name, available, err)
		}
		if err := service.UpdateProfile(user.ID, dto.UpdateProfileRequest{Username: name, DisplayName: "Changed"}); err == nil {
			t.Fatal("accepted duplicate")
		}
	}
	if available, err := service.UsernameAvailable(user.ID, user.Username); err != nil ||
		!available {
		t.Fatalf("own username: %v %v", available, err)
	}
	if err := service.UpdateProfile(user.ID, dto.UpdateProfileRequest{Username: " new-account ", DisplayName: "New Name", Email: "new@example.com", Phone: "123"}); err != nil {
		t.Fatal(err)
	}
	q := service.query()
	stored, err := q.User.Where(q.User.ID.Eq(user.ID)).First()
	if err != nil || stored.Username != "new-account" || stored.DisplayName != "New Name" {
		t.Fatalf("profile not updated: %+v %v", stored, err)
	}
	for _, name := range []string{"", "bad name"} {
		if _, err := service.UsernameAvailable(user.ID, name); err == nil {
			t.Fatal("accepted invalid name")
		}
	}
}
