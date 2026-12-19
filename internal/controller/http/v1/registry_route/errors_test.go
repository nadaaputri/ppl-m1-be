package registry_route

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"ppl-m1-be/internal/usecase/registry_usecase"
)

func TestWriteDeleteError(t *testing.T) {
	cases := map[string]struct {
		err    error
		status int
	}{
		"bukan pemilik": {registry_usecase.ErrNotOwner, http.StatusForbidden},
		"masih dipakai": {&registry_usecase.InUseError{Count: 2}, http.StatusConflict},
		"tak terduga":   {errors.New("db mati"), http.StatusInternalServerError},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			writeDeleteError(c, tc.err)
			if rec.Code != tc.status {
				t.Fatalf("status %d, diharapkan %d", rec.Code, tc.status)
			}
		})
	}
}