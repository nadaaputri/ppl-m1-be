package role_usecase

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestGetReturnsRole(t *testing.T) {
	role, err := New(&permissionLookupStub{}).Get(context.Background(), 101)
	if err != nil || role.ID != 101 {
		t.Fatalf("peran tidak sesuai: %+v, %v", role, err)
	}
}

func TestGetRejectsMissingRole(t *testing.T) {
	uc := New(&permissionLookupStub{roleErr: sql.ErrNoRows})
	if _, err := uc.Get(context.Background(), 7); !errors.Is(err, ErrRoleNotFound) {
		t.Fatalf("seharusnya ErrRoleNotFound, didapat %v", err)
	}
}