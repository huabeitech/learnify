package middleware

import (
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/httpx"

	"github.com/gin-gonic/gin"
)

// orgRoutePermissions lists the org endpoints that require role permissions. Missing policies fail closed.
// Each entry contains alternative capabilities; HasPermission enforces each capability's dependencies.
var orgRoutePermissions = map[string][]string{
	"GET /api/v1/org/certificate-rules":              {"certificate:manage"},
	"POST /api/v1/org/certificate-rules":             {"certificate:manage"},
	"PUT /api/v1/org/certificate-rules/:id":          {"certificate:manage"},
	"DELETE /api/v1/org/certificate-rules/:id":       {"certificate:manage"},
	"POST /api/v1/org/certificates/background":       {"certificate:manage"},
	"GET /api/v1/org/certificates":                   {"certificate:manage"},
	"POST /api/v1/org/certificates":                  {"certificate:manage"},
	"DELETE /api/v1/org/certificates/:id":            {"certificate:manage"},
	"GET /api/v1/org/certificates/options":           {"certificate:manage"},
	"POST /api/v1/org/certificates/:id/award":        {"certificate:manage"},
	"GET /api/v1/org/certificate-export":             {"certificate:manage"},
	"GET /api/v1/org/certificate-issues":             {"certificate:manage"},
	"POST /api/v1/org/certificate-issues/:id/revoke": {"certificate:manage"},
	"GET /api/v1/org/training/workbench": {
		"certificate:manage",
		"user:view",
		"role:view",
		"department:manage",
		"course:manage",
		"practice:manage",
		"training:content",
		"exam:manage",
		"exam:results",
		"exam:grade",
	},
	"GET /api/v1/org/training/exams": {
		"exam:manage",
		"exam:results",
		"exam:grade",
	},
	"POST /api/v1/org/training/exams":                                   {"exam:manage"},
	"GET /api/v1/org/training/exams/:id":                                {"exam:manage"},
	"PUT /api/v1/org/training/exams/:id":                                {"exam:manage"},
	"PATCH /api/v1/org/training/exams/:id/enabled":                      {"exam:manage"},
	"POST /api/v1/org/training/exams/audience-count":                    {"exam:manage"},
	"POST /api/v1/org/training/exams/check-rules":                       {"exam:manage"},
	"GET /api/v1/org/training/exams/people":                             {"exam:manage"},
	"GET /api/v1/org/training/exams/departments":                        {"exam:manage"},
	"GET /api/v1/org/training/exams/knowledge-points":                   {"exam:manage"},
	"GET /api/v1/org/training/exams/papers":                             {"exam:manage"},
	"GET /api/v1/org/training/exams/papers/:paperId":                    {"exam:manage"},
	"GET /api/v1/org/training/exams/:id/attempts/:attemptId/integrity":  {"exam:results"},
	"POST /api/v1/org/training/exams/:id/attempts/:attemptId/integrity": {"exam:integrity"},
	"PUT /api/v1/org/training/exams/:id/attempts/:attemptId/review":     {"exam:grade"},
	"GET /api/v1/org/training/exam-records": {
		"exam:results",
		"exam:grade",
	},
	"GET /api/v1/org/training/exams/:id/roster": {
		"exam:results",
		"exam:grade",
	},
	"GET /api/v1/org/training/exams/:id/attempts/:attemptId": {
		"exam:results",
		"exam:grade",
	},

	"GET /api/v1/org/training/practice-questions":    {"practice:manage"},
	"GET /api/v1/org/training/practices":             {"practice:manage"},
	"POST /api/v1/org/training/practices":            {"practice:manage"},
	"GET /api/v1/org/training/practices/:id":         {"practice:manage"},
	"PUT /api/v1/org/training/practices/:id":         {"practice:manage"},
	"POST /api/v1/org/training/practices/:id/invite": {"practice:manage"},
	"GET /api/v1/org/training/practices/:id/roster":  {"practice:manage"},
	"GET /api/v1/org/training/practice-people":       {"practice:manage"},
	"GET /api/v1/org/training/practice-departments":  {"practice:manage"},

	"GET /api/v1/org/training/question-generations":              {"training:content"},
	"POST /api/v1/org/training/question-generations":             {"training:content"},
	"GET /api/v1/org/training/question-generations/:id":          {"training:content"},
	"POST /api/v1/org/training/question-generations/:id/edit":    {"training:content"},
	"POST /api/v1/org/training/question-generations/:id/publish": {"training:content"},
	"POST /api/v1/org/training/question-generations/:id/cancel":  {"training:content"},

	"GET /api/v1/org/departments":                          {"department:manage", "user:view"},
	"GET /api/v1/org/departments/tree":                     {"department:manage", "user:view"},
	"PUT /api/v1/org/departments/:id":                      {"department:manage"},
	"PUT /api/v1/org/departments/:id/move":                 {"department:manage"},
	"POST /api/v1/org/departments":                         {"department:manage"},
	"GET /api/v1/org/training/knowledge-points":            {"training:content"},
	"POST /api/v1/org/training/knowledge-points":           {"training:content"},
	"PUT /api/v1/org/training/knowledge-points/:id":        {"training:content"},
	"PUT /api/v1/org/training/knowledge-points/:id/move":   {"training:content"},
	"DELETE /api/v1/org/training/knowledge-points/:id":     {"training:content"},
	"GET /api/v1/org/training/question-imports":            {"training:content"},
	"POST /api/v1/org/training/question-imports":           {"training:content"},
	"GET /api/v1/org/training/question-imports/template":   {"training:content"},
	"GET /api/v1/org/training/question-imports/:id/report": {"training:content"},
	"GET /api/v1/org/training/questions/:id/source":        {"training:content"},
	"POST /api/v1/org/training/questions/preview":          {"training:content"},
	"GET /api/v1/org/training/questions":                   {"training:content"},
	"POST /api/v1/org/training/questions":                  {"training:content"},
	"PUT /api/v1/org/training/courses/:id/listed":          {"course:manage"},
	"GET /api/v1/org/training/course-enrollments/:id":      {"course:manage"},
	"GET /api/v1/org/training/course-enrollments":          {"course:manage"},
	"GET /api/v1/org/training/courses/final-papers":        {"course:manage"},
	"GET /api/v1/org/training/courses":                     {"course:manage"},
	"GET /api/v1/org/training/course-categories":           {"course:manage"},
	"POST /api/v1/org/training/course-categories":          {"course:manage"},
	"PUT /api/v1/org/training/course-categories/:id":       {"course:manage"},
	"PUT /api/v1/org/training/course-categories/:id/move":  {"course:manage"},
	"DELETE /api/v1/org/training/course-categories/:id":    {"course:manage"},
	"PUT /api/v1/org/training/courses/:id/category":        {"course:manage"},
	"POST /api/v1/org/training/courses":                    {"course:manage"},
	"DELETE /api/v1/org/training/courses/:id":              {"course:manage"},
	"GET /api/v1/org/training/courses/:id":                 {"course:manage"},
	"GET /api/v1/org/training/courses/:id/editable":        {"course:manage"},
	"DELETE /api/v1/org/training/courses/:id/draft":        {"course:manage"},
	"PUT /api/v1/org/training/courses/:id/draft":           {"course:manage"},
	"POST /api/v1/org/training/courses/:id/publish":        {"course:manage"},
	"GET /api/v1/org/training/course-covers/:id":           {"course:manage"},

	"GET /api/v1/org/training/scorm-options":                      {"course:manage"},
	"GET /api/v1/org/training/courseware":                         {"course:manage"},
	"POST /api/v1/org/training/courseware":                        {"course:manage"},
	"GET /api/v1/org/training/courseware/:id":                     {"course:manage"},
	"DELETE /api/v1/org/training/courseware/:id":                  {"course:manage"},
	"POST /api/v1/org/training/courseware/:id/preview":            {"course:manage"},
	"POST /api/v1/org/training/courseware/:id/rename":             {"course:manage"},
	"POST /api/v1/org/training/courseware/:id/chat":               {"course:manage"},
	"POST /api/v1/org/training/courseware/:id/package":            {"course:manage"},
	"POST /api/v1/org/training/courseware/:id/cancel":             {"course:manage"},
	"POST /api/v1/org/training/course-scorm-packages":             {"course:manage"},
	"GET /api/v1/org/training/course-scorm-packages/:id":          {"course:manage"},
	"GET /api/v1/org/training/course-scorm-packages/:id/source":   {"course:manage"},
	"POST /api/v1/org/training/course-scorm-packages/:id/retry":   {"course:manage"},
	"POST /api/v1/org/training/course-scorm-packages/:id/preview": {"course:manage"},

	"POST /api/v1/org/training/course-documents":           {"course:manage"},
	"GET /api/v1/org/training/course-documents/:id":        {"course:manage"},
	"POST /api/v1/org/training/course-documents/:id/retry": {"course:manage"},
	"GET /api/v1/org/training/course-documents/:id/pdf":    {"course:manage"},
	"GET /api/v1/org/training/course-documents/:id/source": {"course:manage"},
	"GET /api/v1/org/training/course-lessons/:id/pdf":      {"course:manage"},
	"POST /api/v1/org/training/paper-imports":              {"training:content"},
	"GET /api/v1/org/training/paper-imports":               {"training:content"},
	"GET /api/v1/org/training/paper-imports/:id":           {"training:content"},
	"GET /api/v1/org/training/paper-imports/:id/items":     {"training:content"},
	"GET /api/v1/org/training/paper-imports/:id/source":    {"training:content"},
	"PATCH /api/v1/org/training/paper-imports/:id/draft":   {"training:content"},
	"POST /api/v1/org/training/paper-imports/:id/publish":  {"training:content"},
	"POST /api/v1/org/training/paper-imports/:id/retry":    {"training:content"},
	"GET /api/v1/org/training/paper-categories":            {"training:content"},
	"POST /api/v1/org/training/paper-categories":           {"training:content"},
	"PUT /api/v1/org/training/paper-categories/:id":        {"training:content"},
	"DELETE /api/v1/org/training/paper-categories/:id":     {"training:content"},
	"PUT /api/v1/org/training/papers/:id/category":         {"training:content"},
	"PUT /api/v1/org/training/papers/category":             {"training:content"},
	"GET /api/v1/org/training/papers":                      {"training:content"},
	"GET /api/v1/org/training/papers/:id":                  {"training:content"},
	"GET /api/v1/org/training/papers/:id/pdf":              {"training:content"},
	"POST /api/v1/org/training/papers":                     {"training:content"},

	"GET /api/v1/org/training/course-assignments":                        {"course:manage"},
	"GET /api/v1/org/training/course-assignments/people":                 {"course:manage"},
	"GET /api/v1/org/training/course-assignments/departments":            {"course:manage"},
	"POST /api/v1/org/training/course-assignments/preview":               {"course:manage"},
	"POST /api/v1/org/training/course-assignments":                       {"course:manage"},
	"PUT /api/v1/org/training/course-assignments/:id":                    {"course:manage"},
	"POST /api/v1/org/training/course-assignments/:id/revoke":            {"course:manage"},
	"GET /api/v1/org/training/course-assignments/:id/members":            {"course:manage"},
	"POST /api/v1/org/training/course-assignments/:id/members":           {"course:manage"},
	"DELETE /api/v1/org/training/course-assignments/:id/members/:member": {"course:manage"},

	"GET /api/v1/org/roles/options":              {constant.Permission_UserRoleAssign.Code},
	"GET /api/v1/org/users":                      {constant.Permission_UserView.Code},
	"POST /api/v1/org/users":                     {constant.Permission_UserCreate.Code},
	"PATCH /api/v1/org/users/:id":                {constant.Permission_UserUpdate.Code},
	"PATCH /api/v1/org/users/:id/status":         {constant.Permission_UserStatusUpdate.Code},
	"POST /api/v1/org/users/:id/reset-password":  {constant.Permission_UserPasswordReset.Code},
	"PUT /api/v1/org/users/:id/roles/:roleId":    {constant.Permission_UserRoleAssign.Code},
	"DELETE /api/v1/org/users/:id/roles/:roleId": {constant.Permission_UserRoleAssign.Code},
	"PUT /api/v1/org/users/:id/roles":            {constant.Permission_UserRoleAssign.Code},
	"GET /api/v1/org/roles":                      {constant.Permission_RoleView.Code},
	"POST /api/v1/org/roles":                     {constant.Permission_RoleCreate.Code},
	"PUT /api/v1/org/roles/:id":                  {constant.Permission_RoleUpdate.Code},
	"GET /api/v1/org/roles/:id":                  {constant.Permission_RoleView.Code},
	"GET /api/v1/org/roles/:id/permissions":      {constant.Permission_RoleView.Code},
	"PUT /api/v1/org/roles/:id/permissions":      {constant.Permission_RolePermissionAssign.Code},
	"GET /api/v1/org/permissions":                {constant.Permission_RoleView.Code},
}

func RequireOrgRoutePermission(c *gin.Context) {
	user, ok := CurrentUser(c)
	if ok {
		for _, code := range orgRoutePermissions[c.Request.Method+" "+c.FullPath()] {
			if constant.HasPermission(user.IsOrgAdmin, user.Permissions, code) {
				return
			}
		}
	}
	httpx.Abort(c, httpx.NewError(httpx.CodeForbidden, "没有操作权限"))
}

func RequireOrgAdmin(c *gin.Context) {
	user, ok := CurrentUser(c)
	if !ok || !user.IsOrgAdmin {
		httpx.Abort(c, httpx.NewError(httpx.CodeForbidden, "没有管理员权限"))
	}
}
