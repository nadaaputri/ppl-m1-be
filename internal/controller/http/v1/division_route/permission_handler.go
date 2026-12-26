package division_route

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/division_usecase"
	"ppl-m1-be/middleware"
	"ppl-m1-be/pkg/httpserver"
)

type setPermissionsRequest struct {
	PermissionCodes *[]string `json:"permission_codes" binding:"required"`
}

type divisionPermissionsResponse struct {
	DivisionID      int32    `json:"division_id"`
	PermissionCodes []string `json:"permission_codes"`
}

func toPermissionsResponse(id int32, codes []string) divisionPermissionsResponse {
	if codes == nil {
		codes = []string{}
	}
	return divisionPermissionsResponse{DivisionID: id, PermissionCodes: codes}
}

func (h *Handler) GetPermissions(c *gin.Context) {
	id, ok := httpserver.ParamInt32(c, "id")
	if !ok {
		return
	}
	codes, err := h.uc.GetPermissions(c.Request.Context(), id)
	if err != nil {
		h.writePermissionsError(c, err)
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
	if err := h.uc.SetPermissions(c.Request.Context(), id, codes, actorOf(c)); err != nil {
		h.writePermissionsError(c, err)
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

func actorOf(c *gin.Context) division_usecase.Actor {
	claims := middleware.GetClaims(c)
	division := ""
	if claims.Division != nil {
		division = *claims.Division
	}
	return division_usecase.Actor{
		ID: claims.UserID, IP: c.ClientIP(), Division: division,
		Permissions: claims.Permissions, IsSuper: claims.IsSuperAdmin,
	}
}

func (h *Handler) writePermissionsError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, division_usecase.ErrDivisionNotFound):
		httpserver.Fail(c, http.StatusNotFound, httpserver.CodeNotFound, "Divisi tidak ditemukan")
	case errors.Is(err, division_usecase.ErrGrantNotOwned),
		errors.Is(err, division_usecase.ErrOwnDivision):
		httpserver.Fail(c, http.StatusForbidden, httpserver.CodeForbidden, err.Error())
	case isPermissionInputError(err):
		httpserver.FailFields(c, httpserver.MsgValidation,
			map[string]string{"permission_codes": permissionMessage(err)})
	default:
		slog.Error("atur hak akses divisi gagal", "error", err)
		httpserver.Fail(c, http.StatusInternalServerError, httpserver.CodeInternal, "Terjadi kesalahan pada server")
	}
}

func isPermissionInputError(err error) bool {
	return errors.Is(err, division_usecase.ErrPermissionNotFound) ||
		errors.Is(err, division_usecase.ErrDuplicatePermission) ||
		errors.Is(err, division_usecase.ErrInvalidPermissionCode)
}

func permissionMessage(err error) string {
	switch {
	case errors.Is(err, division_usecase.ErrDuplicatePermission):
		return "Terdapat kode permission duplikat"
	case errors.Is(err, division_usecase.ErrInvalidPermissionCode):
		return "Format kode permission tidak valid"
	}
	return "Permission tidak terdaftar atau belum disetujui"
}