package integration_usecase

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

type accountStub struct {
	account    sqlc.GetPartnerAccountRow
	accountErr error
	others     int64
	saved      *sqlc.SetPartnerAccountParams
}

func (s *accountStub) GetPartnerAccount(context.Context, int32) (sqlc.GetPartnerAccountRow, error) {
	return s.account, s.accountErr
}

func (s *accountStub) CountOtherPartnerAccounts(context.Context, sqlc.CountOtherPartnerAccountsParams) (int64, error) {
	return s.others, nil
}

func (s *accountStub) SetPartnerAccount(_ context.Context, arg sqlc.SetPartnerAccountParams) (sqlc.SetPartnerAccountRow, error) {
	s.saved = &arg
	return sqlc.SetPartnerAccountRow{
		ID: arg.UserID, RoleCode: arg.RoleCode,
		PartnerID: arg.PartnerID, UnitUsahaID: arg.UnitUsahaID,
	}, nil
}

func account(role string, partnerID, unitID int32) sqlc.GetPartnerAccountRow {
	return sqlc.GetPartnerAccountRow{
		ID: 7, IsActive: true,
		RoleCode:    sql.NullString{String: role, Valid: role != ""},
		PartnerID:   sql.NullInt32{Int32: partnerID, Valid: partnerID > 0},
		UnitUsahaID: sql.NullInt32{Int32: unitID, Valid: unitID > 0},
	}
}

func TestSetPartnerAccount(t *testing.T) {
	unit := int32(3)
	otherUnit := int32(4)
	active := PartnerAccountInput{UserID: 7, PartnerID: 15, UnitUsahaID: &unit, Status: PartnerActive}
	suspend := PartnerAccountInput{UserID: 7, PartnerID: 15, Status: PartnerSuspended}
	moveUnit := active
	moveUnit.UnitUsahaID = &otherUnit
	noUnit := active
	noUnit.UnitUsahaID = nil
	inactive := account("customer", 0, 0)
	inactive.IsActive = false
	superAdmin := account("administrator", 0, 0)
	superAdmin.IsSuperAdmin = true

	tests := []struct {
		name     string
		stub     accountStub
		in       PartnerAccountInput
		want     error
		wantRole string // peran yang disimpan; "" berarti tidak ada yang disimpan
	}{
		{"customer disetujui", accountStub{account: account("customer", 0, 0)}, active, nil, "partner"},
		{"sudah partner, dipanggil ulang", accountStub{account: account("partner", 15, 3)}, active, nil, ""},
		{"partner pindah unit usaha", accountStub{account: account("partner", 15, 3)}, moveUnit, nil, "partner"},
		{"partner ditangguhkan", accountStub{account: account("partner", 15, 3)}, suspend, nil, "customer"},
		{"sudah ditangguhkan, dipanggil ulang", accountStub{account: account("customer", 0, 0)}, suspend, nil, ""},
		{"tanpa unit usaha", accountStub{account: account("customer", 0, 0)}, noUnit, ErrUnitUsahaRequired, ""},
		{"status tidak dikenal", accountStub{}, PartnerAccountInput{Status: "hapus"}, ErrInvalidStatus, ""},
		{"akun tidak ada", accountStub{accountErr: sql.ErrNoRows}, active, ErrUserNotFound, ""},
		{"akun nonaktif", accountStub{account: inactive}, active, ErrAccountInactive, ""},
		{"akun staf", accountStub{account: account("manajer", 0, 0)}, active, ErrAccountNotEligible, ""},
		{"super admin", accountStub{account: superAdmin}, active, ErrAccountNotEligible, ""},
		{"akun milik partner lain", accountStub{account: account("partner", 99, 3)}, active, ErrAccountLinkedElsewhere, ""},
		{"partner sudah punya akun lain", accountStub{account: account("customer", 0, 0), others: 1}, active, ErrPartnerLinkedElsewhere, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := tt.stub
			got, err := New(&stub).SetPartnerAccount(context.Background(), tt.in)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error %v, diharapkan %v", err, tt.want)
			}
			if tt.wantRole == "" {
				if stub.saved != nil {
					t.Fatalf("seharusnya tidak menyimpan, tapi menyimpan %+v", *stub.saved)
				}
				return
			}
			if stub.saved == nil || stub.saved.RoleCode != tt.wantRole || !got.Changed {
				t.Fatalf("simpan %+v, hasil %+v, diharapkan peran %s", stub.saved, got, tt.wantRole)
			}
			if tt.wantRole == "customer" && (stub.saved.PartnerID.Valid || stub.saved.UnitUsahaID.Valid) {
				t.Fatalf("penangguhan harus melepas partner dan unit usaha: %+v", *stub.saved)
			}
		})
	}
}
