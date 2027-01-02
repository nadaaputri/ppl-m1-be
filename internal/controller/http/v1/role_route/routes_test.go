package role_route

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

type sessionStub struct{ permissions []string }

func (sessionStub) GetUserSession(context.Context, int32) (sqlc.GetUserSessionRow, error) {
	return sqlc.GetUserSessionRow{
		ID: 7, IsActive: true, RoleActive: true, DivisionActive: true,
		RoleID: sql.NullInt32{Int32: 1, Valid: true},
	}, nil
}

func (s sessionStub) GetUserPermissionCodes(context.Context, int32) ([]string, error) {
	return s.permissions, nil
}

func (sessionStub) IsTokenRevoked(context.Context, string) (bool, error) {
	return false, nil
}

func sendRequest(t *testing.T, slug, method, path string) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tokens := utils.NewTokenMaker(strings.Repeat("s", 32), "araya", time.Hour)
	raw, err := tokens.Generate(utils.Claims{UserID: 7})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	router := gin.New()
	Mount(router.Group("/"), nil, tokens, sessionStub{permissions: []string{slug}})
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res.Code
}

func TestRoleRoutesRequireTheirSlug(t *testing.T) {
	cases := []struct{ method, path, slug string }{
		{http.MethodGet, "/roles/abc", "iam.role.view"},
		{http.MethodPatch, "/roles/abc", "iam.role.edit"},
		{http.MethodPatch, "/roles/abc/status", "iam.role.deactivate"},
	}
	for _, tc := range cases {
		if got := sendRequest(t, "iam.user.view", tc.method, tc.path); got != http.StatusForbidden {
			t.Errorf("%s %s tanpa slug: %d", tc.method, tc.path, got)
		}
		if got := sendRequest(t, tc.slug, tc.method, tc.path); got != http.StatusBadRequest {
			t.Errorf("%s %s dengan slug: %d", tc.method, tc.path, got)
		}
	}
}