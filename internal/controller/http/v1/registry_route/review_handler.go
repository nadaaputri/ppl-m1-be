package registry_route

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/pkg/httpserver"
)

func (h *Handler) ReviewPermission(status sqlc.ReviewStatus) gin.HandlerFunc {
	return func(c *gin.Context) {
		err := h.uc.ReviewPermission(c.Request.Context(), c.Param("slug"), status, actor(c))
		respondReview(c, err)
	}
}

func (h *Handler) ReviewAction(status sqlc.ReviewStatus) gin.HandlerFunc {
	return func(c *gin.Context) {
		err := h.uc.ReviewAction(c.Request.Context(), c.Param("code"), status, actor(c))
		respondReview(c, err)
	}
}

func respondReview(c *gin.Context, err error) {
	if err != nil {
		writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, nil)
}