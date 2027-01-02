package role_route

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/role_usecase"
)

func testContext(body string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	res := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(res)
	c.Request = httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(body))
	return c, res
}

func TestWriteChangeErrorUsesConflictCodes(t *testing.T) {
	cases := map[string]error{
		"ROLE_IN_USE":   &role_usecase.RoleInUseError{Count: 2},
		"ROLE_RESERVED": role_usecase.ErrRoleReserved,
	}
	for code, err := range cases {
		c, res := testContext("")
		(&Handler{}).writeChangeError(c, err)
		if res.Code != http.StatusConflict || !strings.Contains(res.Body.String(), code) {
			t.Errorf("%s: %d %s", code, res.Code, res.Body.String())
		}
	}
}

func TestBindRoleStatusRequiresValue(t *testing.T) {
	c, res := testContext(`{}`)
	if _, ok := bindRoleStatus(c); ok || res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("seharusnya 422, didapat %d", res.Code)
	}
}