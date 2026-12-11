package registry_usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

// CreateDomain mendaftarkan domain bisnis; langsung aktif bila lolos validasi.
func (u *Usecase) CreateDomain(ctx context.Context, actor Actor, in DomainInput) (Domain, error) {
	if err := checkOwnership(actor, in.Module); err != nil {
		return Domain{}, err
	}
	name, description, err := u.validateDomain(ctx, in)
	if err != nil {
		return Domain{}, err
	}
	code, err := u.store.CreateRegistryDomain(ctx, sqlc.CreateRegistryDomainParams{
		Code: in.Code, Name: name, Description: utils.NullText(description),
		ModuleCode: in.Module, ActorID: actor.UserID, IpAddress: utils.NullText(actor.IP),
	})
	if utils.IsUniqueViolation(err) {
		return Domain{}, &FieldError{"code", fmt.Sprintf("Domain %q sudah terdaftar", in.Code)}
	}
	if err != nil {
		return Domain{}, err
	}
	return u.domain(ctx, code)
}

// SetDomainStatus menangguhkan atau mengaktifkan domain (khusus super admin).
// Hak akses yang sudah ada di domain itu tidak berubah (kontrak Bagian 3.1).
func (u *Usecase) SetDomainStatus(ctx context.Context, actor Actor, code, status string) error {
	value := sqlc.DomainStatus(status)
	if value != sqlc.DomainStatusActive && value != sqlc.DomainStatusSuspended {
		return &FieldError{"status", "Status harus active atau suspended"}
	}
	_, err := u.store.SetRegistryDomainStatus(ctx, sqlc.SetRegistryDomainStatusParams{
		Code: code, Status: value, ActorID: actor.UserID, IpAddress: utils.NullText(actor.IP),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrDomainNotFound
	}
	return err
}

// checkOwnership: super admin boleh modul apa pun, admin modul hanya modulnya sendiri.
func checkOwnership(actor Actor, module string) error {
	if actor.IsSuperAdmin {
		return nil
	}
	if actor.Module == nil {
		return &OwnershipError{OwnModule: "-"}
	}
	if *actor.Module != module {
		return &OwnershipError{OwnModule: *actor.Module}
	}
	return nil
}

func (u *Usecase) validateDomain(ctx context.Context, in DomainInput) (string, string, error) {
	_, err := u.module(ctx, in.Module)
	if errors.Is(err, ErrModuleNotFound) {
		return "", "", &FieldError{"module", fmt.Sprintf("Modul %q belum terdaftar", in.Module)}
	}
	if err != nil {
		return "", "", err
	}
	if err := u.checkDomainCode(ctx, in.Code); err != nil {
		return "", "", err
	}
	if err := u.checkModuleHasNoDomain(ctx, in.Module); err != nil {
		return "", "", err
	}
	name, err := requiredText("name", "Nama domain", in.Name, MaxNameLength)
	if err != nil {
		return "", "", err
	}
	description := strings.TrimSpace(in.Description)
	if utf8.RuneCountInString(description) > MaxDescriptionLength {
		return "", "", &FieldError{"description",
			fmt.Sprintf("Deskripsi maksimal %d karakter", MaxDescriptionLength)}
	}
	return name, description, nil
}

func (u *Usecase) checkDomainCode(ctx context.Context, code string) error {
	if problem := DomainCodeProblem(code); problem != "" {
		return &FieldError{"code", problem}
	}
	existing, err := u.domain(ctx, code)
	if errors.Is(err, ErrDomainNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return &FieldError{"code", fmt.Sprintf("Domain %q sudah dimiliki modul %s", code, existing.Module)}
}

// Satu modul hanya boleh memiliki satu domain bisnis (keputusan tim, kontrak Bagian 3.1).
// Domain yang ditangguhkan tetap dihitung, karena masih milik modul itu.
func (u *Usecase) checkModuleHasNoDomain(ctx context.Context, module string) error {
	rows, err := u.store.ListRegistryDomains(ctx, sql.NullString{})
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row.ModuleCode == module {
			return &FieldError{"module", fmt.Sprintf(
				"Modul %s sudah punya domain %q; satu modul hanya boleh memiliki satu domain bisnis",
				module, row.Code)}
		}
	}
	return nil
}

// domain mengambil satu domain. Kode kosong tidak boleh berarti "semua domain".
func (u *Usecase) domain(ctx context.Context, code string) (Domain, error) {
	if code == "" {
		return Domain{}, ErrDomainNotFound
	}
	rows, err := u.store.ListRegistryDomains(ctx, utils.NullText(code))
	if err != nil {
		return Domain{}, err
	}
	if len(rows) == 0 {
		return Domain{}, ErrDomainNotFound
	}
	return toDomain(rows[0]), nil
}

func toDomain(row sqlc.ListRegistryDomainsRow) Domain {
	return Domain{
		Code: row.Code, Name: row.Name, Description: utils.StringPtr(row.Description),
		Module: row.ModuleCode, Status: string(row.Status),
		PermissionCount: row.PermissionCount, CreatedAt: row.CreatedAt,
	}
}
