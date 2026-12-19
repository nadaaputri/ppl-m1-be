package registry_route

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/middleware"
	"ppl-m1-be/pkg/httpserver"
)

func (h *Handler) UpdatePermission(c *gin.Context) {
	var req updateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return
	}
	claims := middleware.GetClaims(c)
	row, err := h.uc.UpdatePermission(c.Request.Context(), registry_usecase.UpdateInput{
		Slug: c.Param("slug"), Name: req.Name, Description: req.Description,
		Module: callerModule(c), IsSuper: claims.IsSuperAdmin, Actor: actor(c),
	})
	if err != nil {
		writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, toListed(row))
}

func (h *Handler) SetDomainStatus(c *gin.Context) {
	var req domainStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return
	}
	status, ok := parseDomainStatus(req.Status)
	if !ok {
		httpserver.FailFields(c, httpserver.MsgValidation, map[string]string{"status": "Status harus active atau suspended"})
		return
	}
	respondReview(c, h.uc.SetDomainStatus(c.Request.Context(),
		registry_usecase.DomainStatusInput{Code: c.Param("code"), Status: status, Actor: actor(c)}))
}

func (h *Handler) ProposeAction(c *gin.Context) {
	var req actionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return
	}
	if !ownsModule(c, req.Module) {
		return
	}
	action, err := h.uc.ProposeAction(c.Request.Context(), registry_usecase.ProposeInput{
		Module: req.Module, Code: req.Code, Description: req.Description, Actor: actor(c),
	})
	if err != nil {
		writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusCreated, toAction(action))
}

func parseDomainStatus(value string) (sqlc.DomainStatus, bool) {
	switch status := sqlc.DomainStatus(value); status {
	case sqlc.DomainStatusActive, sqlc.DomainStatusSuspended:
		return status, true
	}
	return "", false
}

func callerModule(c *gin.Context) string {
	if module := middleware.GetClaims(c).Module; module != nil {
		return *module
	}
	return ""
}