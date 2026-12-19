package user_usecase

import (
	"context"
	"testing"
)

func TestUpdateAccountClearDivision(t *testing.T) {
	store := &fakeStore{}
	in := UpdateAccountInput{TargetID: 5, ActorID: 1, ClearDivision: true}
	acc, err := New(store, nil).UpdateAccount(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if !store.updated.ClearDivision || store.updated.DivisionID.Valid || acc.Division != nil {
		t.Fatalf("division seharusnya dikosongkan, didapat %+v", store.updated)
	}
}

func TestUpdateAccountOmittedDivisionIsKept(t *testing.T) {
	store := &fakeStore{}
	name := "Budi Baru"
	in := UpdateAccountInput{TargetID: 5, ActorID: 1, Name: &name}
	if _, err := New(store, nil).UpdateAccount(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	if store.updated.ClearDivision || store.updated.DivisionID.Valid {
		t.Fatalf("division tidak boleh berubah, didapat %+v", store.updated)
	}
}

func TestUpdateAccountRequiresOneField(t *testing.T) {
	_, err := New(&fakeStore{}, nil).UpdateAccount(context.Background(), UpdateAccountInput{TargetID: 5})
	fieldError(t, err, "body")
}