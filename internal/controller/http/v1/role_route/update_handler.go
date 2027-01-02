package role_route

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/role_usecase"
	"ppl-m1-be/pkg/httpserver"
)

func (h *Handler) Update(c *gin.Context) {
	id, ok := httpserver.ParamInt32(c, "id")
	if !ok {
		return
	}
	req, ok := bindUpdate(c)
	if !ok {
		return
	}
	role, err := h.uc.Update(c.Request.Context(), toUpdateInput(id, req, actorOf(c)))
	if err != nil {
		h.writeChangeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, toRoleResponse(role))
}

func bindUpdate(c *gin.Context) (updateRequest, bool) {
	var req updateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return req, false
	}
	if fields := updateFieldErrors(req); len(fields) > 0 {
		httpserver.FailFields(c, httpserver.MsgValidation, fields)
		return req, false
	}
	return req, true
}

func (h *Handler) SetStatus(c *gin.Context) {
	id, ok := httpserver.ParamInt32(c, "id")
	if !ok {
		return
	}
	active, ok := bindRoleStatus(c)
	if !ok {
		return
	}
	in := role_usecase.StatusInput{ID: id, Active: active, Actor: actorOf(c)}
	role, err := h.uc.SetStatus(c.Request.Context(), in)
	if err != nil {
		h.writeChangeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, toRoleResponse(role))
}

func bindRoleStatus(c *gin.Context) (bool, bool) {
	var req roleStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return false, false
	}
	if req.IsActive == nil {
		httpserver.FailFields(c, httpserver.MsgValidation,
			map[string]string{"is_active": "Isian ini wajib diisi"})
		return false, false
	}
	return *req.IsActive, true
}

func (h *Handler) writeChangeError(c *gin.Context, err error) {
	var inUse *role_usecase.RoleInUseError
	switch {
	case errors.As(err, &inUse):
		httpserver.Fail(c, http.StatusConflict, httpserver.CodeRoleInUse, inUse.Error())
	case errors.Is(err, role_usecase.ErrRoleReserved):
		httpserver.Fail(c, http.StatusConflict, httpserver.CodeRoleReserved, "Peran bawaan tidak bisa dinonaktifkan")
	default:
		h.writeError(c, err)
	}
}