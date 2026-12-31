package admin

import (
	"net/http"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
)

func CreateAdministrator(c *gin.Context) error {
	var in dto.CreateUserRequest
	if err := params.ReadBody(c, &in); err != nil {
		return err
	}
	id, err := services.PlatformService.SaveAdministrator(c.Request.Context(), "", in)
	logPlatformAudit(c, "admin:create", id, err)
	if err != nil {
		return err
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, gin.H{"id": id})
}

func EditAdministrator(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "userID")
	if err != nil {
		return err
	}
	var in dto.AdminUpdateUserRequest
	if err = params.ReadBody(c, &in); err != nil {
		return err
	}
	_, err = services.PlatformService.SaveAdministrator(
		c.Request.Context(),
		id,
		dto.CreateUserRequest{
			Username:    in.Username,
			DisplayName: in.DisplayName,
			Email:       in.Email,
			Phone:       in.Phone,
		},
	)
	logPlatformAudit(c, "admin:update", id, err)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func ResetAdministratorPassword(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "userID")
	if err != nil {
		return err
	}
	var in dto.ResetPasswordRequest
	if err = params.ReadBody(c, &in); err != nil {
		return err
	}
	actor, _ := middleware.CurrentUser(c)
	err = services.PlatformService.ResetAdministratorPassword(
		c.Request.Context(),
		actor.ID,
		id,
		in.Password,
	)
	logPlatformAudit(c, "admin:reset-password", id, err)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}

func AdministratorStatus(c *gin.Context) error {
	id, err := httpx.GetPathUUID(c, "userID")
	if err != nil {
		return err
	}
	var in dto.UpdateUserStatusRequest
	if err = params.ReadBody(c, &in); err != nil {
		return err
	}
	actor, _ := middleware.CurrentUser(c)
	err = services.PlatformService.SetAdministratorStatus(
		c.Request.Context(),
		actor.ID,
		id,
		in.Status,
	)
	action := "admin:disable"
	if in.Status == 1 {
		action = "admin:enable"
	}
	logPlatformAudit(c, action, id, err)
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, nil)
}
