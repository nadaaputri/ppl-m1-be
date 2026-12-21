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

type Handler struct {
	uc *registry_usecase.Usecase
}

func (h *Handler) Reference(c *gin.Context) {
	ref, err := h.uc.Reference(c.Request.Context())
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, toReferenceResponse(ref))
}

func (h *Handler) CreateModule(c *gin.Context) {
	var req createModuleRequest
	if !bind(c, &req) {
		return
	}
	module, err := h.uc.CreateModule(c.Request.Context(), actor(c), registry_usecase.ModuleInput{
		Code: req.Code, Name: req.Name, AdminUserID: req.AdminUserID, AppURL: req.AppURL,
	})
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusCreated, toModuleResponse(module))
}

func (h *Handler) UpdateModule(c *gin.Context) {
	var req updateModuleRequest
	if !bind(c, &req) {
		return
	}
	module, err := h.uc.UpdateModule(c.Request.Context(), actor(c), registry_usecase.ModuleInput{
		Code: c.Param("code"), Name: req.Name, AdminUserID: req.AdminUserID, AppURL: req.AppURL,
	})
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, toModuleResponse(module))
}

func (h *Handler) CreateDomain(c *gin.Context) {
	var req createDomainRequest
	if !bind(c, &req) {
		return
	}
	domain, err := h.uc.CreateDomain(c.Request.Context(), actor(c), registry_usecase.DomainInput{
		Module: req.Module, Code: req.Code, Name: req.Name, Description: req.Description,
	})
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusCreated, toDomainResponse(domain))
}

func (h *Handler) SetDomainStatus(c *gin.Context) {
	var req domainStatusRequest
	if !bind(c, &req) {
		return
	}
	if err := h.uc.SetDomainStatus(c.Request.Context(), actor(c), c.Param("code"), req.Status); err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, nil)
}

func (h *Handler) ProposeAction(c *gin.Context) {
	var req proposeActionRequest
	if !bind(c, &req) {
		return
	}
	action, err := h.uc.ProposeAction(c.Request.Context(), actor(c), registry_usecase.ActionInput{
		Module: req.Module, Code: req.Code, Description: req.Description,
	})
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusCreated, actionResponse(action))
}

func (h *Handler) ApproveAction(c *gin.Context) {
	h.reviewAction(c, true)
}

func (h *Handler) RejectAction(c *gin.Context) {
	h.reviewAction(c, false)
}

func (h *Handler) reviewAction(c *gin.Context, approve bool) {
	if err := h.uc.ReviewAction(c.Request.Context(), actor(c), c.Param("code"), approve); err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, nil)
}

func (h *Handler) ApprovePermission(c *gin.Context) {
	h.reviewPermission(c, true)
}

func (h *Handler) RejectPermission(c *gin.Context) {
	h.reviewPermission(c, false)
}

func (h *Handler) reviewPermission(c *gin.Context, approve bool) {
	if err := h.uc.ReviewPermission(c.Request.Context(), actor(c), c.Param("slug"), approve); err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, nil)
}

// bind hanya membaca JSON; aturan isian diperiksa usecase agar pesannya sesuai kontrak.
func bind(c *gin.Context, req any) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		httpserver.BindError(c, err)
		return false
	}
	return true
}

func actor(c *gin.Context) registry_usecase.Actor {
	claims := middleware.GetClaims(c)
	return registry_usecase.Actor{
		UserID: claims.UserID, IsSuperAdmin: claims.IsSuperAdmin,
		Module: claims.Module, IP: c.ClientIP(),
	}
}

func (h *Handler) writeError(c *gin.Context, err error) {
	var field *registry_usecase.FieldError
	var ownership *registry_usecase.OwnershipError
	var payload *registry_usecase.PayloadError
	var inUse *registry_usecase.InUseError
	var actionPending *registry_usecase.ActionNotApprovedError
	switch {
	case errors.As(err, &payload):
		writePayloadError(c, payload)
	case errors.As(err, &inUse):
		httpserver.Fail(c, http.StatusConflict, httpserver.CodePermissionInUse, inUse.Error())
	case errors.Is(err, registry_usecase.ErrActionNotFound):
		httpserver.Fail(c, http.StatusNotFound, httpserver.CodeNotFound, "Aksi kustom tidak ditemukan")
	case errors.Is(err, registry_usecase.ErrActionReviewed):
		httpserver.Fail(c, http.StatusConflict, httpserver.CodeActionReviewed, "Aksi ini sudah ditinjau")
	case errors.Is(err, registry_usecase.ErrPermissionReviewed):
		httpserver.Fail(c, http.StatusConflict, httpserver.CodePermissionReviewed, "Hak akses ini sudah ditinjau")
	case errors.As(err, &actionPending):
		httpserver.Fail(c, http.StatusConflict, httpserver.CodeActionNotApproved, actionPending.Error())
	case errors.Is(err, registry_usecase.ErrPermissionNotFound):
		httpserver.Fail(c, http.StatusNotFound, httpserver.CodeNotFound, "Hak akses tidak ditemukan")
	case errors.As(err, &field):
		httpserver.FailFields(c, "Data tidak sesuai kontrak hak akses",
			map[string]string{field.Field: field.Message})
	case errors.As(err, &ownership):
		httpserver.Fail(c, http.StatusForbidden, httpserver.CodeForbidden, ownership.Error())
	case errors.Is(err, registry_usecase.ErrModuleNotFound):
		httpserver.Fail(c, http.StatusNotFound, httpserver.CodeNotFound, "Modul tidak ditemukan")
	case errors.Is(err, registry_usecase.ErrDomainNotFound):
		httpserver.Fail(c, http.StatusNotFound, httpserver.CodeNotFound, "Domain tidak ditemukan")
	default:
		slog.Error("operasi registry hak akses gagal", "error", err)
		httpserver.Fail(c, http.StatusInternalServerError, httpserver.CodeInternal, "Terjadi kesalahan pada server")
	}
}
