package role_usecase

import (
	"context"
	"errors"
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type changeStub struct {
	roleStore
	role        sqlc.Role
	activeUsers int64
	updated     sqlc.UpdateRoleParams
	saved       bool
}

func (s *changeStub) GetGlobalRoleByID(context.Context, int32) (sqlc.Role, error) {
	return s.role, nil
}

func (s *changeStub) CountActiveRoleUsers(context.Context, int32) (int64, error) {
	return s.activeUsers, nil
}

func (s *changeStub) UpdateRole(_ context.Context, arg sqlc.UpdateRoleParams) (sqlc.UpdateRoleRow, error) {
	s.updated = arg
	return sqlc.UpdateRoleRow{ID: s.role.ID, Code: s.role.Code}, nil
}

func (s *changeStub) SetRoleStatus(_ context.Context, arg sqlc.SetRoleStatusParams) (sqlc.SetRoleStatusRow, error) {
	s.saved = true
	return sqlc.SetRoleStatusRow{ID: arg.ID, IsActive: arg.IsActive}, nil
}

func TestDeactivateRejectsReservedRole(t *testing.T) {
	stub := &changeStub{role: sqlc.Role{Code: "partner", IsActive: true}}
	_, err := New(stub).SetStatus(context.Background(), StatusInput{ID: 1})
	if !errors.Is(err, ErrRoleReserved) || stub.saved {
		t.Fatalf("seharusnya ErrRoleReserved, didapat %v", err)
	}
}

func TestDeactivateRejectsRoleInUse(t *testing.T) {
	stub := &changeStub{role: sqlc.Role{Code: "gudang", IsActive: true}, activeUsers: 3}
	_, err := New(stub).SetStatus(context.Background(), StatusInput{ID: 5})
	var inUse *RoleInUseError
	if !errors.As(err, &inUse) || inUse.Count != 3 || stub.saved {
		t.Fatalf("seharusnya RoleInUseError, didapat %v", err)
	}
}

func TestDeactivateUnusedRole(t *testing.T) {
	stub := &changeStub{role: sqlc.Role{Code: "gudang", IsActive: true}}
	role, err := New(stub).SetStatus(context.Background(), StatusInput{ID: 5})
	if err != nil || role.IsActive || !stub.saved {
		t.Fatalf("peran harus nonaktif: %+v, %v", role, err)
	}
}

func TestSameStatusIsNotSaved(t *testing.T) {
	stub := &changeStub{role: sqlc.Role{Code: "gudang"}}
	if _, err := New(stub).SetStatus(context.Background(), StatusInput{ID: 5}); err != nil || stub.saved {
		t.Fatalf("tidak boleh menyimpan ulang: %v", err)
	}
}

func TestUpdateKeepsOmittedDescription(t *testing.T) {
	stub := &changeStub{role: sqlc.Role{ID: 5, Code: "gudang"}}
	name := " Staf Gudang "
	role, err := New(stub).Update(context.Background(), UpdateInput{ID: 5, Name: &name})
	if err != nil || role.Code != "gudang" {
		t.Fatalf("kode tidak boleh berubah: %+v, %v", role, err)
	}
	if stub.updated.SetDescription || stub.updated.Name.String != "Staf Gudang" {
		t.Fatalf("parameter tidak sesuai: %+v", stub.updated)
	}
}