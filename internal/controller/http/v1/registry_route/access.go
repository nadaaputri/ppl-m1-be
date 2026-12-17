package registry_route

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/middleware"
	"ppl-m1-be/pkg/httpserver"
)

func actor(c *gin.Context) registry_usecase.Actor {
	return registry_usecase.Actor{ID: middleware.GetClaims(c).UserID, IP: c.ClientIP()}
}

func ownsModule(c *gin.Context, module string) bool {
	claims := middleware.GetClaims(c)
	if claims.IsSuperAdmin || (claims.Module != nil && *claims.Module == module) {
		return true
	}
	httpserver.Fail(c, http.StatusForbidden, httpserver.CodeForbidden, "Anda hanya boleh mengelola data modul sendiri")
	return false
}

func writeError(c *gin.Context, err error) {
	var field *registry_usecase.FieldError
	switch {
	case errors.As(err, &field):
		httpserver.FailFields(c, httpserver.MsgValidation, map[string]string{field.Field: field.Message})
	case errors.Is(err, registry_usecase.ErrModuleNotFound):
		httpserver.Fail(c, http.StatusNotFound, httpserver.CodeNotFound, "Modul tidak ditemukan")
	default:
		slog.Error("operasi registry gagal", "error", err)
		httpserver.Fail(c, http.StatusInternalServerError, httpserver.CodeInternal, "Terjadi kesalahan pada server")
	}
}