package registry_route

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/pkg/httpserver"
)

func (h *Handler) CreateModule(c *gin.Context) {
	in, ok := bindModule(c)
	if !ok {
		return
	}
	row, err := h.uc.CreateModule(c.Request.Context(), in)
	if err != nil {
		writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusCreated, toModule(row))
}

func (h *Handler) UpdateModule(c *gin.Context) {
	in, ok := bindModule(c)
	if !ok {
		return
	}
	in.Code = c.Param("code")
	row, err := h.uc.UpdateModule(c.Request.Context(), in)
	if err != nil {
		writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, toModule(row))
}

func bindModule(c *gin.Context) (registry_usecase.ModuleInput, bool) {
	var req moduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return registry_usecase.ModuleInput{}, false
	}
	return registry_usecase.ModuleInput{
		Code: req.Code, Name: req.Name, AdminUserID: req.AdminUserID,
		AppURL: req.AppURL, Actor: actor(c),
	}, true
}