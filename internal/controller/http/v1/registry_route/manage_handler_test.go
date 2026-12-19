package registry_route

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/registry_usecase"
)

func TestParseDomainStatus(t *testing.T) {
	for value, valid := range map[string]bool{"active": true, "suspended": true, "": false, "ACTIVE": false, "deleted": false} {
		if _, ok := parseDomainStatus(value); ok != valid {
			t.Errorf("%q: valid=%v, diharapkan %v", value, ok, valid)
		}
	}
}

func TestDomainNotFoundIs404(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/x", func(c *gin.Context) {
		writeReviewError(c, registry_usecase.ErrDomainNotFound)
	})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, diharapkan 404", rec.Code)
	}
}