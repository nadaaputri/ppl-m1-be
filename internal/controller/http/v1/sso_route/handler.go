package sso_route

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/sso_usecase"
	"ppl-m1-be/middleware"
	"ppl-m1-be/pkg/httpserver"
)

type Handler struct {
	uc *sso_usecase.Usecase
}

func (h *Handler) MyModules(c *gin.Context) {
	claims := middleware.GetClaims(c)
	rows, err := h.uc.ListModules(c.Request.Context(), claims.UserID)
	if err != nil {
		slog.Error("daftar modul gagal", "error", err)
		httpserver.Fail(c, http.StatusInternalServerError, httpserver.CodeInternal, "Terjadi kesalahan pada server")
		return
	}
	httpserver.Success(c, http.StatusOK, toModules(rows))
}