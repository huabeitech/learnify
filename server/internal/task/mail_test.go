package task

import (
	"context"
	"learnify/server/internal/mail"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestMailRetryAndFailure(t *testing.T) {
	db, e := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	if e != nil {
		t.Fatal(e)
	}
	if e = db.AutoMigrate(&model.MailAttempt{}, &model.MailRecord{}, &model.AccountActivation{}); e != nil {
		t.Fatal(e)
	}
	a := model.AccountActivation{Version: 1, ExpiresAt: time.Now().Add(time.Hour)}
	if e = db.Create(&a).Error; e != nil {
		t.Fatal(e)
	}
	for i, want := range []string{"sent", "failed", "failed"} {
		version := int64(i + 1)
		if e = db.Model(&a).Update("version", version).Error; e != nil {
			t.Fatal(e)
		}
		r := model.MailRecord{
			Type:             enums.MailTypeActivation,
			BusinessID:       a.ID,
			BusinessVersion:  version,
			Status:           "pending",
			PayloadEncrypted: "test",
		}
		if e = db.Create(&r).Error; e != nil {
			t.Fatal(e)
		}
		attempts := []int{2, 1, 5}[i]
		for n := 1; n <= attempts; n++ {
			if e = db.Model(&r).Update("next_attempt_at", time.Now().Add(-time.Hour)).Error; e != nil {
				t.Fatal(e)
			}
			send := func(context.Context, *model.MailRecord) *mail.Failure {
				if i == 0 && n == 2 {
					return nil
				}
				return &mail.Failure{Message: "failure", Permanent: i == 1}
			}
			if e = runMail(context.Background(), db, send); e != nil {
				t.Fatal(e)
			}
			if e = db.First(&r, r.ID).Error; e != nil || r.Attempts != n {
				t.Fatal("attempt count", e)
			}
			if n < attempts &&
				(r.Status != "retrying" || r.PayloadEncrypted == "" || r.NextAttemptAt.Before(time.Now())) {
				t.Fatal("retry not scheduled")
			}
		}
		if string(r.Status) != want || r.PayloadEncrypted != "" {
			t.Fatal("terminal", r.Status)
		}
		var count int64
		if e = db.Model(&model.MailAttempt{}).Where("mail_record_id=?", r.ID).Count(&count).Error; e != nil ||
			count != int64(attempts) {
			t.Fatal("history", e)
		}
	}
	rejected := model.MailRecord{
		Type: enums.MailTypeTrialRejected, BusinessID: a.ID, Status: enums.MailStatusPending,
		Recipient: "applicant@example.test",
	}
	if e = db.Create(&rejected).Error; e != nil {
		t.Fatal(e)
	}
	send := func(_ context.Context, record *model.MailRecord) *mail.Failure {
		if record.ID != rejected.ID || record.Recipient != rejected.Recipient {
			t.Fatalf("unexpected delivery: %+v", record)
		}
		return nil
	}
	if e = runMail(context.Background(), db, send); e != nil {
		t.Fatal(e)
	}
	if e = db.First(&rejected, rejected.ID).Error; e != nil ||
		rejected.Status != enums.MailStatusSent {
		t.Fatalf("rejection delivery status: %s, err: %v", rejected.Status, e)
	}

}
