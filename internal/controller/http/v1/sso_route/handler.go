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

type moduleResponse struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	AppURL string `json:"app_url"`
}

type handoffRequest struct {
	Module string `json:"module" binding:"required"`
}

type handoffResponse struct {
	Code        string `json:"code"`
	ExpiresIn   int    `json:"expires_in"`
	RedirectURL string `json:"redirect_url"`
}

type exchangeRequest struct {
	Code   string `json:"code" binding:"required"`
	Module string `json:"module" binding:"required"`
}

// Sama dengan respons POST /auth/login agar modul tujuan bisa memakai alur yang sama.
type exchangeResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

func (h *Handler) Modules(c *gin.Context) {
	modules, err := h.uc.Modules(c.Request.Context(), account(c))
	if err != nil {
		h.writeError(c, err)
		return
	}
	out := make([]moduleResponse, 0, len(modules))
	for _, m := range modules {
		out = append(out, moduleResponse{Code: m.Code, Name: m.Name, AppURL: m.AppURL})
	}
	httpserver.Success(c, http.StatusOK, out)
}

func (h *Handler) Handoff(c *gin.Context) {
	var req handoffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return
	}
	result, err := h.uc.Handoff(c.Request.Context(), account(c), req.Module)
	if err != nil {
		h.writeError(c, err)
		return
	}
	// Kode hanya boleh dibaca peminta; jangan disimpan di cache mana pun.
	c.Header("Cache-Control", "no-store")
	httpserver.Success(c, http.StatusCreated, handoffResponse{
		Code: result.Code, ExpiresIn: result.ExpiresIn, RedirectURL: result.RedirectURL,
	})
}

func (h *Handler) Exchange(c *gin.Context) {
	var req exchangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return
	}
	result, err := h.uc.Exchange(c.Request.Context(), req.Code, req.Module, c.ClientIP())
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	httpserver.Success(c, http.StatusOK, exchangeResponse{
		AccessToken: result.AccessToken, TokenType: "Bearer", ExpiresIn: result.ExpiresIn,
	})
}

func account(c *gin.Context) sso_usecase.Account {
	claims := middleware.GetClaims(c)
	return sso_usecase.Account{
		UserID: claims.UserID, Name: claims.Name,
		IsSuperAdmin: claims.IsSuperAdmin, IP: c.ClientIP(),
	}
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, sso_usecase.ErrModuleNotAllowed):
		httpserver.Fail(c, http.StatusForbidden, httpserver.CodeModuleNotAllowed,
			"Modul ini tidak tersedia untuk akun Anda")
	case errors.Is(err, sso_usecase.ErrInvalidCode):
		httpserver.Fail(c, http.StatusUnauthorized, httpserver.CodeInvalidHandoffCode,
			"Kode serah-terima tidak valid, sudah dipakai, atau kedaluwarsa")
	default:
		slog.Error("pengalih modul gagal", "error", err)
		httpserver.Fail(c, http.StatusInternalServerError, httpserver.CodeInternal,
			"Terjadi kesalahan pada server")
	}
}
