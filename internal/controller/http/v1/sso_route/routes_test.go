package sso_route

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/sso_usecase"
	"ppl-m1-be/internal/usecase/utils"
)

type sessionStub struct{}

type storeStub struct {
	rows      []sqlc.ListAccessibleModulesRow
	err       error
	gotUser   int32
	created   []sqlc.CreateHandoffCodeParams
	createErr error
	consumeEmail string
	consumeErr   error
	consumed     []sqlc.ConsumeHandoffCodeParams
}

func (sessionStub) GetUserSession(context.Context, int32) (sqlc.GetUserSessionRow, error) {
	return sqlc.GetUserSessionRow{
		ID: 7, IsActive: true, RoleActive: true, DivisionActive: true,
		RoleID: sql.NullInt32{Int32: 1, Valid: true},
	}, nil
}

func (sessionStub) GetUserPermissionCodes(context.Context, int32) ([]string, error) {
	return nil, nil
}

func (sessionStub) IsTokenRevoked(context.Context, string) (bool, error) {
	return false, nil
}

func (s *storeStub) CreateHandoffCode(_ context.Context, p sqlc.CreateHandoffCodeParams) error {
	s.created = append(s.created, p)
	return s.createErr
}

func (s *storeStub) ListAccessibleModules(_ context.Context, id int32) ([]sqlc.ListAccessibleModulesRow, error) {
	s.gotUser = id
	return s.rows, s.err
}

func call(t *testing.T, store *storeStub, withToken bool) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tokens := utils.NewTokenMaker(strings.Repeat("s", 32), "araya", time.Hour)
	req := httptest.NewRequest(http.MethodGet, "/me/modules", nil)
	if withToken {
		raw, err := tokens.Generate(utils.Claims{UserID: 7})
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+raw)
	}
	router := gin.New()
	Mount(router.Group("/"), sso_usecase.New(store), tokens, sessionStub{})
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func (s *storeStub) ConsumeHandoffCode(_ context.Context, p sqlc.ConsumeHandoffCodeParams) (string, error) {
	s.consumed = append(s.consumed, p)
	return s.consumeEmail, s.consumeErr
}

func TestMyModulesNeedsToken(t *testing.T) {
	if res := call(t, &storeStub{}, false); res.Code != http.StatusUnauthorized {
		t.Fatalf("tanpa token seharusnya 401, didapat %d", res.Code)
	}
}

func TestMyModulesEmptyListIsArray(t *testing.T) {
	res := call(t, &storeStub{}, true)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"data":[]`) {
		t.Fatalf("harus 200 dengan data [], didapat %d %s", res.Code, res.Body.String())
	}
}

func TestMyModulesReturnsRowsForCaller(t *testing.T) {
	store := &storeStub{rows: []sqlc.ListAccessibleModulesRow{{Code: "m3", Name: "Partner", AppUrl: "https://m3.araya.id"}}}
	res := call(t, store, true)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"app_url":"https://m3.araya.id"`) {
		t.Fatalf("respons tidak sesuai: %d %s", res.Code, res.Body.String())
	}
	if store.gotUser != 7 {
		t.Fatalf("query harus memakai user_id token (7), didapat %d", store.gotUser)
	}
}

func TestMyModulesStoreErrorIs500(t *testing.T) {
	if res := call(t, &storeStub{err: errors.New("db mati")}, true); res.Code != http.StatusInternalServerError {
		t.Fatalf("error store seharusnya 500, didapat %d", res.Code)
	}
}