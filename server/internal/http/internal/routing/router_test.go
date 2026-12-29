package routing

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"learnify/server/internal/pkg/constant"

	"github.com/gin-gonic/gin"
)

func TestManagementRejectsMissingPermission(t *testing.T) {
	engine := gin.New()
	r := New(engine).Management()
	noop := func(*gin.Context) {}
	// 在同级路由声明过权限，或在子组上添加普通中间件，都不能替代当前接口的权限。
	r.Require(constant.PermissionUserView).GET("/users", noop)
	defer func() {
		if got := recover(); got != "组织管理路由未声明权限: POST /users/:id/roles" {
			t.Fatalf("unexpected registration result: %v", got)
		}
		if len(engine.Routes()) != 1 {
			t.Fatal("unprotected route registered")
		}
	}()
	r.Route("/users", func(r *Router) {
		r.Use(noop)
		r.With(noop).Route("/:id", func(r *Router) {
			r.POST("/roles", noop)
		})
	})
}

func TestPermissionInheritance(t *testing.T) {
	engine := gin.New()
	r := New(engine)
	ok := func(c *gin.Context) { c.Status(http.StatusNoContent) }
	r.Management().Require(constant.PermissionUserView).Route("/users", func(r *Router) {
		r.With(func(*gin.Context) {}).GET("/:id", ok)
	})
	r.GET("/public", ok)
	for path, want := range map[string]int{"/users/1": http.StatusForbidden, "/public": http.StatusNoContent} {
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != want {
			t.Errorf("%s: got %d, want %d", path, w.Code, want)
		}
	}
}

func TestMiddlewareScope(t *testing.T) {
	engine := gin.New()
	r := New(engine)
	mark := func(name string) gin.HandlerFunc {
		return func(c *gin.Context) { c.Header("X-Chain", c.Writer.Header().Get("X-Chain")+name) }
	}
	r.Route("/items", func(r *Router) {
		r.Use(mark("a"))
		r.With(mark("b")).Route("/:id", func(r *Router) {
			r.GET("", mark("c"))
		})
		r.GET("", mark("d"))
	})
	r.GET("/other", mark("e"))
	for path, want := range map[string]string{"/items/1": "abc", "/items": "ad", "/other": "e"} {
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if got := w.Header().Get("X-Chain"); got != want {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}
}
