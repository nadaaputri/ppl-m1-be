package role_usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type grantStub struct {
	roleStore
	role  sqlc.Role
	saved bool
}

func (s *grantStub) GetGlobalRoleByID(context.Context, int32) (sqlc.Role, error) {
	return s.role, nil
}

func (s *grantStub) GetRolePermissionCodes(context.Context, int32) ([]string, error) {
	return nil, nil
}

func (s *grantStub) CountPermissionsByCodes(_ context.Context, codes string) (int64, error) {
	return int64(len(strings.Split(codes, ","))), nil
}

func (s *grantStub) SetRolePermissions(context.Context, sqlc.SetRolePermissionsParams) error {
	s.saved = true
	return nil
}

func TestCanGrant(t *testing.T) {
	actor := Actor{Permissions: []string{"iam.role.view"}}
	tests := []struct {
		name  string
		actor Actor
		codes []string
		want  error
	}{
		{"dimiliki", actor, []string{"iam.role.view"}, nil},
		{"tidak dimiliki", actor, []string{"iam.user.create"}, ErrGrantNotOwned},
		{"super admin", Actor{IsSuper: true}, []string{"iam.user.create"}, nil},
		{"kosong", actor, []string{}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.actor.canGrant(tt.codes); !errors.Is(err, tt.want) {
				t.Fatalf("hasil %v, diharapkan %v", err, tt.want)
			}
		})
	}
}

func TestCanSetChecksOnlyAddedCodes(t *testing.T) {
	actor := Actor{Role: "staf", Permissions: []string{"iam.role.view"}}
	current := []string{"iam.user.view"}
	if err := actor.canSet("lain", current, []string{"iam.user.view"}); err != nil {
		t.Fatalf("slug lama tidak boleh dicek ulang: %v", err)
	}
	next := []string{"iam.user.view", "iam.user.create"}
	if err := actor.canSet("lain", current, next); !errors.Is(err, ErrGrantNotOwned) {
		t.Fatalf("seharusnya ErrGrantNotOwned, didapat %v", err)
	}
}

func TestCanSetRejectsOwnRole(t *testing.T) {
	if err := (Actor{Role: "staf"}).canSet("staf", nil, nil); !errors.Is(err, ErrOwnRole) {
		t.Fatalf("seharusnya ErrOwnRole, didapat %v", err)
	}
	super := Actor{Role: "staf", IsSuper: true}
	if err := super.canSet("staf", nil, nil); err != nil {
		t.Fatalf("super admin tidak dibatasi: %v", err)
	}
}

func TestSetRolePermissionsRejectsUnownedSlug(t *testing.T) {
	stub := &grantStub{role: sqlc.Role{ID: 2, Code: "lain"}}
	actor := Actor{Role: "staf", Permissions: []string{"iam.role.assign"}}
	err := New(stub).SetRolePermissions(context.Background(), 2, []string{"iam.user.create"}, actor)
	if !errors.Is(err, ErrGrantNotOwned) || stub.saved {
		t.Fatalf("seharusnya ditolak dan tidak tersimpan, err=%v", err)
	}
}

func TestSetRolePermissionsAllowsOwnedSlug(t *testing.T) {
	stub := &grantStub{role: sqlc.Role{ID: 2, Code: "lain"}}
	actor := Actor{Role: "staf", Permissions: []string{"iam.role.assign", "iam.user.view"}}
	err := New(stub).SetRolePermissions(context.Background(), 2, []string{"iam.user.view"}, actor)
	if err != nil || !stub.saved {
		t.Fatalf("seharusnya tersimpan, err=%v", err)
	}
}

func TestCreateRejectsUnownedSlug(t *testing.T) {
	in := CreateInput{
		Code: "baru", Name: "Baru", PermissionCodes: []string{"iam.user.create"},
		Actor: Actor{Permissions: []string{"iam.role.create"}},
	}
	if _, err := New(&grantStub{}).Create(context.Background(), in); !errors.Is(err, ErrGrantNotOwned) {
		t.Fatalf("seharusnya ErrGrantNotOwned, didapat %v", err)
	}
}