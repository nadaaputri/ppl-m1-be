package registry_route

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/pkg/httpserver"
)

func writeEntryErrors(c *gin.Context, e *registry_usecase.EntryErrors) {
	message := "Payload tidak sesuai kontrak hak akses"
	if !e.Conflict {
		httpserver.FailFields(c, message, e.Fields)
		return
	}
	c.JSON(http.StatusConflict, gin.H{"success": false, "error": gin.H{
		"code": "PERMISSION_CONFLICT", "message": "Sebagian slug sudah terdaftar", "fields": e.Fields,
	}})
}

func writeReviewError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, registry_usecase.ErrPermissionNotFound), errors.Is(err, registry_usecase.ErrActionNotFound),
		errors.Is(err, registry_usecase.ErrDomainNotFound):
		httpserver.Fail(c, http.StatusNotFound, httpserver.CodeNotFound, err.Error())
	case errors.Is(err, registry_usecase.ErrAlreadyReviewed):
		httpserver.Fail(c, http.StatusConflict, "PERMISSION_ALREADY_REVIEWED", "Data ini sudah ditinjau")
	case errors.Is(err, registry_usecase.ErrActionNotApproved):
		httpserver.Fail(c, http.StatusConflict, "ACTION_NOT_APPROVED", "Setujui aksi kustomnya terlebih dahulu")
	default:
		writeDeleteError(c, err)
	}
}

func writeDeleteError(c *gin.Context, err error) {
	var used *registry_usecase.InUseError
	switch {
	case errors.Is(err, registry_usecase.ErrNotOwner):
		httpserver.Fail(c, http.StatusForbidden, httpserver.CodeForbidden, "Anda hanya boleh mengelola data modul sendiri")
	case errors.As(err, &used):
		httpserver.Fail(c, http.StatusConflict, "PERMISSION_IN_USE", used.Error()+"; cabut dari peran terlebih dahulu")
	default:
		slog.Error("operasi registry gagal", "error", err)
		httpserver.Fail(c, http.StatusInternalServerError, httpserver.CodeInternal, "Terjadi kesalahan pada server")
	}
}