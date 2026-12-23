package registry_route

import (
	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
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

	admin := registry.Group("", middleware.RequirePermission("iam.permission.manage"))
	admin.POST("/modules", h.CreateModule)
	admin.PATCH("/modules/:code", h.UpdateModule)
	registry.GET("/permissions", h.ListPermissions)
	registry.POST("/permissions", h.Register)
	registry.DELETE("/permissions/:slug", h.DeletePermission)
	registry.PATCH("/permissions/:slug", h.UpdatePermission)
	registry.POST("/actions", h.ProposeAction)
	admin.POST("/permissions/:slug/approve", h.ReviewPermission(sqlc.ReviewStatusApproved))
	admin.POST("/permissions/:slug/reject", h.ReviewPermission(sqlc.ReviewStatusRejected))
	admin.POST("/actions/:code/approve", h.ReviewAction(sqlc.ReviewStatusApproved))
	admin.POST("/actions/:code/reject", h.ReviewAction(sqlc.ReviewStatusRejected))
	admin.PATCH("/domains/:code/status", h.SetDomainStatus)
}