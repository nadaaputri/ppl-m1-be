package registry_route

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/internal/usecase/utils"
	"ppl-m1-be/middleware"
	"ppl-m1-be/pkg/httpserver"
)

func Mount(
	rg *gin.RouterGroup,
	uc *registry_usecase.Usecase,
	tokens *utils.TokenMaker,
	store middleware.SessionStore,
) {
	handler := &Handler{uc: uc}
	registry := rg.Group("/permission-registry",
		middleware.AuthenticateCurrent(tokens, store),
		requireRegistryActor,
	)
	registry.GET("/reference", handler.Reference)
	registry.POST("/domains", handler.CreateDomain)
	registry.GET("/permissions", handler.ListPermissions)
	registry.POST("/permissions", handler.RegisterPermissions)
	registry.PATCH("/permissions/:slug", handler.UpdatePermission)
	registry.DELETE("/permissions/:slug", handler.DeletePermission)
	registry.POST("/actions", handler.ProposeAction)

	super := middleware.RequireSuperAdmin()
	registry.PATCH("/domains/:code/status", super, handler.SetDomainStatus)
	registry.POST("/modules", super, handler.CreateModule)
	registry.PATCH("/modules/:code", super, handler.UpdateModule)
	registry.POST("/actions/:code/approve", super, handler.ApproveAction)
	registry.POST("/actions/:code/reject", super, handler.RejectAction)
	registry.POST("/permissions/:slug/approve", super, handler.ApprovePermission)
	registry.POST("/permissions/:slug/reject", super, handler.RejectPermission)
}

// Registry hanya untuk super admin dan admin modul. Sengaja tidak memakai
// RequirePermission: izin iam.permission.submit yang dipasang ke peran biasa
// tidak boleh membuka registry.
func requireRegistryActor(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims == nil || (!claims.IsSuperAdmin && claims.Module == nil) {
		httpserver.Fail(c, http.StatusForbidden, httpserver.CodeForbidden,
			"Anda tidak memiliki akses ke fitur ini")
		c.Abort()
		return
	}
	c.Next()
}
