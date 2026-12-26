package division_usecase

import (
	"errors"
	"testing"
)

func TestCanSetChecksOnlyAddedCodes(t *testing.T) {
	actor := Actor{Division: "keuangan", Permissions: []string{"iam.user.view"}}
	current := []string{"iam.audit-log.view"}
	if err := actor.canSet("gudang", current, []string{"iam.audit-log.view", "iam.user.view"}); err != nil {
		t.Fatalf("slug lama dan slug milik sendiri seharusnya boleh: %v", err)
	}
	next := []string{"iam.audit-log.view", "iam.user.create"}
	if err := actor.canSet("gudang", current, next); !errors.Is(err, ErrGrantNotOwned) {
		t.Fatalf("seharusnya ErrGrantNotOwned, didapat %v", err)
	}
}

func TestCanSetRejectsOwnDivision(t *testing.T) {
	actor := Actor{Division: "keuangan", Permissions: []string{"iam.user.view"}}
	if err := actor.canSet("keuangan", nil, []string{"iam.user.view"}); !errors.Is(err, ErrOwnDivision) {
		t.Fatalf("seharusnya ErrOwnDivision, didapat %v", err)
	}
}

func TestCanSetAllowsActorWithoutDivision(t *testing.T) {
	actor := Actor{Permissions: []string{"iam.user.view"}}
	if err := actor.canSet("keuangan", nil, []string{"iam.user.view"}); err != nil {
		t.Fatalf("pelaku tanpa divisi seharusnya boleh: %v", err)
	}
}

func TestCanSetAllowsSuperAdmin(t *testing.T) {
	actor := Actor{Division: "keuangan", IsSuper: true}
	if err := actor.canSet("keuangan", nil, []string{"iam.user.create"}); err != nil {
		t.Fatalf("super admin tidak dibatasi: %v", err)
	}
}