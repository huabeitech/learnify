package auth

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"learnify/server/internal/externallogin"
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const externalCallbackPath = "/api/v1/org/auth/external/callback"
const externalBrowserCookie = "__Host-learnify-external"

func ExternalLoginOptions(c *gin.Context) error {
	c.Writer.Header().Set("Cache-Control", "no-store")
	code := strings.TrimSpace(c.Query("organizationCode"))
	if code == "" || len(code) > 64 {
		return httpx.NewError(httpx.CodeInvalidParam, "请输入组织编码")
	}
	result, err := services.UserService.ExternalLoginOptions(c.Request.Context(), code)
	if err != nil {
		return internalError(err)
	}
	return httpx.WriteJSON(c, result)
}

func StartExternalLogin(c *gin.Context) error {
	origin, err := services.ExternalLoginOrigin()
	if err != nil {
		return externalLoginError(err)
	}
	if c.Request.Header.Get("Origin") != origin {
		return httpx.NewError(httpx.CodeForbidden, "登录来源无效")
	}
	var input dto.ExternalLoginStartRequest
	if err := params.ReadBody(c, &input); err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "登录参数无效")
	}
	input.OrganizationCode = strings.TrimSpace(input.OrganizationCode)
	if input.OrganizationCode == "" || len(input.OrganizationCode) > 64 ||
		len(input.Provider) > 16 ||
		(input.Entry != "portal" && input.Entry != "console") {
		return httpx.NewError(httpx.CodeInvalidParam, "登录参数无效")
	}
	browser := externalBrowser(c)
	if browser == "" {
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return internalError(err)
		}
		browser = base64.RawURLEncoding.EncodeToString(key)
	}
	target, err := services.UserService.BeginExternalLogin(
		c.Request.Context(),
		input.OrganizationCode,
		input.Provider,
		input.Entry,
		browser,
		origin+externalCallbackPath,
	)
	if err != nil {
		return externalLoginError(err)
	}
	c.SetCookieData(&http.Cookie{
		Name: externalBrowserCookie, Value: browser, Path: "/", HttpOnly: true, Secure: true,
		SameSite: http.SameSiteLaxMode, MaxAge: int((2 * services.ExternalLoginLifetime) / time.Second),
	})
	c.Writer.Header().Set("Cache-Control", "no-store")
	return httpx.WriteJSON(c, map[string]string{"authorizationUrl": target})
}

func ExternalLoginCallback(c *gin.Context) error {
	origin, err := services.ExternalLoginOrigin()
	if err != nil {
		return externalLoginError(err)
	}
	c.Writer.Header().Set("Cache-Control", "no-store")
	c.Writer.Header().Set("Referrer-Policy", "no-referrer")
	ctx := c.Request.Context()
	code := c.Query("code")
	if code == "" {
		code = c.Query("authCode")
	}
	entry, token, err := services.UserService.CompleteExternalLogin(
		ctx,
		c.Query("state"),
		externalBrowser(c),
		code,
		origin+externalCallbackPath,
		requestMeta(c),
	)
	path := "/login"
	if entry == "console" {
		path = "/console/login"
	}
	result := url.Values{"externalCode": {token}}
	if err != nil {
		result = url.Values{"externalError": {"1"}}
	}
	c.Redirect(http.StatusSeeOther, origin+path+"#"+result.Encode())
	return nil
}

func ExchangeExternalLogin(c *gin.Context) error {
	origin, err := services.ExternalLoginOrigin()
	if err != nil || c.Request.Header.Get("Origin") != origin {
		return httpx.NewError(httpx.CodeForbidden, "登录来源无效")
	}
	c.Writer.Header().Set("Cache-Control", "no-store")
	var input dto.ExternalLoginExchangeRequest
	if err := params.ReadBody(c, &input); err != nil || len(input.Email) > 128 ||
		len(input.Password) > 256 {
		return httpx.NewError(httpx.CodeInvalidParam, "登录参数无效")
	}
	result, err := services.UserService.ExchangeExternalLogin(
		c.Request.Context(),
		input.Code,
		externalBrowser(c),
		input.Email,
		input.Password,
		requestMeta(c),
	)
	if err != nil {
		return externalLoginError(err)
	}
	return httpx.WriteJSON(c, result)
}

func ExternalLoginSettings(c *gin.Context) error {
	user, _ := middleware.CurrentUser(c)
	result, err := services.UserService.ExternalLoginSettings(
		c.Request.Context(),
		*user.OrganizationID,
	)
	if err != nil {
		return externalLoginError(err)
	}
	c.Writer.Header().Set("Cache-Control", "no-store")
	return httpx.WriteJSON(c, result)
}

func SaveExternalLoginProvider(c *gin.Context) error {
	var input dto.ExternalLoginProviderRequest
	if err := params.ReadBody(c, &input); err != nil || input.Enabled == nil ||
		len(input.Config) > 8192 {
		return httpx.NewError(httpx.CodeInvalidParam, "登录配置参数无效")
	}
	kind := c.Param("provider")
	if kind != externallogin.WeCom && kind != externallogin.DingTalk &&
		kind != externallogin.Feishu {
		return httpx.NewError(httpx.CodeInvalidParam, "登录平台无效")
	}
	user, _ := middleware.CurrentUser(c)
	if err := services.UserService.SaveExternalLoginProvider(
		c.Request.Context(), *user.OrganizationID, kind, input.Config, *input.Enabled,
	); err != nil {
		return externalLoginError(err)
	}
	return httpx.WriteJSON(c, nil)
}

func UserExternalIdentities(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return err
	}
	user, _ := middleware.CurrentUser(c)
	result, err := services.UserService.ExternalIdentities(
		c.Request.Context(),
		*user.OrganizationID,
		id,
	)
	if err != nil {
		return externalLoginError(err)
	}
	return httpx.WriteJSON(c, result)
}

func UnbindUserExternalIdentity(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "id")
	if err != nil {
		return err
	}
	user, _ := middleware.CurrentUser(c)
	if err := services.UserService.UnbindExternalIdentity(c.Request.Context(), *user.OrganizationID, id, c.Param("provider")); err != nil {
		return externalLoginError(err)
	}
	return httpx.WriteJSON(c, nil)
}

func externalBrowser(c *gin.Context) string {
	cookie, err := c.Request.Cookie(externalBrowserCookie)
	if err != nil {
		return ""
	}
	key, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil || len(key) != 32 {
		return ""
	}
	return cookie.Value
}

func externalLoginError(err error) error {
	switch {
	case errors.Is(err, services.ErrExternalBindingRequired):
		return httpx.NewErrorData(
			httpx.CodeConflict,
			err.Error(),
			map[string]bool{"bindingRequired": true},
		)
	case errors.Is(err, services.ErrExternalBindingConflict):
		return httpx.NewError(httpx.CodeConflict, err.Error())
	case errors.Is(err, services.ErrExternalLoginExpired), errors.Is(err, externallogin.ErrConfig):
		return httpx.NewError(httpx.CodeInvalidParam, err.Error())
	case errors.Is(err, services.ErrInvalidCredentials),
		errors.Is(err, services.ErrAccountDisabled):
		return httpx.NewError(httpx.CodeInvalidParam, "邮箱或密码错误，或账号不属于当前启用的组织")
	case errors.Is(err, gorm.ErrRecordNotFound):
		return httpx.NewError(httpx.CodeNotFound, "未找到可用的第三方登录配置或绑定")
	default:
		return internalError(err)
	}
}
