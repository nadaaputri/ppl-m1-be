package integration_usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

// SetPartnerAccount dipanggil M3 saat pendaftaran partner disetujui (active),
// ditangguhkan (suspended), atau diaktifkan kembali (active).
// Aman dipanggil berulang: kalau akun sudah sesuai, tidak ada yang diubah.
func (u *Usecase) SetPartnerAccount(ctx context.Context, in PartnerAccountInput) (PartnerAccount, error) {
	if err := validateInput(in); err != nil {
		return PartnerAccount{}, err
	}
	acc, err := u.loadAccount(ctx, in)
	if err != nil {
		return PartnerAccount{}, err
	}
	if in.Status == PartnerActive {
		return u.activate(ctx, in, acc)
	}
	return u.suspend(ctx, in, acc)
}

func validateInput(in PartnerAccountInput) error {
	if in.Status != PartnerActive && in.Status != PartnerSuspended {
		return ErrInvalidStatus
	}
	if in.Status == PartnerActive && (in.UnitUsahaID == nil || *in.UnitUsahaID < 1) {
		return ErrUnitUsahaRequired
	}
	return nil
}

func (u *Usecase) loadAccount(ctx context.Context, in PartnerAccountInput) (sqlc.GetPartnerAccountRow, error) {
	acc, err := u.store.GetPartnerAccount(ctx, in.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		return acc, ErrUserNotFound
	}
	if err != nil {
		return acc, err
	}
	role := acc.RoleCode.String
	if acc.IsSuperAdmin || (role != roleCustomer && role != rolePartner) {
		return acc, ErrAccountNotEligible
	}
	if !acc.IsActive {
		return acc, ErrAccountInactive
	}
	if acc.PartnerID.Valid && acc.PartnerID.Int32 != in.PartnerID {
		return acc, ErrAccountLinkedElsewhere
	}
	return acc, nil
}

func (u *Usecase) activate(ctx context.Context, in PartnerAccountInput, acc sqlc.GetPartnerAccountRow) (PartnerAccount, error) {
	if acc.RoleCode.String == rolePartner && acc.PartnerID.Valid &&
		acc.UnitUsahaID.Valid && acc.UnitUsahaID.Int32 == *in.UnitUsahaID {
		return unchanged(acc), nil
	}
	others, err := u.store.CountOtherPartnerAccounts(ctx, sqlc.CountOtherPartnerAccountsParams{
		PartnerID: in.PartnerID, UserID: in.UserID,
	})
	if err != nil {
		return PartnerAccount{}, err
	}
	if others > 0 {
		return PartnerAccount{}, ErrPartnerLinkedElsewhere
	}
	return u.save(ctx, sqlc.SetPartnerAccountParams{
		UserID: in.UserID, RoleCode: rolePartner,
		PartnerID:   sql.NullInt32{Int32: in.PartnerID, Valid: true},
		UnitUsahaID: sql.NullInt32{Int32: *in.UnitUsahaID, Valid: true},
		Action:      "PARTNER_ACCOUNT_ACTIVATED",
		IpAddress:   utils.NullText(in.IP),
	})
}

// Ditangguhkan: akun kembali menjadi customer dan lepas dari partner, tapi tetap
// bisa login supaya partner masih bisa membaca alasan penangguhan di M3.
func (u *Usecase) suspend(ctx context.Context, in PartnerAccountInput, acc sqlc.GetPartnerAccountRow) (PartnerAccount, error) {
	if acc.RoleCode.String == roleCustomer && !acc.PartnerID.Valid {
		return unchanged(acc), nil
	}
	return u.save(ctx, sqlc.SetPartnerAccountParams{
		UserID: in.UserID, RoleCode: roleCustomer,
		Action:    "PARTNER_ACCOUNT_SUSPENDED",
		IpAddress: utils.NullText(in.IP),
	})
}

func (u *Usecase) save(ctx context.Context, params sqlc.SetPartnerAccountParams) (PartnerAccount, error) {
	row, err := u.store.SetPartnerAccount(ctx, params)
	if errors.Is(err, sql.ErrNoRows) {
		// Akun sudah diperiksa, jadi baris kosong berarti peran bawaan belum di-seed.
		return PartnerAccount{}, fmt.Errorf("peran %q belum ada, jalankan seed", params.RoleCode)
	}
	if err != nil {
		return PartnerAccount{}, err
	}
	return PartnerAccount{
		UserID: row.ID, Role: row.RoleCode,
		PartnerID:   utils.Int32Ptr(row.PartnerID),
		UnitUsahaID: utils.Int32Ptr(row.UnitUsahaID),
		Changed:     true,
	}, nil
}

func unchanged(acc sqlc.GetPartnerAccountRow) PartnerAccount {
	return PartnerAccount{
		UserID: acc.ID, Role: acc.RoleCode.String,
		PartnerID:   utils.Int32Ptr(acc.PartnerID),
		UnitUsahaID: utils.Int32Ptr(acc.UnitUsahaID),
	}
}
