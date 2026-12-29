package auth

import (
	"learnify/server/internal/config"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
)

func RegistrationOptions(c *gin.Context) error {
	return httpx.WriteJSON(c, gin.H{"enabled": config.Current().CloudRegistration})
}

func SendRegistrationCode(c *gin.Context) error {
	var in dto.Registration
	if e := params.ReadBody(c, &in); e != nil {
		return e
	}
	if e := services.RegistrationService.SendCode(c.Request.Context(), in.Email, c.ClientIP()); e != nil {
		return e
	}
	return httpx.WriteJSON(c, nil)
}

func VerifyRegistration(c *gin.Context) error {
	var in dto.Registration
	if e := params.ReadBody(c, &in); e != nil {
		return e
	}
	result, e := services.RegistrationService.Verify(c.Request.Context(), in)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, result)
}

func Register(c *gin.Context) error {
	var in dto.Registration
	if e := params.ReadBody(c, &in); e != nil {
		return e
	}
	result, e := services.RegistrationService.Complete(c.Request.Context(), in, requestMeta(c))
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, result)
}
