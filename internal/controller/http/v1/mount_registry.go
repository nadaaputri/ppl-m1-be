package v1

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/controller/http/v1/registry_route"
	"ppl-m1-be/internal/usecase/registry_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

func mountRegistry(api *gin.RouterGroup, db *sql.DB, store *sqlc.Queries, tokens *utils.TokenMaker) {
	registry_route.Mount(api, registry_usecase.New(db, store), tokens, store)
}