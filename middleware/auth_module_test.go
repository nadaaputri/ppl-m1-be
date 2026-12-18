package middleware

import (
	"database/sql"
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

func TestApplySessionClaimsSetsModule(t *testing.T) {
	claims := &utils.Claims{}
	applySessionClaims(claims, sqlc.GetUserSessionRow{
		AdminModuleCode: sql.NullString{String: "partner-management", Valid: true},
	}, nil)
	if claims.Module == nil || *claims.Module != "partner-management" {
		t.Fatalf("module tidak sesuai: %v", claims.Module)
	}
}