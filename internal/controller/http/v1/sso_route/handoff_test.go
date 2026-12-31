package sso_route

import (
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

func post(t *testing.T, store *storeStub, body string, withToken bool) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tokens := utils.NewTokenMaker(strings.Repeat("s", 32), "araya", time.Hour)
	req := httptest.NewRequest(http.MethodPost, "/auth/handoff", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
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

func allowedStore() *storeStub {
	return &storeStub{rows: []sqlc.ListAccessibleModulesRow{{Code: "m3", Name: "Partner", AppUrl: "https://m3.araya.id"}}}
}

func TestHandoffNeedsToken(t *testing.T) {
	if res := post(t, allowedStore(), `{"module":"m3"}`, false); res.Code != http.StatusUnauthorized {
		t.Fatalf("tanpa token seharusnya 401, didapat %d", res.Code)
	}
}

func TestHandoffRejectsBadBody(t *testing.T) {
	if res := post(t, allowedStore(), `{bukan json`, true); res.Code != http.StatusBadRequest {
		t.Fatalf("body rusak seharusnya 400, didapat %d", res.Code)
	}
	if res := post(t, allowedStore(), `{"module":""}`, true); res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("module kosong seharusnya 422, didapat %d", res.Code)
	}
}

func TestHandoffForbiddenModule(t *testing.T) {
	res := post(t, allowedStore(), `{"module":"m4"}`, true)
	if res.Code != http.StatusForbidden || !strings.Contains(res.Body.String(), "MODULE_NOT_ALLOWED") {
		t.Fatalf("seharusnya 403 MODULE_NOT_ALLOWED, didapat %d %s", res.Code, res.Body.String())
	}
}

func TestHandoffSuccessIsNoStore(t *testing.T) {
	store := allowedStore()
	res := post(t, store, `{"module":"m3"}`, true)
	body := res.Body.String()
	if res.Code != http.StatusCreated || res.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("seharusnya 201 no-store, didapat %d %q", res.Code, res.Header().Get("Cache-Control"))
	}
	if !strings.Contains(body, `"expires_in":60`) || !strings.Contains(body, "https://m3.araya.id/sso/callback?code=") {
		t.Fatalf("isi respons tidak sesuai: %s", body)
	}
	if len(store.created) != 1 || store.created[0].UserID != 7 {
		t.Fatalf("kode harus tersimpan untuk user token: %+v", store.created)
	}
}

func TestHandoffStoreErrorIs500(t *testing.T) {
	store := allowedStore()
	store.createErr = http.ErrAbortHandler
	if res := post(t, store, `{"module":"m3"}`, true); res.Code != http.StatusInternalServerError {
		t.Fatalf("error simpan seharusnya 500, didapat %d", res.Code)
	}
}