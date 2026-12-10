package division_route

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/division_usecase"
	"ppl-m1-be/internal/usecase/utils"
	"ppl-m1-be/middleware"
	"ppl-m1-be/pkg/httpserver"
)

type Handler struct {
	uc *division_usecase.Usecase
}

func (h *Handler) List(c *gin.Context) {
	in, ok := listInput(c)
	if !ok {
		return
	}
	result, err := h.uc.List(c.Request.Context(), in)
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.SuccessList(c, toDivisionList(result.Items), in.Page, in.PerPage, result.Total)
}

func (h *Handler) Create(c *gin.Context) {
	req, ok := bindCreate(c)
	if !ok {
		return
	}
	div, err := h.uc.Create(c.Request.Context(), division_usecase.CreateInput{
		Code: req.Code, Name: req.Name,
		ActorID: middleware.GetClaims(c).UserID,
		IP:      c.ClientIP(),
	})
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusCreated, toDivisionResponse(div))
}

func listInput(c *gin.Context) (division_usecase.ListInput, bool) {
	page, perPage, ok := httpserver.ParsePage(c)
	if !ok {
		return division_usecase.ListInput{}, false
	}
	active, ok := httpserver.QueryBool(c, "is_active")
	return division_usecase.ListInput{
		IsActive: active, Page: page, PerPage: perPage,
	}, ok
}

func bindCreate(c *gin.Context) (createRequest, bool) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return req, false
	}
	if fields := extraFieldErrors(req); len(fields) > 0 {
		httpserver.FailFields(c, httpserver.MsgValidation, fields)
		return req, false
	}
	return req, true
}

func (h *Handler) GetPermissions(c *gin.Context) {
	id, ok := httpserver.ParamInt32(c, "id")
	if !ok {
		return
	}
	codes, err := h.uc.GetPermissions(c.Request.Context(), id)
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, toPermissionsResponse(id, codes))
}

func (h *Handler) SetPermissions(c *gin.Context) {
	id, ok := httpserver.ParamInt32(c, "id")
	if !ok {
		return
	}
	codes, ok := bindPermissionCodes(c)
	if !ok {
		return
	}
	err := h.uc.SetPermissions(c.Request.Context(), division_usecase.SetPermissionsInput{
		DivisionID: id, Codes: codes,
		ActorID: middleware.GetClaims(c).UserID,
		IP:      c.ClientIP(),
	})
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, toPermissionsResponse(id, codes))
}

func bindPermissionCodes(c *gin.Context) ([]string, bool) {
	var req setPermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return nil, false
	}
	if req.PermissionCodes == nil {
		httpserver.FailFields(c, httpserver.MsgValidation,
			map[string]string{"permission_codes": "Isian ini wajib diisi"})
		return nil, false
	}
	return *req.PermissionCodes, true
}

func (h *Handler) writeError(c *gin.Context, err error) {
	if errors.Is(err, division_usecase.ErrCodeTaken) {
		httpserver.Fail(c, http.StatusConflict, httpserver.CodeDivisionCodeDuplicate, "Kode divisi sudah dipakai")
		return
	}
	if errors.Is(err, division_usecase.ErrDivisionNotFound) {
		httpserver.Fail(c, http.StatusNotFound, httpserver.CodeNotFound, "Divisi tidak ditemukan")
		return
	}
	if message, ok := utils.PermissionAssignmentMessage(err); ok {
		httpserver.FailFields(c, httpserver.MsgValidation,
			map[string]string{"permission_codes": message})
		return
	}
	slog.Error("operasi divisi gagal", "error", err)
	httpserver.Fail(c, http.StatusInternalServerError, httpserver.CodeInternal, "Terjadi kesalahan pada server")
}
