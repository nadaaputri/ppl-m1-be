package division_usecase

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

type permissionStub struct {
	divisionStore
	divisionErr error
	approved    int64
	registered  int64
	saved       *sqlc.SetDivisionPermissionsParams
}

func (s *permissionStub) GetDivisionByID(_ context.Context, id int32) (sqlc.Division, error) {
	return sqlc.Division{ID: id}, s.divisionErr
}

func (s *permissionStub) GetDivisionPermissionCodes(context.Context, int32) ([]string, error) {
	return nil, nil
}

func (s *permissionStub) CountPermissionsByCodes(context.Context, string) (int64, error) {
	return s.approved, nil
}

func (s *permissionStub) CountRegisteredPermissionsByCodes(context.Context, string) (int64, error) {
	return s.registered, nil
}

func (s *permissionStub) SetDivisionPermissions(_ context.Context, arg sqlc.SetDivisionPermissionsParams) error {
	s.saved = &arg
	return nil
}

func TestSetPermissions(t *testing.T) {
	cases := []struct {
		name  string
		stub  permissionStub
		codes []string
		want  error
	}{
		{"berhasil", permissionStub{approved: 1}, []string{"iam.user.view"}, nil},
		{"kosongkan", permissionStub{}, []string{}, nil},
		{"divisi tidak ada", permissionStub{divisionErr: sql.ErrNoRows}, []string{}, ErrDivisionNotFound},
		{"kode tidak terdaftar", permissionStub{}, []string{"iam.user.view"}, utils.ErrPermissionNotFound},
		{"belum disetujui", permissionStub{registered: 1}, []string{"iam.user.view"}, utils.ErrPermissionNotApproved},
		{"izin akun", permissionStub{}, []string{"iam.permission.manage"}, utils.ErrAccountPermission},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := tc.stub
			err := New(&stub).SetPermissions(context.Background(),
				SetPermissionsInput{DivisionID: 3, Codes: tc.codes, ActorID: 1})
			if !errors.Is(err, tc.want) {
				t.Fatalf("hasil %v, diharapkan %v", err, tc.want)
			}
			if saved := stub.saved != nil; saved != (tc.want == nil) {
				t.Fatalf("tersimpan = %v", saved)
			}
		})
	}
}
