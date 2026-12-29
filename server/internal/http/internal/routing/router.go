// Package routing 为 Gin 提供回调式分组和组织管理端的权限声明检查。
package routing

import (
	"net/http"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/constant"

	"github.com/gin-gonic/gin"
)

// Router 不公开底层路由组，所有请求方法都经过同一个注册检查。
type Router struct {
	group           *gin.RouterGroup
	needsPermission bool
}

func New(engine *gin.Engine) *Router {
	return &Router{group: &engine.RouterGroup}
}

// Route 在子路径下注册路由，继承父组的中间件和权限要求。
func (r Router) Route(path string, register func(*Router)) {
	r.group = r.group.Group(path)
	register(&r)
}

// Use 为当前组后续注册的接口和子组追加中间件。
func (r *Router) Use(handlers ...gin.HandlerFunc) {
	r.group.Use(handlers...)
}

// With 创建独立分支，不影响同级路由。
func (r Router) With(handlers ...gin.HandlerFunc) *Router {
	r.group = r.group.Group("", handlers...)
	return &r
}

// Management 开启组织管理端的权限防漏检查，子路由必须直接声明或继承权限。
func (r Router) Management() *Router {
	r.needsPermission = true
	return r.With()
}

// Require 只为当前分支挂载权限检查。多个权限满足其一即可，各自的依赖仍需满足。
func (r Router) Require(
	first constant.PermissionDefinition,
	others ...constant.PermissionDefinition,
) *Router {
	r.needsPermission = false
	return r.With(middleware.RequireAnyPermission(first, others...))
}

func (r *Router) handle(method, path string, handlers ...gin.HandlerFunc) {
	if r.needsPermission {
		panic("组织管理路由未声明权限: " + method + " " + r.group.BasePath() + path)
	}
	r.group.Handle(method, path, handlers...)
}

func (r *Router) GET(path string, handlers ...gin.HandlerFunc) {
	r.handle(http.MethodGet, path, handlers...)
}

func (r *Router) POST(path string, handlers ...gin.HandlerFunc) {
	r.handle(http.MethodPost, path, handlers...)
}

func (r *Router) PUT(path string, handlers ...gin.HandlerFunc) {
	r.handle(http.MethodPut, path, handlers...)
}

func (r *Router) PATCH(path string, handlers ...gin.HandlerFunc) {
	r.handle(http.MethodPatch, path, handlers...)
}

func (r *Router) DELETE(path string, handlers ...gin.HandlerFunc) {
	r.handle(http.MethodDelete, path, handlers...)
}
