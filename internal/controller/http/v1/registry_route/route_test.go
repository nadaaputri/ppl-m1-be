package registry_route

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
	super       bool
}

func (s sessionStub) GetUserSession(context.Context, int32) (sqlc.GetUserSessionRow, error) {
	return sqlc.GetUserSessionRow{
		ID: 7, IsActive: true, RoleActive: true, DivisionActive: true,
		IsSuperAdmin: s.super, RoleID: sql.NullInt32{Int32: 1, Valid: true},
	}, nil
}

func (s sessionStub) GetUserPermissionCodes(context.Context, int32) ([]string, error) {
	return s.permissions, nil
}

func (s sessionStub) IsTokenRevoked(context.Context, string) (bool, error) {
	return false, nil
}

func call(t *testing.T, stub sessionStub, method, path string) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tokens := utils.NewTokenMaker(strings.Repeat("s", 32), "araya", time.Hour)
	raw, err := tokens.Generate(utils.Claims{UserID: 7})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, "/permission-registry"+path, strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer "+raw)
	router := gin.New()
	Mount(router.Group("/"), nil, tokens, stub)
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res.Code
}

func TestManageRoutesRejectSubmitOnly(t *testing.T) {
	stub := sessionStub{permissions: []string{"iam.permission.submit"}}
	routes := []struct{ method, path string }{
		{http.MethodPost, "/modules"},
		{http.MethodPatch, "/modules/logistik"},
		{http.MethodPost, "/permissions/a.b.view/approve"},
		{http.MethodPost, "/permissions/a.b.view/reject"},
		{http.MethodPost, "/actions/dispatch/approve"},
		{http.MethodPost, "/actions/dispatch/reject"},
		{http.MethodPatch, "/domains/logistics/status"},
	}
	for _, r := range routes {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			if code := call(t, stub, r.method, r.path); code != http.StatusForbidden {
				t.Fatalf("tanpa iam.permission.manage seharusnya 403, didapat %d", code)
			}
		})
	}
}

func TestManageRoutesNeedSubmitToo(t *testing.T) {
	stub := sessionStub{permissions: []string{"iam.permission.manage"}}
	if code := call(t, stub, http.MethodPatch, "/domains/logistics/status"); code != http.StatusForbidden {
		t.Fatalf("manage tanpa submit seharusnya 403, didapat %d", code)
	}
}

func TestManageRoutesPassGuardWithBothPermissions(t *testing.T) {
	stub := sessionStub{permissions: []string{"iam.permission.submit", "iam.permission.manage"}}
	code := call(t, stub, http.MethodPatch, "/domains/logistics/status")
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("lolos guard seharusnya berhenti di validasi (422), didapat %d", code)
	}
}

func TestSuperAdminPassesManageGuard(t *testing.T) {
	code := call(t, sessionStub{super: true}, http.MethodPatch, "/domains/logistics/status")
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("super admin seharusnya lolos guard, didapat %d", code)
	}
}