package division_usecase

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type permStub struct {
	divisionStore
	division sqlc.Division
	current  []string
	missing  bool
	saved    *sqlc.SetDivisionPermissionsParams
}

func (s *permStub) GetDivisionByID(context.Context, int32) (sqlc.Division, error) {
	if s.missing {
		return sqlc.Division{}, sql.ErrNoRows
	}
	return s.division, nil
}

func (s *permStub) GetDivisionPermissionCodes(context.Context, int32) ([]string, error) {
	return s.current, nil
}

func (s *permStub) CountPermissionsByCodes(_ context.Context, codes string) (int64, error) {
	return int64(len(strings.Split(codes, ","))), nil
}

func (s *permStub) SetDivisionPermissions(_ context.Context, arg sqlc.SetDivisionPermissionsParams) error {
	s.saved = &arg
	return nil
}

func TestGetPermissionsDivisionNotFound(t *testing.T) {
	_, err := New(&permStub{missing: true}).GetPermissions(context.Background(), 9)
	if !errors.Is(err, ErrDivisionNotFound) {
		t.Fatalf("seharusnya ErrDivisionNotFound, didapat %v", err)
	}
}

func TestSetPermissionsRejectsUnownedSlug(t *testing.T) {
	stub := &permStub{division: sqlc.Division{ID: 3, Code: "gudang"}}
	actor := Actor{Division: "keuangan", Permissions: []string{"iam.division.assign"}}
	err := New(stub).SetPermissions(context.Background(), 3, []string{"iam.user.create"}, actor)
	if !errors.Is(err, ErrGrantNotOwned) || stub.saved != nil {
		t.Fatalf("seharusnya ditolak dan tidak tersimpan, err=%v", err)
	}
}

func TestSetPermissionsSavesOwnedSlug(t *testing.T) {
	stub := &permStub{division: sqlc.Division{ID: 3, Code: "gudang"}}
	actor := Actor{ID: 5, Permissions: []string{"iam.division.assign", "iam.user.view"}}
	if err := New(stub).SetPermissions(context.Background(), 3, []string{"iam.user.view"}, actor); err != nil {
		t.Fatal(err)
	}
	if stub.saved == nil || stub.saved.DivisionID != 3 || stub.saved.PermissionCodes != "iam.user.view" {
		t.Fatalf("parameter simpan tidak sesuai: %+v", stub.saved)
	}
}

func TestSetPermissionsRejectsOwnDivision(t *testing.T) {
	stub := &permStub{division: sqlc.Division{ID: 3, Code: "gudang"}}
	actor := Actor{Division: "gudang", Permissions: []string{"iam.user.view"}}
	err := New(stub).SetPermissions(context.Background(), 3, []string{"iam.user.view"}, actor)
	if !errors.Is(err, ErrOwnDivision) || stub.saved != nil {
		t.Fatalf("seharusnya ErrOwnDivision dan tidak tersimpan, err=%v", err)
	}
}

func TestCheckPermissionCodes(t *testing.T) {
	tests := map[string]struct {
		codes []string
		want  error
	}{
		"valid":    {[]string{"a.b.view", "a.b.edit"}, nil},
		"duplikat": {[]string{"a.b.view", "a.b.view"}, ErrDuplicatePermission},
		"kosong":   {[]string{""}, ErrInvalidPermissionCode},
		"koma":     {[]string{"a.b.view,a.b.edit"}, ErrInvalidPermissionCode},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if err := checkPermissionCodes(tt.codes); !errors.Is(err, tt.want) {
				t.Fatalf("hasil %v, diharapkan %v", err, tt.want)
			}
		})
	}
}