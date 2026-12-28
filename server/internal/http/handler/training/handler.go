package training

import (
	"mime"
	"net/http"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/pkg/paperpdf"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/renders"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"
	qkind "learnify/shared/question/enums"

	"github.com/gin-gonic/gin"
)

func trainingScope(c *gin.Context) *services.Scope {
	user, _ := middleware.CurrentUser(c)
	db := tenant.DB(sqls.DB(), c.Request.Context())
	scope := services.NewScope(db, user.ID)
	scope.ExamWindow = c.GetHeader("X-Exam-Window")
	return scope
}

func Departments(c *gin.Context) error {
	page, err := params.NewQueryParams(c).Page()
	if err != nil {
		return err
	}
	departments, err := services.DepartmentService.Page(
		trainingScope(c),
		page,
		c.Query("keyword"),
	)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, departments)
}

func DepartmentTree(c *gin.Context) error {
	scope := trainingScope(c)
	if c.Query("summary") == "true" {
		overview, err := services.DepartmentService.Overview(scope)
		if err != nil {
			return err
		}
		return httpx.WriteJSON(c, overview)
	}
	departments, err := services.DepartmentService.List(scope)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, departments)
}

func RenameDepartment(c *gin.Context) error {
	var in struct {
		Name string `json:"name"`
	}
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	departmentID, _ := httpx.GetPathUint64(c, "id")
	if err := services.DepartmentService.Rename(trainingScope(c), departmentID, in.Name); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func MoveDepartment(c *gin.Context) error {
	var in dto.TreeMove
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	departmentID, _ := httpx.GetPathUint64(c, "id")
	if err := services.DepartmentService.Move(trainingScope(c), departmentID, in); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func NewDepartment(c *gin.Context) error {
	var in struct {
		Name     string `json:"name"`
		ParentID uint64 `json:"parentId"`
	}
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err := services.DepartmentService.Add(trainingScope(c), in.Name, in.ParentID); err != nil {
		return err
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, nil)
}

func Questions(c *gin.Context) error {
	query := params.NewQueryParams(c)
	var pointID uint64
	if err := query.ReadFilters(
		params.Filter("knowledgePointId", &pointID, params.PositiveUint64("知识点 ID 无效")).IgnoringEmpty(),
	); err != nil {
		return err
	}
	page, err := query.Page()
	if err != nil {
		return err
	}
	questions, err := services.QuestionService.Page(
		trainingScope(c),
		page,
		qkind.QuestionKind(query.Get("kind")),
		pointID,
		query.Get("keyword"),
	)
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	data, err := renders.QuestionView(c.Request.Context(), questions)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}

func SaveQuestions(c *gin.Context) error {
	var in []dto.Question
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err := services.QuestionService.Save(trainingScope(c), in); err != nil {
		return err
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, nil)
}

func Papers(c *gin.Context) error {
	page, err := params.NewQueryParams(c).Page()
	if err != nil {
		return err
	}
	var categoryID *uint64
	query := params.NewQueryParams(c)
	if raw, ok := query.Lookup("categoryId"); ok {
		var id uint64
		if raw != "0" {
			if err := query.ReadFilters(params.Filter("categoryId", &id, params.PositiveUint64("试卷分类无效"))); err != nil {
				return err
			}
		}
		categoryID = &id
	}
	papers, err := services.PaperService.List(
		trainingScope(c),
		page,
		c.Query("keyword"),
		categoryID,
	)
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	data, err := renders.QuestionView(c.Request.Context(), papers)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}

func Paper(c *gin.Context) error {
	paperID, _ := httpx.GetPathUint64(c, "id")
	if paperID == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "试卷 ID 无效")
	}
	paper, err := services.PaperService.Get(trainingScope(c), paperID, false)
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	data, err := renders.QuestionView(c.Request.Context(), paper)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, data)
}

func PaperPDF(c *gin.Context) error {
	paperID, _ := httpx.GetPathUint64(c, "id")
	if paperID == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "试卷 ID 无效")
	}
	query := params.NewQueryParams(c)
	var versionID uint64
	if err := query.ReadFilters(params.Filter("versionId", &versionID, params.PositiveUint64("试卷版本无效"))); err != nil {
		return err
	}
	includeAnswers := false
	if value, exists := query.Lookup("includeAnswers"); exists {
		switch value {
		case "true":
			includeAnswers = true
		case "false":
		default:
			return httpx.NewError(httpx.CodeInvalidParam, "是否包含答案须为 true 或 false")
		}
	}
	paper, err := services.PaperService.Get(trainingScope(c), paperID, includeAnswers)
	if err != nil {
		return err
	}
	if versionID != 0 && versionID != paper.VersionID {
		return httpx.NewError(httpx.CodeConflict, "试卷已更新，请重新打开详情后导出")
	}
	content, err := paperpdf.Render(c.Request.Context(), paper, includeAnswers)
	if err != nil {
		return err
	}
	filename := paper.Name
	if includeAnswers {
		filename += "（含答案）"
	}
	c.Writer.Header().Set("Cache-Control", "no-store")
	c.Writer.Header().Set("Content-Disposition",
		mime.FormatMediaType("attachment", map[string]string{"filename": filename + ".pdf"}))
	c.Data(http.StatusOK, "application/pdf", content)
	return nil
}

func SavePaper(c *gin.Context) error {
	var in dto.Material
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err := services.PaperService.Save(trainingScope(c), in); err != nil {
		return err
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, nil)
}

func KnowledgePoints(c *gin.Context) error {
	points, err := services.KnowledgePointService.List(trainingScope(c))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, points)
}

func CreateKnowledgePoint(c *gin.Context) error {
	var in dto.KnowledgePointInput
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err := services.KnowledgePointService.Save(trainingScope(c), 0, in); err != nil {
		return err
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, nil)
}

func UpdateKnowledgePoint(c *gin.Context) error {
	pointID, _ := httpx.GetPathUint64(c, "id")
	if pointID == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "知识点 ID 无效")
	}
	var in dto.KnowledgePointInput
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err := services.KnowledgePointService.Save(trainingScope(c), pointID, in); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func DeleteKnowledgePoint(c *gin.Context) error {
	pointID, _ := httpx.GetPathUint64(c, "id")
	if pointID == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "知识点 ID 无效")
	}
	if err := services.KnowledgePointService.Delete(trainingScope(c), pointID); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func MoveKnowledgePoint(c *gin.Context) error {
	pointID, _ := httpx.GetPathUint64(c, "id")
	if pointID == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "知识点 ID 无效")
	}
	var in dto.TreeMove
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err := services.KnowledgePointService.Move(trainingScope(c), pointID, in); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
