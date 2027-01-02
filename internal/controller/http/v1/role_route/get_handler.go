package role_route

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/pkg/httpserver"
)

func (h *Handler) Get(c *gin.Context) {
	id, ok := httpserver.ParamInt32(c, "id")
	if !ok {
		return
	}
	role, err := h.uc.Get(c.Request.Context(), id)
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, toRoleResponse(role))
}