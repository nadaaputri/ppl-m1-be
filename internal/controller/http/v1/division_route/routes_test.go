package division_route

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/division_usecase"
	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

type sessionStub struct{ permissions []string }

func (s sessionStub) GetUserSession(context.Context, int32) (sqlc.GetUserSessionRow, error) {
	return sqlc.GetUserSessionRow{
		ID: 7, IsActive: true, RoleActive: true, DivisionActive: true,
		RoleID: sql.NullInt32{Int32: 1, Valid: true},
	}, nil
}

func (s sessionStub) GetUserPermissionCodes(context.Context, int32) ([]string, error) {
	return s.permissions, nil
}

func (s sessionStub) IsTokenRevoked(context.Context, string) (bool, error) {
	return false, nil
}

func serve(t *testing.T, permissions []string, req *http.Request) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tokens := utils.NewTokenMaker(strings.Repeat("s", 32), "araya", time.Hour)
	raw, err := tokens.Generate(utils.Claims{UserID: 7})
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+raw)
	router := gin.New()
	Mount(router.Group("/"), division_usecase.New(nil), tokens, sessionStub{permissions})
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res.Code
}

func TestListDivisionsNeedsViewPermission(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/divisions?page=abc", nil)
	if code := serve(t, []string{"iam.division.create"}, req); code != http.StatusForbidden {
		t.Fatalf("tanpa iam.division.view seharusnya 403, didapat %d", code)
	}
}

func TestListDivisionsPassesGuardWithViewPermission(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/divisions?page=abc", nil)
	if code := serve(t, []string{"iam.division.view"}, req); code != http.StatusBadRequest {
		t.Fatalf("lolos guard seharusnya berhenti di validasi (400), didapat %d", code)
	}
}

func TestCreateDivisionNeedsCreatePermission(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/divisions", strings.NewReader("{}"))
	if code := serve(t, []string{"iam.division.view"}, req); code != http.StatusForbidden {
		t.Fatalf("tanpa iam.division.create seharusnya 403, didapat %d", code)
	}
}

func TestCreateDivisionPassesGuardWithCreatePermission(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/divisions", strings.NewReader("{}"))
	code := serve(t, []string{"iam.division.create"}, req)
	if code == http.StatusForbidden || code == http.StatusUnauthorized {
		t.Fatalf("seharusnya lolos guard, didapat %d", code)
	}
}

func TestGetDivisionPermissionsNeedsViewPermission(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/divisions/abc/permissions", nil)
	if code := serve(t, []string{"iam.division.assign"}, req); code != http.StatusForbidden {
		t.Fatalf("tanpa iam.division.view seharusnya 403, didapat %d", code)
	}
}

func TestSetDivisionPermissionsNeedsAssignPermission(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, "/divisions/abc/permissions", strings.NewReader("{}"))
	if code := serve(t, []string{"iam.division.view"}, req); code != http.StatusForbidden {
		t.Fatalf("tanpa iam.division.assign seharusnya 403, didapat %d", code)
	}
}

func TestSetDivisionPermissionsPassesGuardWithAssignPermission(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, "/divisions/abc/permissions", strings.NewReader("{}"))
	code := serve(t, []string{"iam.division.assign"}, req)
	if code == http.StatusForbidden || code == http.StatusUnauthorized {
		t.Fatalf("seharusnya lolos guard, didapat %d", code)
	}
}