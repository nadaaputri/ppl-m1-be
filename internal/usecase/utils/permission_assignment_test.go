package utils

import (
	"errors"
	"testing"
)

func TestCheckPermissionCodes(t *testing.T) {
	tests := []struct {
		name  string
		codes []string
		want  error
	}{
		{"kosong", []string{}, nil},
		{"valid", []string{"iam.user.view"}, nil},
		{"izin akun", []string{"iam.permission.submit"}, ErrAccountPermission},
		{"duplikat", []string{"iam.user.view", "iam.user.view"}, ErrDuplicatePermission},
		{"koma", []string{"iam.user,view"}, ErrInvalidPermissionCode},
		{"spasi", []string{" iam.user.view"}, ErrInvalidPermissionCode},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := checkPermissionCodes(tt.codes); !errors.Is(err, tt.want) {
				t.Fatalf("hasil %v, diharapkan %v", err, tt.want)
			}
		})
	}
}
