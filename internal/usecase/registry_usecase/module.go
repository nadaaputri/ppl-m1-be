package registry_usecase

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"ppl-m1-be/internal/usecase/repository/sqlc"
	"ppl-m1-be/internal/usecase/utils"
)

func (u *Usecase) CreateModule(ctx context.Context, in ModuleInput) (sqlc.ListModulesRow, error) {
	if err := errors.Join(codeError(in.Code), nameError(in.Name)); err != nil {
		return sqlc.ListModulesRow{}, err
	}
	err := u.inTx(ctx, func(q *sqlc.Queries) error { return insertModule(ctx, q, in) })
	if utils.IsUniqueViolation(err) {
		err = &FieldError{"code", "Kode modul sudah dipakai"}
	}
	if err != nil {
		return sqlc.ListModulesRow{}, err
	}
	return u.findModule(ctx, in.Code)
}

func insertModule(ctx context.Context, q *sqlc.Queries, in ModuleInput) error {
	name := strings.TrimSpace(in.Name)
	if err := q.CreateModule(ctx, sqlc.CreateModuleParams{Code: in.Code, Name: name}); err != nil {
		return err
	}
	if err := assignAdmin(ctx, q, in.Code, in.AdminUserID); err != nil {
		return err
	}
	after := map[string]any{"code": in.Code, "name": name, "admin_user_id": in.AdminUserID}
	return writeAudit(ctx, q, in.Actor, "PERMISSION_MODULE_CREATED", "permission_modules", nil, after)
}

func (u *Usecase) UpdateModule(ctx context.Context, in ModuleInput) (sqlc.ListModulesRow, error) {
	if err := nameError(in.Name); err != nil {
		return sqlc.ListModulesRow{}, err
	}
	err := u.inTx(ctx, func(q *sqlc.Queries) error { return changeModule(ctx, q, in) })
	if err != nil {
		return sqlc.ListModulesRow{}, err
	}
	return u.findModule(ctx, in.Code)
}

func changeModule(ctx context.Context, q *sqlc.Queries, in ModuleInput) error {
	old, err := q.GetModule(ctx, in.Code)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrModuleNotFound
	}
	if err != nil {
		return err
	}
	name := strings.TrimSpace(in.Name)
	if err := q.UpdateModuleName(ctx, sqlc.UpdateModuleNameParams{Code: in.Code, Name: name}); err != nil {
		return err
	}
	if err := replaceAdmin(ctx, q, in.Code, in.AdminUserID); err != nil {
		return err
	}
	after := map[string]any{"code": in.Code, "name": name, "admin_user_id": in.AdminUserID}
	return writeAudit(ctx, q, in.Actor, "PERMISSION_MODULE_UPDATED", "permission_modules",
		map[string]any{"name": old.Name}, after)
}