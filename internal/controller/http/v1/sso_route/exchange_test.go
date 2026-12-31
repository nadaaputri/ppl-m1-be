package sso_route

import (
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"context"

	"ppl-m1-be/internal/usecase/auth_usecase"
	"ppl-m1-be/internal/usecase/sso_usecase"
	"ppl-m1-be/internal/usecase/utils"
)

type issuerStub struct{ err error }

func (s issuerStub) IssueForEmail(context.Context, string, string) (auth_usecase.LoginResult, error) {
	return auth_usecase.LoginResult{AccessToken: "jwt-x", ExpiresIn: 28800}, s.err
}

func postExchange(t *testing.T, store *storeStub, issuer issuerStub, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tokens := utils.NewTokenMaker(strings.Repeat("s", 32), "araya", time.Hour)
	req := httptest.NewRequest(http.MethodPost, "/auth/exchange", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router := gin.New()
	Mount(router.Group("/"), sso_usecase.New(store).WithIssuer(issuer), tokens, sessionStub{})
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

const goodBody = `{"code":"abc","module":"m3"}`

func TestExchangeSuccessNeedsNoToken(t *testing.T) {
	res := postExchange(t, &storeStub{consumeEmail: "a@b.id"}, issuerStub{}, goodBody)
	body := res.Body.String()
	if res.Code != http.StatusOK || res.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("seharusnya 200 no-store, didapat %d %q", res.Code, res.Header().Get("Cache-Control"))
	}
	if !strings.Contains(body, `"access_token":"jwt-x"`) || !strings.Contains(body, `"token_type":"Bearer"`) {
		t.Fatalf("bentuk respons harus sama dengan login: %s", body)
	}
}

func TestExchangeRejectsBadBody(t *testing.T) {
	if res := postExchange(t, &storeStub{}, issuerStub{}, `{bukan json`); res.Code != http.StatusBadRequest {
		t.Fatalf("body rusak seharusnya 400, didapat %d", res.Code)
	}
	if res := postExchange(t, &storeStub{}, issuerStub{}, `{"module":"m3"}`); res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("code kosong seharusnya 422, didapat %d", res.Code)
	}
}

func TestExchangeUnknownAndInactiveShareOneResponse(t *testing.T) {
	unknown := postExchange(t, &storeStub{consumeErr: sql.ErrNoRows}, issuerStub{}, goodBody)
	inactive := postExchange(t, &storeStub{consumeEmail: "a@b.id"}, issuerStub{err: auth_usecase.ErrInvalidCredentials}, goodBody)
	if unknown.Code != http.StatusUnauthorized || !strings.Contains(unknown.Body.String(), "INVALID_HANDOFF_CODE") {
		t.Fatalf("seharusnya 401 INVALID_HANDOFF_CODE, didapat %d %s", unknown.Code, unknown.Body.String())
	}
	if inactive.Code != unknown.Code || inactive.Body.String() != unknown.Body.String() {
		t.Fatal("kode salah dan akun nonaktif harus tidak dapat dibedakan")
	}
}

func TestExchangeStoreErrorIs500(t *testing.T) {
	res := postExchange(t, &storeStub{consumeErr: errors.New("db mati")}, issuerStub{}, goodBody)
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("error store seharusnya 500, didapat %d", res.Code)
	}
}