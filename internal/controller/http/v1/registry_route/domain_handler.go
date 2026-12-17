package registry_route

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/pkg/httpserver"
)

func (h *Handler) CreateDomain(c *gin.Context) {
	var req domainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return
	}
	if !ownsModule(c, req.Module) {
		return
	}
	d, err := h.uc.CreateDomain(c.Request.Context(), registry_usecase.DomainInput{
		Module: req.Module, Code: req.Code, Name: req.Name,
		Description: req.Description, Actor: actor(c),
	})
	if err != nil {
		writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusCreated, toDomain(createdDomain(d)))
}

func createdDomain(d sqlc.PermissionDomain) sqlc.ListDomainsRow {
	return sqlc.ListDomainsRow{Code: d.Code, Name: d.Name, Description: d.Description,
		ModuleCode: d.ModuleCode, Status: d.Status, CreatedAt: d.CreatedAt}
}