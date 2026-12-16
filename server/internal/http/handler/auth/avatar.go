package auth

import (
	"io"
	"net/http"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
)

func UpdateAvatar(c *gin.Context) error {
	const maxSize = 1 << 20
	data, err := io.ReadAll(io.LimitReader(c.Request.Body, maxSize+1))
	if err != nil || len(data) > maxSize {
		return httpx.NewError(httpx.CodeInvalidParam, "无法读取头像或图片超过 1 MB")
	}
	user, _ := middleware.CurrentUser(c)
	url, err := services.UserService.WithContext(c.Request.Context()).UpdateAvatar(user, data)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, url)
}

func Avatar(c *gin.Context) error {
	user, _ := middleware.CurrentUser(c)
	file, err := services.UserService.WithContext(c.Request.Context()).
		OpenAvatar(user, c.Param("id"))
	if err != nil {
		return err
	}
	defer file.Close()
	c.Writer.Header().Set("Cache-Control", "private, no-store")
	return httpx.Stream(c, http.StatusOK, "image/png", file)
}
