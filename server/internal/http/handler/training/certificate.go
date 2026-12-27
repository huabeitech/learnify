package training

import (
	"learnify/server/internal/config"
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/pkg/sqls"
	tr "learnify/server/internal/services/training"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

func Certificates(c *gin.Context) error {
	p, err := params.NewQueryParams(c).Page()
	if err != nil {
		return err
	}
	out, err := tr.TrainingService.Certificates(trainingScope(c), p, c.Query("keyword"))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, out)
}
func CertificateOptions(c *gin.Context) error {
	out, err := tr.TrainingService.CertificateOptions(trainingScope(c), c.Query("people") == "1")
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, out)
}
func SaveCertificate(c *gin.Context) error {
	var in tr.Certificate
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	id, err := tr.TrainingService.SaveCertificate(trainingScope(c), in)
	if err != nil {
		return err
	}
	status := 200
	if in.ID == 0 {
		status = 201
	}
	return httpx.WriteHTTPStatusJSON(c, status, id)
}
func DeleteCertificate(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil {
		return err
	}
	if err = tr.TrainingService.DeleteCertificate(trainingScope(c), id); err != nil {
		return err
	}
	return httpx.WriteJSON(c, true)
}
func Award(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil {
		return err
	}
	var in tr.AwardInput
	if err = params.ReadJSON(c, &in); err != nil {
		return err
	}
	out, err := tr.TrainingService.Award(trainingScope(c), id, in)
	if err != nil {
		return err
	}
	status := 200
	if in.Confirm {
		status = 201
	}
	return httpx.WriteHTTPStatusJSON(c, status, out)
}
func RevokeCertificate(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil {
		return err
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if err = params.ReadJSON(c, &in); err != nil {
		return err
	}
	if err = tr.TrainingService.RevokeCertificate(trainingScope(c), id, in.Reason); err != nil {
		return err
	}
	return httpx.WriteJSON(c, true)
}
func CertificateIssues(c *gin.Context) error { return issues(c, false) }
func MyCertificates(c *gin.Context) error    { return issues(c, true) }
func issues(c *gin.Context, mine bool) error {
	p, err := params.NewQueryParams(c).Page()
	if err != nil {
		return err
	}
	out, err := tr.TrainingService.Issues(trainingScope(c), p, issueFilters(c), mine)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, out)
}
func VerifyCertificate(c *gin.Context) error {
	c.Header("Cache-Control", "no-store")
	user, ok := middleware.CurrentUser(c)
	var scope *tr.Scope
	manager := false
	if ok {
		scope = trainingScope(c)
		manager = constant.HasPermission(user.IsOrgAdmin, user.Permissions, "certificate:manage")
	} else {
		scope = tr.NewScope(sqls.DB().WithContext(c.Request.Context()), "")
	}
	out, err := tr.TrainingService.VerifyCertificate(scope, c.Param("token"), !ok, manager)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, out)
}

func issueFilters(c *gin.Context) tr.IssueQuery {
	return tr.IssueQuery{Rule: c.Query("rule"),
		Certificate: c.Query("certificate"), Keyword: c.Query("keyword"),
		Department: c.Query("department"),
		Status:     c.Query("status"),
		Source:     c.Query("source"),
		From:       c.Query("from"),
		To:         c.Query("to"),
		Expiry:     c.Query("expiry"),
	}
}
func ExportCertificates(c *gin.Context) error {
	scope := trainingScope(c)
	book := excelize.NewFile()
	defer book.Close()
	header := []any{
		"证书编号",
		"证书名称",
		"持有人",
		"部门",
		"颁发单位",
		"发放来源",
		"课程",
		"考试",
		"达标日期",
		"颁发日期",
		"有效期至",
		"状态",
		"撤销原因",
	}
	if err := book.SetSheetRow("Sheet1", "A1", &header); err != nil {
		return err
	}
	if err := book.SetColWidth("Sheet1", "A", "M", 28); err != nil {
		return err
	}
	index := 1
	for page := 1; ; page++ {
		list, err := tr.TrainingService.Issues(
			scope,
			dto.PageQuery{Page: page, PageSize: 100},
			issueFilters(c),
			false,
		)
		if err != nil {
			return err
		}
		for _, r := range list.Items {
			index++
			cell, err := excelize.CoordinatesToCellName(1, index)
			if err != nil {
				return err
			}
			fields := []any{
				r.Number,
				r.Name,
				r.Holder,
				r.Department,
				r.Proof.Issuer,
				r.Source,
				r.Proof.Course,
				r.Proof.Exam,
				r.Achieved,
				r.Date,
				r.Until,
				r.Status,
				r.Reason,
			}
			if err = book.SetSheetRow("Sheet1", cell, &fields); err != nil {
				return err
			}
		}
		if int64(index-1) >= list.Total || len(list.Items) == 0 {
			break
		}
	}
	buf, err := book.WriteToBuffer()
	if err != nil {
		return err
	}
	return httpx.WriteData(
		c,
		200,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		buf.Bytes(),
	)
}

func CertificateRules(c *gin.Context) error {
	p, err := params.NewQueryParams(c).Page()
	if err != nil {
		return err
	}
	out, err := tr.TrainingService.CertificateRules(
		trainingScope(c),
		p,
		tr.RuleFilter{
			Keyword:     c.Query("keyword"),
			Kind:        c.Query("kind"),
			Source:      c.Query("source"),
			Certificate: c.Query("certificate"),
			Status:      c.Query("status"),
		},
	)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, out)
}
func SaveCertificateRules(c *gin.Context) error {
	var in tr.CertificateRuleInput
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	var id uint64
	status := 201
	if c.Request.Method == "PUT" {
		var err error
		id, err = httpx.GetPathUint64(c, "id")
		if err != nil {
			return err
		}
		if id == 0 {
			return httpx.NewError(httpx.CodeInvalidParam, "规则无效")
		}
		status = 200
	}
	ids, err := tr.TrainingService.SaveCertificateRules(trainingScope(c), id, in)
	if err != nil {
		return err
	}
	return httpx.WriteHTTPStatusJSON(c, status, ids)
}
func DeleteCertificateRule(c *gin.Context) error {
	id, err := httpx.GetPathUint64(c, "id")
	if err != nil {
		return err
	}
	if err = tr.TrainingService.DeleteCertificateRule(trainingScope(c), id); err != nil {
		return err
	}
	return httpx.WriteJSON(c, true)
}

func CertificateBackground(c *gin.Context) error {
	var in tr.BackgroundInput
	if err := params.ReadJSON(c, &in); err != nil {
		return err
	}
	result, err := tr.CertificateBackground(
		c.Request.Context(),
		config.Current().CertificateImage,
		in,
	)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}
