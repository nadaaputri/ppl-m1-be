package sso_route

import (
	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/sso_usecase"
	"ppl-m1-be/internal/usecase/utils"
	"ppl-m1-be/middleware"
)

// Mount memasang endpoint pengalih modul.
//   - GET  /me/modules     : modul yang boleh dibuka akun yang sedang login.
//   - POST /auth/handoff   : membuat kode serah-terima login sekali pakai (perlu token).
//   - POST /auth/exchange  : dipanggil aplikasi modul tujuan untuk menukar kode dengan
//     token; tanpa token karena pemanggilnya belum login.
func Mount(
	rg *gin.RouterGroup,
	uc *sso_usecase.Usecase,
	tokens *utils.TokenMaker,
	store middleware.SessionStore,
) {
	handler := &Handler{uc: uc}
	protected := middleware.AuthenticateCurrent(tokens, store)

	rg.GET("/me/modules", protected, handler.Modules)
	rg.POST("/auth/handoff", protected, handler.Handoff)
	rg.POST("/auth/exchange", handler.Exchange)
}
