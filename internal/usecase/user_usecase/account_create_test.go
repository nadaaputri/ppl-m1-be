package user_usecase

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type fakeStore struct {
	userStore
	divErr        error
	targetPartner sql.NullInt32
	created       *sqlc.CreateAccountParams
	updated       *sqlc.UpdateAccountParams
}

func (f *fakeStore) GetAccountByID(context.Context, int32) (sqlc.GetAccountByIDRow, error) {
	return sqlc.GetAccountByIDRow{PartnerID: f.targetPartner}, nil
}

func (f *fakeStore) GetGlobalRoleIDByCode(context.Context, string) (int32, error) {
	return 7, nil
}

func (f *fakeStore) GetGlobalDivisionIDByCode(context.Context, string) (int32, error) {
	return 3, f.divErr
}

func (f *fakeStore) CreateAccount(_ context.Context, arg sqlc.CreateAccountParams) (sqlc.CreateAccountRow, error) {
	f.created = &arg
	return sqlc.CreateAccountRow{
		ID: 1, Name: arg.Name, Email: arg.Email, PartnerID: arg.PartnerID, IsActive: true,
	}, nil
}

func newInput() AccountInput {
	return AccountInput{
		Name: "Budi", Email: "Budi@Example.com", Password: "Rahasia123",
		Role: "administrator", CreatedBy: 1,
	}
}

func fieldError(t *testing.T, err error, field string) {
	t.Helper()
	var verr *ValidationError
	if !errors.As(err, &verr) || verr.Fields[field] == "" {
		t.Fatalf("galat validasi untuk %q diharapkan, didapat %v", field, err)
	}
}

func (f *fakeStore) UpdateAccount(_ context.Context, arg sqlc.UpdateAccountParams) (sqlc.UpdateAccountRow, error) {
	f.updated = &arg
	return sqlc.UpdateAccountRow{ID: arg.ID, Name: "Budi"}, nil
}

func TestCreateAccountDivisionIsOptional(t *testing.T) {
	store := &fakeStore{}
	acc, err := New(store, nil).CreateAccount(context.Background(), newInput())
	if err != nil {
		t.Fatal(err)
	}
	if store.created.DivisionID.Valid || acc.Division != nil {
		t.Fatalf("division seharusnya NULL, didapat %+v dan %v", store.created.DivisionID, acc.Division)
	}
}

func TestCreateAccountRejectsUnknownDivision(t *testing.T) {
	store := &fakeStore{divErr: sql.ErrNoRows}
	in := newInput()
	in.Division = "tidak-ada"
	_, err := New(store, nil).CreateAccount(context.Background(), in)
	fieldError(t, err, "division")
	if store.created != nil {
		t.Fatal("akun tidak boleh tersimpan")
	}
}

func TestCreateAccountPartnerRoleNeedsPartnerID(t *testing.T) {
	store := &fakeStore{}
	in := newInput()
	in.Role = "partner"
	_, err := New(store, nil).CreateAccount(context.Background(), in)
	fieldError(t, err, "role")
	if store.created != nil {
		t.Fatal("akun tidak boleh tersimpan")
	}
}

func TestCreateAccountPartnerRoleWithPartnerID(t *testing.T) {
	store := &fakeStore{}
	partnerID := int32(5)
	in := newInput()
	in.Role, in.PartnerID, in.CreatedBy = "partner", &partnerID, 0
	if _, err := New(store, nil).CreateAccount(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	if store.created.PartnerID.Int32 != 5 || store.created.CreatedBy.Valid {
		t.Fatalf("parameter tidak sesuai: %+v", store.created)
	}
}

func TestUpdateRoleIDPartnerNeedsTargetPartnerID(t *testing.T) {
	code := "partner"
	_, err := New(&fakeStore{}, nil).updateRoleID(context.Background(), &code, 9)
	fieldError(t, err, "role")
}

func TestUpdateRoleIDPartnerAllowedWithPartnerID(t *testing.T) {
	code := "partner"
	store := &fakeStore{targetPartner: sql.NullInt32{Int32: 5, Valid: true}}
	id, err := New(store, nil).updateRoleID(context.Background(), &code, 9)
	if err != nil || !id.Valid {
		t.Fatalf("role partner seharusnya lolos: %v", err)
	}
}

func TestToAccountParamsKeepsActorLabel(t *testing.T) {
	params := toAccountParams(AccountInput{ActorLabel: "M3 (service)"}, "hash", 2, 0)
	if !params.ActorLabel.Valid || params.ActorLabel.String != "M3 (service)" {
		t.Fatalf("actor_label tidak tersimpan: %+v", params.ActorLabel)
	}
}

func TestToAccountParamsOmitsEmptyActorLabel(t *testing.T) {
	if toAccountParams(AccountInput{CreatedBy: 1}, "hash", 2, 0).ActorLabel.Valid {
		t.Fatal("actor_label harus NULL bila tidak diisi")
	}
}