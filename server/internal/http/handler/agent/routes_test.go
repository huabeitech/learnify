package agent

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"learnify/server/internal/aitask"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"
	"learnify/shared/agentapi"
)

func testWorker(t *testing.T, db *gorm.DB) aitask.Worker {
	t.Helper()
	w := aitask.Worker{
		ID:           uuid.NewString(),
		Capabilities: []string{"text", "pdf", "docx"},
		Registry:     aitask.Registry{services.PaperAgentKey: services.PaperTask()},
	}
	if err := w.Report(db, model.AIWorker{StartedAt: time.Now(), Status: "ready", Capacity: 1}); err != nil {
		t.Fatal(err)
	}
	return w
}

func testOrganization(t *testing.T) (*gorm.DB, *services.Scope) {
	t.Helper()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	db, e := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	must(e)
	sqls.SetDB(db)
	t.Cleanup(func() { sqls.SetDB(nil) })
	pool, e := db.DB()
	must(e)
	pool.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = pool.Close() })
	must(db.AutoMigrate(model.Models...))
	org := model.Organization{Name: "样例", Code: "one"}
	must(db.Create(&org).Error)
	must(entitlement.Provision(db, org.ID, 0))
	must(db.Create(&model.AIModelRate{Model: "*", InputRate: 100, OutputRate: 100}).Error)
	ctx := tenant.WithOrganization(t.Context(), org.ID)
	scoped := tenant.DB(db, ctx)
	q := repositories.Use(scoped)
	actor := model.User{Username: new("editor")}
	must(q.User.Create(&actor))
	role := model.Role{RoleType: enums.RoleTypeOrgAdmin}
	must(q.Role.Create(&role))
	must(q.UserRole.Create(&model.UserRole{UserID: actor.ID, RoleID: role.ID}))
	return db, services.NewScope(scoped, actor.ID)
}

type remoteTest struct {
	t                          *testing.T
	router                     *gin.Engine
	token, worker, lease, base string
}

func (r *remoteTest) call(method, path, id string, body any, status int, dest any) {
	r.t.Helper()
	data, ok := body.([]byte)
	if !ok {
		var e error
		data, e = json.Marshal(body)
		if e != nil {
			r.t.Fatal(e)
		}
	}
	req := httptest.NewRequest(method, agentapi.Prefix+r.base+path, bytes.NewReader(data))
	req.Header.Set("Authorization", "Bearer "+r.token)
	req.Header.Set(agentapi.WorkerHeader, r.worker)
	req.Header.Set(agentapi.LeaseHeader, r.lease)
	req.Header.Set(agentapi.OperationHeader, id)
	req.Header.Set(agentapi.OriginHeader, base64.RawURLEncoding.EncodeToString([]byte("{}")))
	w := httptest.NewRecorder()
	r.router.ServeHTTP(w, req)
	if w.Code != status {
		r.t.Fatalf("%s returned %d, want %d: %.200s", path, w.Code, status, w.Body.String())
	}
	if dest == nil {
		return
	}
	if buf, ok := dest.(*[]byte); ok {
		*buf = w.Body.Bytes()
		return
	}
	var result struct{ Data json.RawMessage }
	if json.Unmarshal(w.Body.Bytes(), &result) != nil || json.Unmarshal(result.Data, dest) != nil {
		r.t.Fatalf("unexpected response %s", w.Body.String())
	}
}
