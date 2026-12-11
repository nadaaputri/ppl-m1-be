package v1

import (
	"github.com/gin-gonic/gin"

	"ppl-m1-be/config"
	"ppl-m1-be/internal/controller/http/v1/integration_route"
	"ppl-m1-be/internal/usecase/integration_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
)

func mountIntegration(api *gin.RouterGroup, store *sqlc.Queries, cfg config.Config) {
	uc := integration_usecase.New(store)
	integration_route.Mount(api, uc, cfg.M3ServiceKey)
}
