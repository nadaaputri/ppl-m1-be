package integration_usecase

import (
	"context"
	"errors"

	"ppl-m1-be/internal/usecase/repository/sqlc"
)

var (
	ErrUserNotFound           = errors.New("akun tidak ditemukan")
	ErrAccountInactive        = errors.New("akun nonaktif")
	ErrAccountNotEligible     = errors.New("akun bukan akun customer atau partner")
	ErrAccountLinkedElsewhere = errors.New("akun sudah terhubung ke partner lain")
	ErrPartnerLinkedElsewhere = errors.New("partner sudah terhubung ke akun lain")
	ErrUnitUsahaRequired      = errors.New("unit usaha wajib diisi")
	ErrInvalidStatus          = errors.New("status tidak dikenal")
)

// Hanya akun pelanggan atau partner yang boleh diubah lewat integrasi M3,
// supaya akun staf (administrator, manajer) tidak tertimpa.
const (
	roleCustomer = "customer"
	rolePartner  = "partner"
)

type PartnerStatus string

const (
	PartnerActive    PartnerStatus = "active"
	PartnerSuspended PartnerStatus = "suspended"
)

type integrationStore interface {
	GetPartnerAccount(context.Context, int32) (sqlc.GetPartnerAccountRow, error)
	CountOtherPartnerAccounts(context.Context, sqlc.CountOtherPartnerAccountsParams) (int64, error)
	SetPartnerAccount(context.Context, sqlc.SetPartnerAccountParams) (sqlc.SetPartnerAccountRow, error)
}

type PartnerAccountInput struct {
	UserID      int32
	PartnerID   int32
	UnitUsahaID *int32
	Status      PartnerStatus
	IP          string
}

type PartnerAccount struct {
	UserID      int32
	Role        string
	PartnerID   *int32
	UnitUsahaID *int32
	// Changed bernilai false kalau akun sudah dalam keadaan yang diminta.
	Changed bool
}
