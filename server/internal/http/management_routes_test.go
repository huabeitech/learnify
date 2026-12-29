package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"learnify/server/internal/config"
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/httpx"

	"github.com/gin-gonic/gin"
)

// Exercise every registered management route with an authenticated learner.
func TestManagementRoutesDenyLearner(t *testing.T) {
	f := newExamTestSetup(t)
	original := config.Current()
	t.Cleanup(func() { config.SetCurrent(&original) })
	cfg := original
	cfg.Scorm.PlayerOrigin = "https://player.example.org"
	config.SetCurrent(&cfg)
	router := gin.New()
	group := router.Group("/api/v1/org", middleware.AuthenticateOrg)
	registerManagementRoutes(managementGroups(group))
	routes := router.Routes()
	if len(routes) == 0 {
		t.Fatal("no management routes registered")
	}
	for _, r := range routes {
		req := httptest.NewRequest(r.Method, r.Path, nil)
		req.Header.Set("Authorization", "Bearer "+f.peerToken)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var body httpx.Body
		if rec.Code != http.StatusForbidden || json.Unmarshal(rec.Body.Bytes(), &body) != nil ||
			body.Code != httpx.CodeForbidden ||
			body.Message != "没有操作权限" {
			t.Errorf("%s %s: got %d %s", r.Method, r.Path, rec.Code, rec.Body)
		}
	}
}
