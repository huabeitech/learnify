package auth

import (
	"net/http"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"

	"github.com/gin-gonic/gin"
)

func inviteScope(c *gin.Context) *services.Scope {
	return services.NewScope(tenant.DB(sqls.DB(), c.Request.Context()), actorID(c))
}

func InvitationOptions(c *gin.Context) error {
	result, err := services.InvitationService.Options(inviteScope(c))
	if err != nil {
		return err
	}
	return httpx.WriteJSON(c, result)
}

func CreateInvitation(c *gin.Context) error {
	var in dto.InvitationInput
	if e := params.ReadJSON(c, &in); e != nil {
		return e
	}
	result, e := services.InvitationService.Create(inviteScope(c), in)
	if e != nil {
		return e
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, result)
}

func Invitations(c *gin.Context) error {
	q := params.NewQueryParams(c)
	p, e := q.Page()
	if e != nil {
		return e
	}
	result, e := services.InvitationService.List(
		inviteScope(c),
		p,
		q.Get("keyword"),
		q.Get("status"),
	)
	if e != nil {
		return e
	}
	c.Header("Cache-Control", "no-store")
	return httpx.WriteJSON(c, result)
}

func InvitationMembers(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "邀请 ID 无效")
	}
	p, e := params.NewQueryParams(c).Page()
	if e != nil {
		return e
	}
	result, e := services.InvitationService.Members(inviteScope(c), id, p)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, result)
}

func RevokeInvitation(c *gin.Context) error {
	id, e := httpx.GetPathUint64(c, "id")
	if e != nil || id == 0 {
		return httpx.NewError(httpx.CodeInvalidParam, "邀请 ID 无效")
	}
	if e = services.InvitationService.Revoke(inviteScope(c), id); e != nil {
		return e
	}
	return httpx.WriteJSON(c, nil)
}

func PreviewInvitation(c *gin.Context) error {
	result, e := services.InvitationService.Preview(c.Request.Context(), c.Param("token"))
	if e != nil {
		return e
	}
	c.Header("Cache-Control", "no-store")
	return httpx.WriteJSON(c, result)
}

func SendInvitationCode(c *gin.Context) error {
	var in dto.InvitationJoin
	if e := params.ReadJSON(c, &in); e != nil {
		return e
	}
	if e := services.InvitationService.SendCode(c.Request.Context(), in, c.ClientIP()); e != nil {
		return e
	}
	return httpx.WriteJSON(c, nil)
}

func VerifyInvitation(c *gin.Context) error {
	var in dto.InvitationJoin
	if e := params.ReadJSON(c, &in); e != nil {
		return e
	}
	result, e := services.InvitationService.Verify(c.Request.Context(), in)
	if e != nil {
		return e
	}
	return httpx.WriteJSON(c, result)
}

func JoinOrganization(c *gin.Context) error {
	var in dto.InvitationJoin
	if e := params.ReadJSON(c, &in); e != nil {
		return e
	}
	result, e := services.InvitationService.Join(c.Request.Context(), in, requestMeta(c))
	if e != nil {
		return e
	}
	return httpx.WriteHTTPStatusJSON(c, http.StatusCreated, result)
}
