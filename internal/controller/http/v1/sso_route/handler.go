package sso_route

import (
	"errors"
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

func (h *Handler) Handoff(c *gin.Context) {
	var req handoffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return
	}
	claims := middleware.GetClaims(c)
	in := sso_usecase.HandoffInput{UserID: claims.UserID, Module: req.Module, IP: c.ClientIP()}
	res, err := h.uc.Handoff(c.Request.Context(), in)
	if err != nil {
		writeHandoffError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	httpserver.Success(c, http.StatusCreated, toHandoff(res))
}

func writeHandoffError(c *gin.Context, err error) {
	if errors.Is(err, sso_usecase.ErrModuleNotAllowed) {
		httpserver.Fail(c, http.StatusForbidden, httpserver.CodeModuleNotAllowed, "Anda tidak memiliki akses ke modul ini")
		return
	}
	slog.Error("serah-terima modul gagal", "error", err)
	httpserver.Fail(c, http.StatusInternalServerError, httpserver.CodeInternal, "Terjadi kesalahan pada server")
}