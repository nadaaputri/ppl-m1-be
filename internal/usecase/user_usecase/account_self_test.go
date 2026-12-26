package user_usecase

import (
	"context"
	"errors"
	"testing"
)

func updateAs(in UpdateAccountInput) error {
	_, err := New(&fakeStore{}, nil).UpdateAccount(context.Background(), in)
	return err
}

func TestUpdateAccountRejectsOwnRoleChange(t *testing.T) {
	role := "manajer"
	err := updateAs(UpdateAccountInput{ActorID: 5, TargetID: 5, Role: &role})
	if !errors.Is(err, ErrOwnAccess) {
		t.Fatalf("seharusnya ErrOwnAccess, didapat %v", err)
	}
}

func TestUpdateAccountRejectsOwnDivisionChange(t *testing.T) {
	division := "keuangan"
	err := updateAs(UpdateAccountInput{ActorID: 5, TargetID: 5, Division: &division})
	if !errors.Is(err, ErrOwnAccess) {
		t.Fatalf("seharusnya ErrOwnAccess, didapat %v", err)
	}
	err = updateAs(UpdateAccountInput{ActorID: 5, TargetID: 5, ClearDivision: true})
	if !errors.Is(err, ErrOwnAccess) {
		t.Fatalf("mengosongkan divisi sendiri seharusnya ditolak, didapat %v", err)
	}
}

func TestUpdateAccountAllowsOwnNameChange(t *testing.T) {
	name := "Nama Baru"
	if err := updateAs(UpdateAccountInput{ActorID: 5, TargetID: 5, Name: &name}); err != nil {
		t.Fatalf("ganti nama sendiri seharusnya boleh: %v", err)
	}
}

func TestUpdateAccountAllowsOtherAccountChange(t *testing.T) {
	if err := updateAs(UpdateAccountInput{ActorID: 5, TargetID: 6, ClearDivision: true}); err != nil {
		t.Fatalf("mengubah akun lain seharusnya boleh: %v", err)
	}
}

func TestUpdateAccountAllowsSuperAdminOwnChange(t *testing.T) {
	in := UpdateAccountInput{ActorID: 5, TargetID: 5, ActorIsSuper: true, ClearDivision: true}
	if err := updateAs(in); err != nil {
		t.Fatalf("super admin tidak dibatasi: %v", err)
	}
}