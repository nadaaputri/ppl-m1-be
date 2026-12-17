package registry_route

import (
	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/internal/usecase/utils"
	"ppl-m1-be/middleware"
)

func Mount(rg *gin.RouterGroup, uc *registry_usecase.Usecase, tokens *utils.TokenMaker, store middleware.SessionStore) {
	h := &Handler{uc: uc}
	registry := rg.Group("/permission-registry",
		middleware.AuthenticateCurrent(tokens, store),
		middleware.RequirePermission("iam.permission.submit"),
	)
	registry.GET("/reference", h.Reference)
	registry.POST("/domains", h.CreateDomain)

	admin := registry.Group("", middleware.RequireSuperAdmin())
	admin.POST("/modules", h.CreateModule)
	admin.PATCH("/modules/:code", h.UpdateModule)
}