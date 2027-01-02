package audit_route

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/utils"
)

func testContext(query string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	res := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(res)
	c.Request = httptest.NewRequest(http.MethodGet, "/?"+query, nil)
	return c, res
}

func TestDateRangeCoversWholeDayInWIB(t *testing.T) {
	c, _ := testContext("date_from=2027-01-01&date_to=2027-01-01")
	f, ok := parseFilter(c)
	late := time.Date(2027, 1, 1, 23, 30, 0, 0, utils.WIB)
	if !ok || late.Before(*f.From) || !late.Before(*f.Before) {
		t.Fatalf("pukul 23.30 WIB harus masuk: %+v", f)
	}
}

func TestInvalidDateIsRejected(t *testing.T) {
	c, res := testContext("date_from=01-01-2027")
	if _, ok := parseFilter(c); ok || res.Code != http.StatusBadRequest {
		t.Fatalf("seharusnya 400, didapat %d", res.Code)
	}
}

func TestEmptyFilterIsIgnored(t *testing.T) {
	c, _ := testContext("q=&action=&date_to=")
	f, ok := parseFilter(c)
	if !ok || f.Search != "" || f.From != nil || f.Before != nil {
		t.Fatalf("parameter kosong harus diabaikan: %+v", f)
	}
}