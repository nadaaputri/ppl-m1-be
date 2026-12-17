package auth_route

import (
	"testing"

	"ppl-m1-be/internal/usecase/utils"
)

func TestToMeResponsePermissionsNeverNull(t *testing.T) {
	got := toMeResponse(&utils.Claims{})
	if got.Permissions == nil {
		t.Fatal("permissions harus array kosong, bukan null")
	}
}