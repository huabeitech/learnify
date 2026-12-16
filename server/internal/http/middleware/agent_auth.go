package middleware

import (
	"crypto/subtle"

	"github.com/gin-gonic/gin"

	"learnify/server/internal/config"
	"learnify/server/internal/pkg/httpx"
)

func AuthenticateAgent(c *gin.Context) {
	token := config.Current().Agent.Token
	if token == "" ||
		subtle.ConstantTimeCompare(
			[]byte(c.GetHeader("Authorization")),
			[]byte("Bearer "+token),
		) != 1 {
		httpx.Abort(c, httpx.NewError(httpx.CodeUnauthorized, "执行服务认证失败"))
		return
	}
	c.Next()
}
