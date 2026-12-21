package registry_usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

const adminConstraint = "permission_modules_admin_user_id_key"

func (u *Usecase) CreateModule(ctx context.Context, actor Actor, in ModuleInput) (Module, error) {
	if problem := CodeProblem(in.Code, "Kode modul"); problem != "" {
		return Module{}, &FieldError{"code", problem}
	}
	name, err := requiredText("name", "Nama modul", in.Name, MaxNameLength)
	if err != nil {
		return Module{}, err
	}
	appURL, err := normalizeAppURL(in.AppURL)
	if err != nil {
		return Module{}, err
	}
	if err := u.checkAdmin(ctx, in.AdminUserID, in.Code); err != nil {
		return Module{}, err
	}
	code, err := u.store.CreateRegistryModule(ctx, sqlc.CreateRegistryModuleParams{
		Code: in.Code, Name: name, AdminUserID: utils.NullInt32(in.AdminUserID),
		AppUrl:  appURL,
		ActorID: actor.UserID, IpAddress: utils.NullText(actor.IP),
	})
	if err != nil {
		return Module{}, moduleWriteError(err)
	}
	return u.module(ctx, code)
}

// UpdateModule mengganti nama, admin, dan alamat aplikasi modul; AdminUserID nil berarti
// mencabut admin, AppURL nil atau kosong berarti mengosongkan alamat aplikasi.
func (u *Usecase) UpdateModule(ctx context.Context, actor Actor, in ModuleInput) (Module, error) {
	if _, err := u.module(ctx, in.Code); err != nil {
		return Module{}, err
	}
	name, err := requiredText("name", "Nama modul", in.Name, MaxNameLength)
	if err != nil {
		return Module{}, err
	}
	appURL, err := normalizeAppURL(in.AppURL)
	if err != nil {
		return Module{}, err
	}
	if err := u.checkAdmin(ctx, in.AdminUserID, in.Code); err != nil {
		return Module{}, err
	}
	code, err := u.store.UpdateRegistryModule(ctx, sqlc.UpdateRegistryModuleParams{
		Code: in.Code, Name: name, AdminUserID: utils.NullInt32(in.AdminUserID),
		AppUrl:  appURL,
		ActorID: actor.UserID, IpAddress: utils.NullText(actor.IP),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Module{}, ErrModuleNotFound
	}
	if err != nil {
		return Module{}, moduleWriteError(err)
	}
	return u.module(ctx, code)
}

// checkAdmin: akun harus ada, aktif, bukan super admin, dan belum menjadi admin modul lain.
func (u *Usecase) checkAdmin(ctx context.Context, userID *int32, moduleCode string) error {
	if userID == nil {
		return nil
	}
	row, err := u.store.GetModuleAdminCandidate(ctx, *userID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !row.IsActive) {
		return &FieldError{"admin_user_id", "Akun tidak ditemukan atau nonaktif"}
	}
	if err != nil {
		return err
	}
	if row.IsSuperAdmin {
		return &FieldError{"admin_user_id", "Super admin tidak bisa dijadikan admin modul"}
	}
	if row.ModuleCode.Valid && row.ModuleCode.String != moduleCode {
		return &FieldError{"admin_user_id",
			fmt.Sprintf("Akun ini sudah menjadi admin modul %s", row.ModuleCode.String)}
	}
	return nil
}

// Menangani permintaan bersamaan yang lolos pemeriksaan di atas.
func moduleWriteError(err error) error {
	switch utils.ViolatedConstraint(err) {
	case "":
		return err
	case adminConstraint:
		return &FieldError{"admin_user_id", "Akun ini sudah menjadi admin modul lain"}
	default:
		return &FieldError{"code", "Kode modul sudah dipakai"}
	}
}

// module mengambil satu modul. Kode kosong tidak boleh berarti "semua modul".
func (u *Usecase) module(ctx context.Context, code string) (Module, error) {
	if code == "" {
		return Module{}, ErrModuleNotFound
	}
	rows, err := u.store.ListRegistryModules(ctx, utils.NullText(code))
	if err != nil {
		return Module{}, err
	}
	if len(rows) == 0 {
		return Module{}, ErrModuleNotFound
	}
	return toModule(rows[0]), nil
}

func toModule(row sqlc.ListRegistryModulesRow) Module {
	return Module{
		Code: row.Code, Name: row.Name,
		AdminUserID: utils.Int32Ptr(row.AdminUserID), AdminName: utils.StringPtr(row.AdminName),
		AppURL:      utils.StringPtr(row.AppUrl),
		DomainCount: row.DomainCount, PermissionCount: row.PermissionCount,
		CreatedAt: row.CreatedAt,
	}
}
