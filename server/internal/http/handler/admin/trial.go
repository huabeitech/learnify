package admin

import (
	"learnify/server/internal/config"
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/services"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var applications = struct {
	sync.Mutex
	minute int64
	counts map[string]int
}{}

func ApplyTrial(c *gin.Context) error {
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Headers", "Content-Type")
	c.Header("Access-Control-Allow-Methods", "POST, OPTIONS")
	if c.Request.Method == "OPTIONS" {
		c.Status(http.StatusNoContent)
		return nil
	}
	applications.Lock()
	if m := time.Now().Unix() / 60; applications.minute != m {
		applications.minute = m
		applications.counts = map[string]int{}
	}
	ip := c.ClientIP()
	applications.counts[ip]++
	count := applications.counts[ip]
	applications.Unlock()
	if count > 10 {
		return httpx.NewError(httpx.CodeTooManyRequests, "提交过于频繁，请稍后再试")
	}
	var input services.TrialForm
	if e := params.ReadBody(c, &input); e != nil {
		return e
	}
	if e := services.ApplyTrial(c.Request.Context(), input); e != nil {
		return e
	}
	return httpx.WriteJSON(c, nil)
}
func Trials(c *gin.Context) error {
	q := params.NewQueryParams(c)
	page, e := q.Page()
	if e != nil {
		return e
	}
	rows, total, e := services.Trials(c.Request.Context(), page, q.Get("keyword"), q.Get("status"))
	if e != nil {
		return e
	}
	c.Header("Cache-Control", "no-store")
	return httpx.WriteJSON(
		c,
		gin.H{"items": rows, "total": total, "mail": config.Current().SMTP.Host != ""},
	)
}
func ProcessTrial(c *gin.Context) error {
	id, e := organizationIDFromPath(c)
	if e != nil {
		return e
	}
	var input services.TrialAction
	if e = params.ReadBody(c, &input); e != nil {
		return e
	}
	actor, _ := middleware.CurrentUser(c)
	if input.Action == "resend" && config.Current().SMTP.Host == "" {
		return httpx.NewError(httpx.CodeInvalidParam, "未配置邮件服务，请复制激活链接")
	}
	out, e := services.ProcessTrial(c.Request.Context(), id, actor.ID, input)
	if e != nil {
		logPlatformAudit(c, "trial:process", out.OrganizationID, e)
		return e
	}
	logPlatformAudit(c, "trial:"+input.Action, out.OrganizationID, nil)
	c.Header("Cache-Control", "no-store")
	if out.Token != "" && input.Action != "link" && config.Current().SMTP.Host != "" {
		if services.SendActivation(out.Email, out.Token) != nil {
			out.Message = "发送失败，请复制链接或重新发送"
		} else {
			out.Message = "激活邮件已发送"
			out.Token = ""
		}
	}
	return httpx.WriteJSON(c, out)
}
func ActivateTrial(c *gin.Context) error {
	if action := c.Param("action"); action != "confirm" && action != "verify" {
		return httpx.NewError(httpx.CodeInvalidParam, "不支持的操作")
	}
	var v struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if e := params.ReadBody(c, &v); e != nil {
		return e
	}
	email, e := services.ActivateTrial(
		c.Request.Context(),
		v.Token,
		v.Password,
		c.Param("action") == "confirm",
	)
	if e != nil {
		return e
	}
	c.Header("Cache-Control", "no-store")
	return httpx.WriteJSON(c, gin.H{"email": email})
}
