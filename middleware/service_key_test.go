package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequireServiceKey(t *testing.T) {
	key := strings.Repeat("k", 32)
	tests := []struct {
		name       string
		configured string
		header     string
		want       int
	}{
		{"kunci benar", key, key, http.StatusOK},
		{"kunci salah", key, strings.Repeat("x", 32), http.StatusUnauthorized},
		{"tanpa kunci", key, "", http.StatusUnauthorized},
		{"integrasi mati", "", key, http.StatusServiceUnavailable},
	}
	gin.SetMode(gin.TestMode)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/", RequireServiceKey(tt.configured), func(c *gin.Context) {
				c.Status(http.StatusOK)
			})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				req.Header.Set(ServiceKeyHeader, tt.header)
			}
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)
			if res.Code != tt.want {
				t.Fatalf("status %d, diharapkan %d", res.Code, tt.want)
			}
		})
	}
}
