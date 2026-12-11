package integration_route

import (
	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/integration_usecase"
	"ppl-m1-be/middleware"
)

// Mount memasang endpoint yang dipanggil server modul lain, bukan browser.
// Autentikasinya kunci layanan, bukan token pengguna.
func Mount(rg *gin.RouterGroup, uc *integration_usecase.Usecase, m3ServiceKey string) {
	handler := &Handler{uc: uc}
	m3 := rg.Group("/integrations/m3", middleware.RequireServiceKey(m3ServiceKey))
	m3.PUT("/partner-accounts/:user_id", handler.SetPartnerAccount)
}
