package integration_route

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/integration_usecase"
	"ppl-m1-be/pkg/httpserver"
)

type Handler struct {
	uc *integration_usecase.Usecase
}

func (h *Handler) SetPartnerAccount(c *gin.Context) {
	userID, ok := httpserver.ParamInt32(c, "user_id")
	if !ok {
		return
	}
	var req partnerAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpserver.BindError(c, err)
		return
	}
	account, err := h.uc.SetPartnerAccount(c.Request.Context(),
		toPartnerAccountInput(req, userID, c.ClientIP()))
	if err != nil {
		h.writeError(c, err)
		return
	}
	httpserver.Success(c, http.StatusOK, toPartnerAccountResponse(account))
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, integration_usecase.ErrUnitUsahaRequired):
		httpserver.FailFields(c, httpserver.MsgValidation,
			map[string]string{"unit_usaha_id": "Wajib diisi saat status active"})
	case errors.Is(err, integration_usecase.ErrInvalidStatus):
		httpserver.FailFields(c, httpserver.MsgValidation,
			map[string]string{"status": "Hanya active atau suspended"})
	case errors.Is(err, integration_usecase.ErrUserNotFound):
		httpserver.Fail(c, http.StatusNotFound, httpserver.CodeUserNotFound, "Akun tidak ditemukan")
	case errors.Is(err, integration_usecase.ErrAccountInactive):
		httpserver.Fail(c, http.StatusConflict, httpserver.CodeAccountNotEligible, "Akun nonaktif")
	case errors.Is(err, integration_usecase.ErrAccountNotEligible):
		httpserver.Fail(c, http.StatusConflict, httpserver.CodeAccountNotEligible,
			"Hanya akun customer atau partner yang bisa dihubungkan ke partner")
	case errors.Is(err, integration_usecase.ErrAccountLinkedElsewhere):
		httpserver.Fail(c, http.StatusConflict, httpserver.CodePartnerAlreadyLinked,
			"Akun sudah terhubung ke partner lain")
	case errors.Is(err, integration_usecase.ErrPartnerLinkedElsewhere):
		httpserver.Fail(c, http.StatusConflict, httpserver.CodePartnerAlreadyLinked,
			"Partner sudah terhubung ke akun lain")
	default:
		slog.Error("integrasi akun partner gagal", "error", err)
		httpserver.Fail(c, http.StatusInternalServerError, httpserver.CodeInternal, "Terjadi kesalahan pada server")
	}
}
