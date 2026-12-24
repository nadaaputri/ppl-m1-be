package division_route

import (
	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/division_usecase"
	"ppl-m1-be/internal/usecase/utils"
	"ppl-m1-be/middleware"
)

func Mount(
	rg *gin.RouterGroup,
	uc *division_usecase.Usecase,
	tokens *utils.TokenMaker,
	store middleware.SessionStore,
) {
	handler := &Handler{uc: uc}
	view := middleware.RequirePermission("iam.division.view")
	divisions := rg.Group("/divisions", middleware.AuthenticateCurrent(tokens, store))
	divisions.GET("", view, handler.List)
	divisions.POST("", middleware.RequirePermission("iam.division.create"), handler.Create)
	divisions.GET("/:id/permissions", view, handler.GetPermissions)
	divisions.PUT("/:id/permissions", middleware.RequirePermission("iam.division.assign"), handler.SetPermissions)
}