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
	appURL, urlErr := normalizeAppURL(in.AppURL)
	if err := errors.Join(codeError(in.Code), nameError(in.Name), urlErr); err != nil {
		return sqlc.ListModulesRow{}, err
	}
	err := u.inTx(ctx, func(q *sqlc.Queries) error { return insertModule(ctx, q, in, appURL) })
	if utils.IsUniqueViolation(err) {
		err = &FieldError{"code", "Kode modul sudah dipakai"}
	}
	if err != nil {
		return sqlc.ListModulesRow{}, err
	}
	return u.findModule(ctx, in.Code)
}

func insertModule(ctx context.Context, q *sqlc.Queries, in ModuleInput, appURL string) error {
	name := strings.TrimSpace(in.Name)
	params := sqlc.CreateModuleParams{Code: in.Code, Name: name, AppUrl: utils.NullText(appURL)}
	if err := q.CreateModule(ctx, params); err != nil {
		return err
	}
	if err := assignAdmin(ctx, q, in.Code, in.AdminUserID); err != nil {
		return err
	}
	return writeAudit(ctx, q, in.Actor, "PERMISSION_MODULE_CREATED", "permission_modules",
		nil, moduleAudit(in, name, appURL))
}

func (u *Usecase) UpdateModule(ctx context.Context, in ModuleInput) (sqlc.ListModulesRow, error) {
	appURL, urlErr := normalizeAppURL(in.AppURL)
	if err := errors.Join(nameError(in.Name), urlErr); err != nil {
		return sqlc.ListModulesRow{}, err
	}
	err := u.inTx(ctx, func(q *sqlc.Queries) error { return changeModule(ctx, q, in, appURL) })
	if err != nil {
		return sqlc.ListModulesRow{}, err
	}
	return u.findModule(ctx, in.Code)
}

func changeModule(ctx context.Context, q *sqlc.Queries, in ModuleInput, appURL string) error {
	old, err := q.GetModule(ctx, in.Code)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrModuleNotFound
	}
	if err != nil {
		return err
	}
	name := strings.TrimSpace(in.Name)
	params := sqlc.UpdateModuleParams{Code: in.Code, Name: name, AppUrl: utils.NullText(appURL)}
	if err := q.UpdateModule(ctx, params); err != nil {
		return err
	}
	if err := replaceAdmin(ctx, q, in.Code, in.AdminUserID); err != nil {
		return err
	}
		return auditModuleUpdate(ctx, q, in, old, name, appURL)
}

func auditModuleUpdate(ctx context.Context, q *sqlc.Queries, in ModuleInput,
	old sqlc.PermissionModule, name, appURL string) error {
	before := map[string]any{"name": old.Name, "app_url": utils.StringPtr(old.AppUrl)}
	return writeAudit(ctx, q, in.Actor, "PERMISSION_MODULE_UPDATED", "permission_modules",
		before, moduleAudit(in, name, appURL))
}

func moduleAudit(in ModuleInput, name, appURL string) map[string]any {
	return map[string]any{
		"code": in.Code, "name": name, "admin_user_id": in.AdminUserID,
		"app_url": utils.StringPtr(utils.NullText(appURL)),
	}
}