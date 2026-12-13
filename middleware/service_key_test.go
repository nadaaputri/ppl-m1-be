package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func serviceRouter(key string) *gin.Engine {
	router := gin.New()
	deny := func(c *gin.Context) { c.AbortWithStatus(http.StatusForbidden) }
	router.GET("/x", ServiceKey(CallerM3, key), UnlessService(deny), func(c *gin.Context) {
		c.String(http.StatusOK, ServiceCaller(c))
	})
	return router
}

func callService(key, header string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if header != "" {
		req.Header.Set(ServiceKeyHeader, header)
	}
	res := httptest.NewRecorder()
	serviceRouter(key).ServeHTTP(res, req)
	return res
}

func TestServiceKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	key := strings.Repeat("k", 32)
	cases := []struct {
		name, key, header string
		status            int
	}{
		{"kunci benar", key, key, http.StatusOK},
		{"kunci salah", key, "salah", http.StatusUnauthorized},
		{"tanpa header lanjut ke guard berikutnya", key, "", http.StatusForbidden},
		{"kunci belum dikonfigurasi", "", "apa-saja", http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := callService(tc.key, tc.header).Code; got != tc.status {
				t.Fatalf("status seharusnya %d, didapat %d", tc.status, got)
			}
		})
	}
}

func TestServiceKeySetsCaller(t *testing.T) {
	gin.SetMode(gin.TestMode)
	key := strings.Repeat("k", 32)
	if body := callService(key, key).Body.String(); body != CallerM3 {
		t.Fatalf("caller seharusnya %q, didapat %q", CallerM3, body)
	}
}