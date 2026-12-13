package user_route

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/middleware"
)

func serviceCreateRouter(key string) *gin.Engine {
	router := gin.New()
	router.POST("/users", middleware.ServiceKey(middleware.CallerM3, key), func(c *gin.Context) {
		if in, ok := createInput(c, createUserRequest{Role: c.Query("role")}); ok {
			c.String(http.StatusOK, in.ActorLabel)
		}
	})
	return router
}

func postWithServiceKey(key, role string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/users?role="+role, nil)
	req.Header.Set(middleware.ServiceKeyHeader, key)
	res := httptest.NewRecorder()
	serviceCreateRouter(key).ServeHTTP(res, req)
	return res
}

func TestServiceKeyMayCreatePartnerOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	key := strings.Repeat("k", 32)
	if got := postWithServiceKey(key, "partner").Code; got != http.StatusOK {
		t.Fatalf("role partner seharusnya lolos, status %d", got)
	}
	if got := postWithServiceKey(key, "administrator").Code; got != http.StatusForbidden {
		t.Fatalf("role lain seharusnya 403, status %d", got)
	}
}

func TestServiceCallSetsActorLabel(t *testing.T) {
	gin.SetMode(gin.TestMode)
	key := strings.Repeat("k", 32)
	if body := postWithServiceKey(key, "partner").Body.String(); body != serviceActorLabel {
		t.Fatalf("label seharusnya %q, didapat %q", serviceActorLabel, body)
	}
}