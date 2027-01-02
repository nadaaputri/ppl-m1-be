package user_route

import (
	"reflect"
	"testing"

	"ppl-m1-be/internal/usecase/user_usecase"
)

func TestSuperAdminFlagIsReadOnly(t *testing.T) {
	if !toUserResponse(user_usecase.Account{IsSuperAdmin: true}).IsSuperAdmin {
		t.Fatal("respons harus memuat is_super_admin")
	}
	for _, req := range []any{createUserRequest{}, updateUserRequest{}} {
		if _, found := reflect.TypeOf(req).FieldByName("IsSuperAdmin"); found {
			t.Fatalf("%T tidak boleh menerima is_super_admin", req)
		}
	}
}