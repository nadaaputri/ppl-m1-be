package registry_route

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/middleware"
	"ppl-m1-be/pkg/httpserver"
)

func (h *Handler) ListPermissions(c *gin.Context) {
	page, perPage, ok := httpserver.ParsePage(c)
	if !ok {
		return
	}
	rows, total, err := h.uc.List(c.Request.Context(), registry_usecase.ListInput{
		Search: c.Query("q"), Domain: c.Query("domain"), Module: c.Query("module"),
		Status: c.Query("status"), Page: page, PerPage: perPage,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	httpserver.SuccessList(c, mapList(rows, toListed), page, perPage, total)
}

func (h *Handler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return
	}
	if !ownsModule(c, req.Module) {
		return
	}
	rows, err := h.uc.Register(c.Request.Context(), registry_usecase.RegisterInput{
		Module: req.Module, Entries: mapList(req.Permissions, toEntry),
		Actor: actor(c), IsSuper: middleware.GetClaims(c).IsSuperAdmin,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusCreated, gin.H{"registered": mapList(rows, toRegistered)})
}

func (h *Handler) DeletePermission(c *gin.Context) {
	claims := middleware.GetClaims(c)
	in := registry_usecase.DeleteInput{
		Slug: c.Param("slug"), IsSuper: claims.IsSuperAdmin, Actor: actor(c),
	}
	if claims.Module != nil {
		in.Module = *claims.Module
	}
	respondReview(c, h.uc.DeletePermission(c.Request.Context(), in))
}