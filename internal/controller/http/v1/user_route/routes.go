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
	rg.POST("/auth/registrations", handler.Register)
	authn := middleware.AuthenticateCurrent(tokens, store)
	superOnly := middleware.RequireSuperAdmin()
	mountCreate(rg, handler, authn, superOnly, serviceKey)
	mountManage(rg, handler, authn, superOnly)
}

func mountCreate(rg *gin.RouterGroup, h *Handler, authn, superOnly gin.HandlerFunc, key string) {
	rg.POST("/users",
		middleware.ServiceKey(middleware.CallerM3, key),
		middleware.UnlessService(authn),
		middleware.UnlessService(superOnly),
		h.CreateUser,
	)
}

func mountManage(rg *gin.RouterGroup, h *Handler, authn, superOnly gin.HandlerFunc) {
	users := rg.Group("/users", authn, superOnly)
	users.GET("", h.ListUsers)
	users.GET("/:id", h.GetUser)
	users.PATCH("/:id", h.UpdateUser)
	users.PATCH("/:id/status", h.SetUserStatus)
	users.DELETE("/:id", h.DeactivateUser)
}