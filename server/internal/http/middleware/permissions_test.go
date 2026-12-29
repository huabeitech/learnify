package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"

	"github.com/gin-gonic/gin"
)

func TestRequireAnyPermission(t *testing.T) {
	results := constant.PermissionExamResults
	grade := constant.PermissionExamGrade
	integrity := constant.PermissionExamIntegrity
	reviewer := dto.UserResponse{Permissions: []string{grade.Code}}
	admin := dto.UserResponse{IsOrgAdmin: true}
	for _, tc := range []struct {
		name    string
		user    *dto.UserResponse
		check   gin.HandlerFunc
		allowed bool
	}{
		{"missing user", nil, RequireAnyPermission(grade), false},
		{"unrelated", &reviewer, RequireAnyPermission(results), false},
		{"alternative", &reviewer, RequireAnyPermission(results, grade), true},
		{"missing dependency", &dto.UserResponse{Permissions: []string{integrity.Code}}, RequireAnyPermission(integrity), false},
		{"with dependency", &dto.UserResponse{Permissions: []string{integrity.Code, results.Code}}, RequireAnyPermission(integrity), true},
		{"admin", &admin, RequireAnyPermission(integrity), true},
		{"unknown even for admin", &admin, RequireAnyPermission(constant.PermissionDefinition{Code: "unknown"}), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/", func(c *gin.Context) {
				if tc.user != nil {
					c.Set(currentUserKey, *tc.user)
				}
			}, tc.check, func(c *gin.Context) {
				if !tc.allowed {
					t.Fatal("denied request reached handler")
				}
				c.Status(http.StatusNoContent)
			})
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
			if tc.allowed {
				if w.Code != http.StatusNoContent {
					t.Fatalf("got %d %s", w.Code, w.Body)
				}
				return
			}
			var body httpx.Body
			if w.Code != http.StatusForbidden || json.Unmarshal(w.Body.Bytes(), &body) != nil ||
				body.Code != httpx.CodeForbidden {
				t.Fatalf("got %d %s", w.Code, w.Body)
			}
		})
	}
}
