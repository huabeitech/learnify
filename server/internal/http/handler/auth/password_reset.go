package auth

import (
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
)

func RequestPasswordReset(c *gin.Context) error {
	var in struct {
		Email string `json:"email"`
	}
	if err := params.ReadBody(c, &in); err != nil {
		return err
	}
	if err := services.AuthService.RequestPasswordReset(in.Email, c.ClientIP()); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func VerifyPasswordReset(c *gin.Context) error {
	var in struct {
		Ticket string `json:"ticket"`
	}
	if err := params.ReadBody(c, &in); err != nil {
		return err
	}
	if err := services.AuthService.VerifyPasswordReset(c.Request.Context(), in.Ticket); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func ConfirmPasswordReset(c *gin.Context) error {
	var in struct {
		Ticket   string `json:"ticket"`
		Password string `json:"password"`
	}
	if err := params.ReadBody(c, &in); err != nil {
		return err
	}
	if err := services.AuthService.ConfirmPasswordReset(c.Request.Context(), in.Ticket, in.Password); err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
