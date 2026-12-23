package user_route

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
	"ppl-m1-be/internal/usecase/user_usecase"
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
	tokens := utils.NewTokenMaker(strings.Repeat("s", 32), "araya", time.Hour)
	raw, err := tokens.Generate(utils.Claims{UserID: 7})
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+raw)
	router := gin.New()
	Mount(router.Group("/"), user_usecase.New(nil, nil), tokens, sessionStub{permissions}, "kunci-m3")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res.Code
}

func TestListUsersNeedsViewPermission(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/users?page=abc", nil)
	if code := serve(t, []string{"iam.role.view"}, req); code != http.StatusForbidden {
		t.Fatalf("tanpa iam.user.view seharusnya 403, didapat %d", code)
	}
}

func TestListUsersPassesGuardWithViewPermission(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/users?page=abc", nil)
	if code := serve(t, []string{"iam.user.view"}, req); code != http.StatusBadRequest {
		t.Fatalf("lolos guard seharusnya berhenti di validasi (400), didapat %d", code)
	}
}

func TestStatusNeedsDeactivatePermission(t *testing.T) {
	req := httptest.NewRequest(http.MethodPatch, "/users/9/status", strings.NewReader("{}"))
	if code := serve(t, []string{"iam.user.edit"}, req); code != http.StatusForbidden {
		t.Fatalf("tanpa iam.user.deactivate seharusnya 403, didapat %d", code)
	}
}

func TestCreateUserNeedsCreatePermission(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader("{}"))
	if code := serve(t, []string{"iam.user.view"}, req); code != http.StatusForbidden {
		t.Fatalf("tanpa iam.user.create seharusnya 403, didapat %d", code)
	}
}