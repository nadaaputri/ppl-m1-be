package user_route

import (
	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/user_usecase"
	"ppl-m1-be/internal/usecase/utils"
	"ppl-m1-be/middleware"
)

func Mount(
	rg *gin.RouterGroup,
	uc *user_usecase.Usecase,
	tokens *utils.TokenMaker,
	store middleware.SessionStore,
	serviceKey string,
) {
	handler := &Handler{uc: uc}
	authn := middleware.AuthenticateCurrent(tokens, store)
	mountCreate(rg, handler, authn, serviceKey)
	mountManage(rg, handler, authn)
}

func mountCreate(rg *gin.RouterGroup, h *Handler, authn gin.HandlerFunc, key string) {
	rg.POST("/users",
		middleware.ServiceKey(middleware.CallerM3, key),
		middleware.UnlessService(authn),
		middleware.UnlessService(middleware.RequirePermission("iam.user.create")),
		h.CreateUser,
	)
}

func mountManage(rg *gin.RouterGroup, h *Handler, authn gin.HandlerFunc) {
	perm := middleware.RequirePermission
	users := rg.Group("/users", authn)
	users.GET("", perm("iam.user.view"), h.ListUsers)
	users.GET("/:id", perm("iam.user.view"), h.GetUser)
	users.PATCH("/:id", perm("iam.user.edit"), h.UpdateUser)
	users.PATCH("/:id/status", perm("iam.user.deactivate"), h.SetUserStatus)
	users.DELETE("/:id", perm("iam.user.deactivate"), h.DeactivateUser)
}