package role_route

import (
	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/role_usecase"
	"ppl-m1-be/internal/usecase/utils"
	"ppl-m1-be/middleware"
)

func Mount(rg *gin.RouterGroup, uc *role_usecase.Usecase, tokens *utils.TokenMaker, store middleware.SessionStore) {
	h := &Handler{uc: uc}
	authn := middleware.AuthenticateCurrent(tokens, store)
	view := middleware.RequirePermission("iam.role.view")
	roles := rg.Group("/roles", authn)
	roles.GET("", view, h.List)
	roles.POST("", middleware.RequirePermission("iam.role.create"), h.Create)
	roles.GET("/:id/permissions", view, h.GetRolePermissions)
	roles.PUT("/:id/permissions", middleware.RequirePermission("iam.role.assign"), h.SetRolePermissions)
	rg.GET("/permissions", authn, middleware.RequirePermission("iam.permission.view"), h.ListPermissions)
	roles.PATCH("/:id", middleware.RequirePermission("iam.role.edit"), h.Update)
	roles.PATCH("/:id/status", middleware.RequirePermission("iam.role.deactivate"), h.SetStatus)
	roles.GET("/:id", view, h.Get)
}