package registry_route

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/pkg/httpserver"
)

type Handler struct {
	uc *registry_usecase.Usecase
}

func (h *Handler) Reference(c *gin.Context) {
	ref, err := h.uc.Reference(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, gin.H{
		"modules":     mapList(ref.Modules, toModule),
		"domains":     mapList(ref.Domains, toDomain),
		"actions":     mapList(ref.Actions, toAction),
		"permissions": mapList(ref.Permissions, toIndex),
	})
}