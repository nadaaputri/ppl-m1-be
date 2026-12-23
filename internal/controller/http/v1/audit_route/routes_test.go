package audit_route

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

type sessionStub struct {
	permissions []string
	partnerID   sql.NullInt32
	super       bool
}

func (s sessionStub) GetUserSession(context.Context, int32) (sqlc.GetUserSessionRow, error) {
	return sqlc.GetUserSessionRow{
		ID: 7, IsActive: true, RoleActive: true, DivisionActive: true,
		IsSuperAdmin: s.super, PartnerID: s.partnerID,
		RoleID: sql.NullInt32{Int32: 1, Valid: true},
	}, nil
}

func (s sessionStub) GetUserPermissionCodes(context.Context, int32) ([]string, error) {
	return s.permissions, nil
}

func (s sessionStub) IsTokenRevoked(context.Context, string) (bool, error) {
	return false, nil
}

func get(t *testing.T, stub sessionStub, path string) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tokens := utils.NewTokenMaker(strings.Repeat("s", 32), "araya", time.Hour)
	raw, err := tokens.Generate(utils.Claims{UserID: 7})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	router := gin.New()
	Mount(router.Group("/"), nil, tokens, stub)
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res.Code
}

func TestPlatformLogsNeedViewPermission(t *testing.T) {
	stub := sessionStub{permissions: []string{"iam.user.view"}}
	if code := get(t, stub, "/platform/audit-logs?page=abc"); code != http.StatusForbidden {
		t.Fatalf("tanpa iam.audit-log.view seharusnya 403, didapat %d", code)
	}
}

func TestPlatformLogsPassGuardWithViewPermission(t *testing.T) {
	stub := sessionStub{permissions: []string{"iam.audit-log.view"}}
	if code := get(t, stub, "/platform/audit-logs?page=abc"); code != http.StatusBadRequest {
		t.Fatalf("lolos guard seharusnya berhenti di validasi (400), didapat %d", code)
	}
}

func TestPartnerLogsNeedViewPermission(t *testing.T) {
	stub := sessionStub{partnerID: sql.NullInt32{Int32: 3, Valid: true}}
	if code := get(t, stub, "/audit-logs?page=abc"); code != http.StatusForbidden {
		t.Fatalf("tanpa iam.audit-log.view seharusnya 403, didapat %d", code)
	}
}

func TestPartnerLogsPassGuardWithoutPartnerRole(t *testing.T) {
	stub := sessionStub{
		permissions: []string{"iam.audit-log.view"},
		partnerID:   sql.NullInt32{Int32: 3, Valid: true},
	}
	if code := get(t, stub, "/audit-logs?page=abc"); code != http.StatusBadRequest {
		t.Fatalf("pemegang slug tidak perlu role partner, didapat %d", code)
	}
}

func TestSuperAdminPassesGuardWithoutSlug(t *testing.T) {
	if code := get(t, sessionStub{super: true}, "/platform/audit-logs?page=abc"); code != http.StatusBadRequest {
		t.Fatalf("super admin seharusnya lolos guard, didapat %d", code)
	}
}