package audit_route

import (
	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/audit_usecase"
	"ppl-m1-be/internal/usecase/utils"
	"ppl-m1-be/middleware"
)

func Mount(
	rg *gin.RouterGroup,
	uc *audit_usecase.Usecase,
	tokens *utils.TokenMaker,
	store middleware.SessionStore,
) {
	handler := &Handler{uc: uc}
	logs := rg.Group("",
		middleware.AuthenticateCurrent(tokens, store),
		middleware.RequirePermission("iam.audit-log.view"),
	)
	logs.GET("/audit-logs", handler.ListPartner)
	logs.GET("/platform/audit-logs", handler.ListPlatform)
}