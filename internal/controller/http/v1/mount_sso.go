package v1

import (
	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/controller/http/v1/sso_route"
	"ppl-m1-be/internal/usecase/audit_usecase"
	"ppl-m1-be/internal/usecase/auth_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/sso_usecase"
	"ppl-m1-be/internal/usecase/utils"
)

func mountSSO(
	api *gin.RouterGroup,
	store *sqlc.Queries,
	tokens *utils.TokenMaker,
	auth *auth_usecase.Usecase,
	audit audit_usecase.Logger,
) {
	uc := sso_usecase.New(store, auth, audit)
	sso_route.Mount(api, uc, tokens, store)
}
