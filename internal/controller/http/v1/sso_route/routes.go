package sso_route

import (
	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/sso_usecase"
	"ppl-m1-be/internal/usecase/utils"
	"ppl-m1-be/middleware"
)

func Mount(
	rg *gin.RouterGroup,
	uc *sso_usecase.Usecase,
	tokens *utils.TokenMaker,
	store middleware.SessionStore,
) {
	handler := &Handler{uc: uc}
	protected := middleware.AuthenticateCurrent(tokens, store)

	rg.GET("/me/modules", protected, handler.MyModules)
	rg.POST("/auth/handoff", protected, handler.Handoff)
	rg.POST("/auth/exchange", handler.Exchange)
}